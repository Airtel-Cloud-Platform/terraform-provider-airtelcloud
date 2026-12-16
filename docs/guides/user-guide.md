---
page_title: "Airtel Cloud Terraform Provider - User Guide"
description: |-
  Complete user guide for managing Airtel Cloud infrastructure with Terraform.
  Covers all 26 resources with examples, argument references, and import instructions.
---

# Airtel Cloud Terraform Provider - User Guide

This guide is a complete reference for managing Airtel Cloud infrastructure using the Terraform provider. It covers all resources demonstrated in the [complete example](https://github.com/Airtel-Cloud-Platform/terraform-provider-airtelcloud/tree/main/examples/complete), with argument references, working HCL examples, and import instructions.

-> **First time?** See the [Getting Started Guide](getting-started) for installation, build-from-source, and initial setup.

## Prerequisites

| Requirement | Details |
|---|---|
| Terraform | >= 1.0 |
| Airtel Cloud Account | With API key and secret |
| Region | `south` (availability zones: `S1`, `S2`) |

## Provider Configuration

```terraform
terraform {
  required_providers {
    airtelcloud = {
      source  = "Airtel-Cloud-Platform/airtelcloud"
      version = "2.0.7"
    }
  }
}

variable "airtel_api_key" {
  type      = string
  sensitive = true
}

variable "airtel_api_secret" {
  type      = string
  sensitive = true
}

variable "organization" {
  type = string
}

variable "project_name" {
  type = string
}

provider "airtelcloud" {
  api_endpoint = "https://south.cloud.airtel.in"
  api_key      = var.airtel_api_key
  api_secret   = var.airtel_api_secret
  region       = "south"
  organization = var.organization
  project_name = var.project_name
}
```

### Provider Argument Reference

| Argument | Type | Required | Default | Description |
|---|---|---|---|---|
| `api_key` | String | Yes | — | API key for HMAC-SHA256 authentication. Sensitive. |
| `api_secret` | String | Yes | — | API secret for HMAC-SHA256 authentication. Sensitive. |
| `api_endpoint` | String | No | `https://south.cloud.airtel.in` | Airtel Cloud API endpoint URL. |
| `region` | String | No | `south` | Airtel Cloud region. |
| `organization` | String | No | — | Organization name or domain. |
| `project_name` | String | No | — | Project name for API calls. |
| `subnet_id` | String | No | — | Default subnet ID for volume API provider lookup. |

Credentials can also be provided via environment variables `AIRTEL_API_KEY` and `AIRTEL_API_SECRET`, or in a `terraform.tfvars` file.

---

## Networking & Security

### airtelcloud_security_group

Manages a security group (firewall group). Security groups are immutable after creation -- any change requires replacement.

#### Example Usage

```terraform
resource "airtelcloud_security_group" "web" {
  security_group_name = "sg-http-servers"
  availability_zone   = "S2"
}
```

#### Argument Reference

| Argument | Type | Required | Description |
|---|---|---|---|
| `security_group_name` | String | Yes | Name of the security group. Changing this forces a new resource. |
| `availability_zone` | String | No | Availability zone (e.g., `S1`, `S2`). Changing this forces a new resource. |

#### Attribute Reference

| Attribute | Type | Description |
|---|---|---|
| `id` | Int64 | Numeric ID of the security group. |
| `uuid` | String | UUID of the security group. |
| `status` | String | Current status. |
| `az_name` | String | Availability zone name. |
| `az_region` | String | Availability zone region. |
| `created_at` | String | Creation timestamp. |
| `updated_at` | String | Last update timestamp. |

#### Import

```bash
terraform import airtelcloud_security_group.web <numeric-id>
```

---

### airtelcloud_security_group_rule

Manages a security group rule. All attributes force replacement on change -- rules cannot be updated in-place.

#### Example Usage

```terraform
resource "airtelcloud_security_group_rule" "ssh" {
  security_group_id = airtelcloud_security_group.web.id
  direction         = "ingress"
  protocol          = "tcp"
  port_range_min    = "22"
  port_range_max    = "22"
  remote_ip_prefix  = "10.0.0.0/8"
  ethertype         = "IPv4"
  description       = "Allow SSH from internal network"
}

resource "airtelcloud_security_group_rule" "http" {
  security_group_id = airtelcloud_security_group.web.id
  direction         = "ingress"
  protocol          = "tcp"
  port_range_min    = "8080"
  port_range_max    = "8080"
  remote_ip_prefix  = "0.0.0.0/0"
  ethertype         = "IPv4"
  description       = "Allow HTTP"
}
```

#### Argument Reference

| Argument | Type | Required | Description |
|---|---|---|---|
| `security_group_id` | Int64 | Yes | ID of the parent security group. Forces new resource. |
| `direction` | String | Yes | Traffic direction: `ingress` or `egress`. Forces new resource. |
| `protocol` | String | No | Protocol (e.g., `tcp`, `udp`, `icmp`). Forces new resource. |
| `port_range_min` | String | No | Minimum port number. Forces new resource. |
| `port_range_max` | String | No | Maximum port number. Forces new resource. |
| `remote_ip_prefix` | String | No | Remote CIDR (e.g., `0.0.0.0/0`). Forces new resource. |
| `remote_group_id` | String | No | Remote security group ID. Forces new resource. |
| `ethertype` | String | No | Ethertype: `IPv4` or `IPv6`. Forces new resource. |
| `description` | String | No | Rule description. Forces new resource. |

#### Attribute Reference

| Attribute | Type | Description |
|---|---|---|
| `id` | Int64 | Numeric ID of the rule. |
| `uuid` | String | UUID of the rule. |
| `security_group_uuid` | String | UUID of the parent security group. |
| `status` | String | Current status. |
| `provider_security_group_rule_id` | String | Provider-side rule ID. |

#### Import

```bash
terraform import airtelcloud_security_group_rule.ssh <security_group_id>/<rule_id>
```

---

### airtelcloud_subnet

Creates a subnet in a VPC. The arguments match the console form. `subnet_sub_role` is `Private`, `Zonal VIP`, or `Regional VIP`.

#### Example Usage

```terraform
resource "airtelcloud_subnet" "private" {
  vpc_name           = "app-vpc"
  name               = "private-subnet"
  description        = "Application servers"
  ipv4_address_space = "10.1.19.0/24"
  subnet_sub_role    = "Private"
  availability_zone  = "S2"
  labels             = ["Provider Test"]

  timeouts {
    create = "10m"
    delete = "10m"
  }
}
```

#### Argument Reference

| Argument | Type | Required | Description |
|---|---|---|---|
| `vpc_name` | String | Yes | VPC name. The provider looks up the VPC ID. Changing it creates a new subnet. |
| `name` | String | Yes | Subnet name. Changing it creates a new subnet. |
| `subnet_sub_role` | String | Yes | `Private`, `Zonal VIP`, or `Regional VIP`. Changing it creates a new subnet. |
| `availability_zone` | String | Conditional | Zone, such as `S1`. Required for `Private` and `Zonal VIP`; omit for `Regional VIP`. Changing it creates a new subnet. |
| `ipv4_address_space` | String | Yes | IPv4 CIDR, such as `10.1.19.0/24`. Changing it creates a new subnet. |
| `description` | String | No | Description. Can change later. |
| `labels` | List of String | No | Labels sent when the subnet is created. |

#### Attribute Reference

| Attribute | Type | Description |
|---|---|---|
| `id` | String | Subnet ID. |
| `state` | String | Current state. |
| `region` | String | Region returned by the API. |
| `ipv6_address_space` | String | IPv6 CIDR block, when assigned. |
| `created_by` | String | Creator. |
| `create_time` | String | Creation timestamp. |

#### Timeouts

| Operation | Default |
|---|---|
| `create` | 10 minutes |
| `delete` | 10 minutes |

#### Import

```bash
terraform import airtelcloud_subnet.private <vpc_name>/<subnet_id>
```

---

### airtelcloud_public_ip

Allocates a reserved public IP. Attach it to a VM or load balancer by name, then add policy rules.

#### Example Usage

```terraform
resource "airtelcloud_public_ip" "web1_public" {
  object_name       = "web1-public-ip"
  description       = "web1 public IP"
  availability_zone = "S1"

  timeouts {
    create = "10m"
    delete = "5m"
  }
}

resource "airtelcloud_public_ip_attachment" "web1_public" {
  public_ip_name = airtelcloud_public_ip.web1_public.object_name
  resource_type  = "vm"
  resource_name  = airtelcloud_vm.web1.instance_name
}
```

#### Detach a Resource

Destroy the attachment to detach the public IP. The reservation stays allocated. Remove policy rules on this address first.

```terraform
resource "airtelcloud_public_ip" "web1_public" {
  object_name       = "web1-public-ip"
  description       = "web1 public IP"
  availability_zone = "S1"
}

# Remove airtelcloud_public_ip_attachment.web1_public, then apply.
```

```shell
terraform destroy -target=airtelcloud_public_ip_attachment.web1_public
```

#### Attachment Argument Reference

| Argument | Type | Required | Description |
|---|---|---|---|
| `public_ip_name` | String | Yes | Object name of the reserved public IP. |
| `resource_type` | String | Yes | `vm`, `lb`, or `baremetal`. |
| `resource_name` | String | Yes | Name of the VM, load balancer, or baremetal server. |
| `target_vip` | String | For `lb` | Load balancer VIP to attach to. Required when `resource_type` is `lb`. Do not set for `vm` or `baremetal`. |

`availability_zone` is looked up from the public IP. For `vm` and `baremetal`, `target_vip` is looked up from the named resource. For `lb`, you must set `target_vip`.

#### Argument Reference

| Argument | Type | Required | Description |
|---|---|---|---|
| `object_name` | String | Yes | Name for the public IP reservation. Forces new resource. |
| `description` | String | No | Description. Forces new resource. |
| `availability_zone` | String | Yes | Availability zone (e.g., `S1`, `S2`). Forces new resource. |

#### Attribute Reference

| Attribute | Type | Description |
|---|---|---|
| `id` | String | UUID of the public IP. |
| `public_ip` | String | The allocated public IP address. |
| `domain` | String | Domain of the public IP. |
| `status` | String | Current status. |
| `allocated_time` | String | Allocation timestamp. |
| `az_name` | String | Availability zone name. |
| `region` | String | Region. |

#### Timeouts

| Operation | Default |
|---|---|
| `create` | 10 minutes |
| `delete` | 10 minutes |

#### Import

```bash
terraform import airtelcloud_public_ip.web1_public <uuid>
```

---

### airtelcloud_public_ip_policy_rule

Manages a NAT policy rule on a public IP. The public IP must already be in `attached` state; reserved IPs cannot receive policies.

Use **either** `source` **or** `source_config`, and **either** `services` **or** `service_config`. Simple form is one CIDR/`any` plus service names. Detailed form is multiple CIDRs, countries, and per-service flags.

`source = "any"` is sent as CIDR `0.0.0.0/0` (`create_new = true`). The API does not accept `source_type = "all"`.

#### Example Usage

Simple:

```terraform
resource "airtelcloud_public_ip_policy_rule" "web_traffic" {
  public_ip_name = airtelcloud_public_ip_attachment.web1_public.public_ip_name
  rule_name      = "allow-http-https"
  source         = "any"
  services       = ["HTTP", "HTTPS"]
  action         = "accept"
}
```

Detailed (`for_each` + `source_config` / `service_config`):

```terraform
resource "airtelcloud_public_ip_policy_rule" "this" {
  for_each = var.public_ip_policy_rules

  public_ip_name = each.value.public_ip_name
  rule_name      = each.value.rule_name
  action         = each.value.action

  source_config  = each.value.source_config
  service_config = each.value.service_config
}
```

#### Argument Reference

| Argument | Type | Required | Description |
|---|---|---|---|
| `public_ip_name` | String | Yes | Object name of the parent public IP. Must be attached. Forces new resource. |
| `rule_name` | String | Yes | Name of the policy rule. Forces new resource. |
| `action` | String | Yes | `accept` or `deny`. Forces new resource. |
| `source` | String | One of `source` / `source_config` | `any`, `all`, or a CIDR. `any`/`all` → `0.0.0.0/0`. |
| `source_config` | List of Object | One of `source` / `source_config` | CIDR and/or `geographic` entries. `source_type` is `ip_cidr` or `geographic`. |
| `services` | List of String | One of `services` / `service_config` | Service names (`HTTP`, `HTTPS`, `SSH`). |
| `service_config` | List of Object | One of `services` / `service_config` | `{ name, create_new, is_default }`. Set `create_new = true` for catalog-missing names. |
| `target_vip` | String | No | Target private IP (VIP). Read from the public IP when omitted. |
| `public_ip` | String | No | Public IP address. Read from the public IP when omitted. |
| `availability_zone` | String | No | Availability zone. Read from the public IP when omitted. |

#### Attribute Reference

| Attribute | Type | Description |
|---|---|---|
| `id` | String | UUID of the policy rule. |
| `state` | String | Current state. |

#### Import

```bash
terraform import airtelcloud_public_ip_policy_rule.web_traffic <public_ip_id>/<target_vip>/<public_ip>/<rule_id>
```

---

## Compute

### airtelcloud_vm

Manages a virtual machine (compute instance). Supports name-based or ID-based lookup for flavors, images, VPCs, subnets, security groups, and keypairs.

#### Example Usage

```terraform
resource "airtelcloud_vm" "web1" {
  instance_name     = "web-server-1"
  os_type           = "linux"
  flavor_name       = "ccd.Large"
  image_name        = "CentOS_Stream9_Mar2026"
  vpc_id            = "029ac9b8-d93e-4691-a7cb-2f651c607cfe"
  subnet_id         = "35df162d-5211-4d58-84ed-6a499626949c"
  boot_from_volume  = true
  disk_size         = 100
  availability_zone = "S1"
  admin_username    = "clouduser"
  admin_password    = var.vm_admin_password
  description       = "Web server behind load balancer"
}

resource "airtelcloud_vm" "web1_keypair" {
  instance_name       = "web-server-1-keypair"
  os_type             = "linux"
  flavor_name         = "ccd.Large"
  image_name          = "CentOS_Stream9_Mar2026"
  vpc_id              = "029ac9b8-d93e-4691-a7cb-2f651c607cfe"
  subnet_id           = "35df162d-5211-4d58-84ed-6a499626949c"
  boot_from_volume    = true
  disk_size           = 100
  availability_zone   = "S1"
  security_group_name = "all-open-az1"
  keypair_name        = "my-linux-keypair"
  description         = "Web server authenticated with SSH keypair"
}
```

-> **Note:** Provide exactly one of `flavor_id` / `flavor_name`, `image_id` / `image_name`, `vpc_id` / `vpc_name`, and `subnet_id` / `subnet_name`. The provider resolves names to IDs automatically.

-> **Note:** A `linux` instance needs exactly one authentication method: either `admin_username` + `admin_password`, or `keypair_id` / `keypair_name`. Setting both, or neither, fails at plan time. `admin_username` / `admin_password` are not supported for `windows`.

~> **Warning:** `admin_password` is stored in plaintext in the Terraform state file. Use a remote backend with encryption at rest and restricted access. The API never returns the password, so `terraform import` cannot recover it.

#### Argument Reference

| Argument | Type | Required | Description |
|---|---|---|---|
| `instance_name` | String | Yes | Name of the VM. |
| `os_type` | String | Yes | Operating system type (`linux` or `windows`). Forces new resource. |
| `flavor_id` | String | No | Flavor ID. Exactly one of `flavor_id` or `flavor_name` is required. |
| `flavor_name` | String | No | Flavor name (e.g., `ccd.Large`). Resolved to ID by the provider. |
| `image_id` | String | No | Image ID. Exactly one of `image_id` or `image_name` is required. Forces new resource. |
| `image_name` | String | No | Image name. Resolved to ID by the provider. Forces new resource. |
| `vpc_id` | String | No | VPC ID. Exactly one of `vpc_id` or `vpc_name` is required. Forces new resource. |
| `vpc_name` | String | No | VPC name. Resolved to ID. |
| `subnet_id` | String | No | Subnet ID. Exactly one of `subnet_id` or `subnet_name` is required. Forces new resource. |
| `subnet_name` | String | No | Subnet name. Resolved to ID. |
| `security_group_id` | String | No | Security group ID. Mutually exclusive with `security_group_name`. |
| `security_group_name` | String | No | Security group name. |
| `keypair_id` | String | No | Keypair ID. Mutually exclusive with `keypair_name` and with `admin_username` / `admin_password`. Forces new resource. |
| `keypair_name` | String | No | Keypair name. Forces new resource. |
| `admin_username` | String | No | Login username (`linux` only). Must be set with `admin_password`. Mutually exclusive with `keypair_id` / `keypair_name`. Forces new resource. |
| `admin_password` | String | No | Login password (`linux` only, sensitive). Must be set with `admin_username`. Mutually exclusive with `keypair_id` / `keypair_name`. Forces new resource. |
| `user_data` | String | No | Cloud-init user data script. Forces new resource. |
| `availability_zone` | String | No | Availability zone (e.g., `S1`). Forces new resource. |
| `disk_size` | Int64 | No | Root disk size in GB. In zone N1, use 100 or more, in steps of 5. Default: `20`. |
| `boot_from_volume` | Bool | No | Keep `true` so the VM starts from the root disk. Default: `true`. |
| `volume_type_id` | String | No | Root disk type. In zone N1 use `"33"`. |
| `additional_volume` | Block | No | One extra disk for your files. In zone N1 set `volume_type_id` to `31` Base, `3` Standard, `1` High, `45` Ultra, or `50` Extreme. Also set `volume_size` (at least 50), `mount_path` (a folder such as `/data`), and `filesystem` (`xfs`). |
| `description` | String | No | Instance description. |
| `enable_backup` | Bool | No | Enable backup. Default: `false`. |
| `protection_plan` | String | No | Protection plan UUID/id (if backup enabled). Pass `protection_plan_id`. Name-based `protection_plan` input is in pipeline. |
| `start_date` | String | No | Backup start date. |
| `start_time` | String | No | Backup start time. |
| `vm_count` | Int64 | No | Number of VMs to create (1-10). Default: `1`. |
| `tags` | Map of String | No | Key-value tags. |

#### Attribute Reference

| Attribute | Type | Description |
|---|---|---|
| `id` | String | UUID of the VM. |
| `provider_instance_id` | String | Provider-side instance ID. |
| `public_ip` | String | Public IP address (if assigned). |
| `private_ip` | String | Private IP address. |
| `status` | String | Current status. |
| `region` | String | Region. |

#### Import

```bash
terraform import airtelcloud_vm.web1 <compute-id>
```

---

### airtelcloud_asg

Manages an autoscaling group. Create, read, import, and delete are supported. Changing configuration forces a new group.

Provide exactly one of `flavor_id` / `flavor_name`, exactly one image source (`image_id`, `image_name`, or `snapshot_name`), and exactly one security group through `security_group_ids` or `security_group_names`. `desired_count` must equal `minimum_size`. The subnet must be in the same zone as `availability_zone`.

#### Example Usage

```terraform
resource "airtelcloud_asg" "example" {
  name              = "app-asg"
  vpc_name          = "copper-vpc1"
  subnet            = "subnet1213"
  availability_zone = "S1"

  flavor_name          = "ccd.Large"
  image_name           = "Ubuntu22_04_Sep2026"
  security_group_names = ["networksg-1"]
  keypair_name         = "keypair-1"

  minimum_size  = 1
  maximum_size  = 3
  desired_count = 1

  scale_up_step_size   = 1
  scale_down_step_size = 1
  scaling_interval     = 2
  cooloff_period       = 10
  termination_policy   = "oldest"
  drain_period         = 0

  scaleup_rules = [{
    metric_type      = "cpu"
    aggregation_type = "avg"
    target_value     = 60
  }]
  scaledown_rules = [{
    metric_type      = "cpu"
    aggregation_type = "avg"
    target_value     = 30
  }]
}
```

-> **Note:** Set `load_balancer_name` to attach a virtual server. When it is set, also configure `host_name`, `vip`, `protocol`, `port`, `routing_algorithm`, `pool_name`, `pool_port`, `max_connections`, `health_check_interval`, `health_check_timeout`, and `pool_monitor_protocol`. The VIP is resolved from the load balancer service network.

#### Argument Reference

| Argument | Type | Required | Description |
|---|---|---|---|
| `name` | String | Yes | Group name (minimum 3 characters). Forces new resource. |
| `vpc_name` | String | Yes | VPC name. Lowercase letters, digits, and hyphens. Forces new resource. |
| `subnet` | String | Yes | Subnet name in that VPC. Must match `availability_zone`. Forces new resource. |
| `availability_zone` | String | Yes | Zone code (for example `S1`). Forces new resource. |
| `minimum_size` | Number | Yes | Minimum size. Must be less than `maximum_size`. Forces new resource. |
| `maximum_size` | Number | Yes | Maximum size. Forces new resource. |
| `desired_count` | Number | Yes | Desired count. Must equal `minimum_size`. Forces new resource. |
| `scale_up_step_size` | Number | Yes | Scale-up step (`1`–`3`). Forces new resource. |
| `scale_down_step_size` | Number | Yes | Scale-down step (`1`–`3`). Forces new resource. |
| `scaling_interval` | Number | Yes | Interval in minutes (`2`–`30`). Forces new resource. |
| `cooloff_period` | Number | Yes | Cool-off in seconds (`0`–`300`). Forces new resource. |
| `termination_policy` | String | Yes | `oldest`, `newest`, or `random`. Forces new resource. |
| `drain_period` | Number | Yes | Drain period in seconds (`0`–`300`). Forces new resource. |
| `scaleup_rules` | List | Yes | Scale-up metric rules. Each metric must also appear in `scaledown_rules` with the same aggregation and a lower target. Forces new resource. |
| `scaledown_rules` | List | Yes | Scale-down metric rules. Forces new resource. |
| `flavor_id` / `flavor_name` | Number / String | Conditional | Exactly one. Forces new resource. |
| `image_id` / `image_name` / `snapshot_name` | Number / String / String | Conditional | Exactly one image source. `snapshot_name` requires a keypair. Forces new resource. |
| `security_group_ids` / `security_group_names` | List | Conditional | Exactly one security group. Forces new resource. |
| `keypair_id` / `keypair_name` | String | No | Mutually exclusive. Required with `snapshot_name`. Forces new resource. |
| `disk_size` | Number | No | Boot volume GB. Minimum `20`. Defaults to `100`, or `200` for Windows. Forces new resource. |
| `labels` | List of String | No | Labels. Forces new resource. |
| `load_balancer_name` | String | No | Existing LB service name. Enables virtual-server config. Forces new resource. |

Timeouts: create (15m default), delete (15m default).

#### Attribute Reference

| Attribute | Type | Description |
|---|---|---|
| `id` | String | Autoscaling group UUID. |
| `vpc_id` | String | Resolved VPC ID. |
| `network_id` | String | Resolved subnet ID. |
| `os_type` | String | Image OS family. Empty for snapshot-based groups. |

#### Import

```bash
terraform import airtelcloud_asg.example <asg-uuid>
```

---

## Storage

### airtelcloud_storage_bucket

Manages an S3-compatible object storage bucket.

#### Example Usage

```terraform
resource "airtelcloud_storage_bucket" "private_bucket" {
  name              = "my-private-bucket"
  replication_type  = "Local"
  replication_tag   = "south_S1"
  availability_zone = "S1"
  versioning        = true
  object_locking    = false
}
```

#### Argument Reference

| Argument | Type | Required | Description |
|---|---|---|---|
| `name` | String | Yes | Bucket name. Forces new resource. |
| `replication_type` | String | Yes | One of: `Local`, `Replicated within region`, `Replicated across region`. Forces new resource. |
| `replication_tag` | String | Yes | Replication tag (e.g., `south_S1`, `south_S2`, `south_S1_S2`). Forces new resource. |
| `availability_zone` | String | Yes | Availability zone. Forces new resource. |
| `versioning` | Bool | No | Enable versioning. Default: `false`. |
| `object_locking` | Bool | No | Enable object locking. Default: `false`. |
| `tags` | Map of String | No | Key-value tags. |

#### Attribute Reference

| Attribute | Type | Description |
|---|---|---|
| `id` | String | Bucket ID. |
| `s3_endpoint` | String | S3-compatible endpoint URL. |
| `public_endpoint` | String | Public endpoint URL. |
| `state` | String | Current state. |

#### Import

```bash
terraform import airtelcloud_storage_bucket.private_bucket <bucket-name>
```

---

### airtelcloud_storage_access_key

Creates a login a program uses to upload and download files in an object storage bucket. Set `expiry` in seconds. `2592000` is 30 days. Changing `expiry` deletes the key and creates a new one. `secret_key` is kept in the Terraform state file and is not returned again by the API.

#### Example Usage

```terraform
resource "airtelcloud_storage_access_key" "application" {
  expiry = 2592000
}

output "storage_url" {
  value = airtelcloud_storage_access_key.application.url
}

output "storage_access_key" {
  value     = airtelcloud_storage_access_key.application.access_key
  sensitive = true
}

output "storage_secret_key" {
  value     = airtelcloud_storage_access_key.application.secret_key
  sensitive = true
}
```

#### Argument Reference

| Argument | Type | Required | Description |
|---|---|---|---|
| `expiry` | Number | Yes | Lifetime in seconds. `86400` is 1 day, `604800` is 7 days, `2592000` is 30 days, `7776000` is 90 days. Changing it creates a new key. |
| `bucket_name` | String | No | Bucket name to scope the key to. Omit for a project-level key. Changing it creates a new key. |
| `read_only` | Boolean | No | Read-only permission for bucket-scoped keys. Defaults to `false`. Changing it creates a new key. |

#### Attribute Reference

| Attribute | Type | Description |
|---|---|---|
| `url` | String | Object storage address. |
| `access_key` | String | Key the program sends. Sensitive. |
| `secret_key` | String | Secret for this key. Sensitive. Shown in full only at creation. |
| `access_key_id` | String | Id used to find or delete the key. |
| `create_time` | Number | Unix time when the key was created. |
| `expiry_timestamp` | Number | Unix time when the key stops working. |

---

### airtelcloud_volume

Manages a block storage volume. Attach with `compute_name`. Changing `compute_name` moves the attachment. `type` is the console label, such as `Base Performance`, `Standard Performance`, `Ultra Performance`, or `Extreme performance`.

#### Example Usage

```terraform
resource "airtelcloud_volume" "data_volume" {
  name              = "storage-volume"
  size              = 50
  type              = "Standard Performance"
  availability_zone = "S1"
  vpc_name          = "copper-vpc1"
  subnet_name       = "asg-vip-demo"
  compute_name      = "web-1"
  is_encrypted      = false
  bootable          = false
}
```

#### Argument Reference

| Argument | Type | Required | Description |
|---|---|---|---|
| `name` | String | Yes | Volume name. |
| `size` | Int64 | Yes | Size in GB, from 50 to 4095. Can increase later. Cannot shrink. |
| `availability_zone` | String | Yes | Availability zone. |
| `type` | String | Yes | Console label, such as `Base Performance`, `Standard Performance`, `Ultra Performance`, or `Extreme performance`. |
| `vpc_name` | String | Yes | VPC name. Resolved internally to an ID. Forces new resource. |
| `subnet_name` | String | Yes | Subnet name. Resolved internally to an ID. Forces new resource. |
| `compute_name` | String | No | VM instance name to attach to. Omit to leave unattached. |
| `labels` | List(String) | No | Volume labels. Applied after create; in-place on update. |
| `is_encrypted` | Bool | No | Enable encryption. Default: `false`. Forces new resource. |
| `bootable` | Bool | No | Mark as bootable. Default: `false`. Forces new resource. |
| `enable_backup` | Bool | No | Enable backup. Default: `false`. |

#### Attribute Reference

| Attribute | Type | Description |
|---|---|---|
| `id` | Int64 | Numeric volume ID. |
| `uuid` | String | Volume UUID. |
| `provider_volume_id` | String | Provider-side volume ID. |
| `status` | String | Current status. |
| `attached_to` | String | Compute instance the volume is attached to. |
| `attachment_device` | String | Device path of the attachment. |

#### Import

```bash
terraform import airtelcloud_volume.data_volume <volume-uuid>
```

-> **Note:** Import uses the volume `uuid`, not the numeric `id`.

---

### airtelcloud_file_storage

Manages an NFS file storage volume.

#### Example Usage

```terraform
resource "airtelcloud_file_storage" "basic" {
  name              = "basic-nfs"
  size              = "300"
  availability_zone = "S2"
}
```

#### Argument Reference

| Argument | Type | Required | Description |
|---|---|---|---|
| `name` | String | Yes | Volume name. Forces new resource. |
| `size` | String | Yes | Size in GB (as a string, e.g., `"300"`). |
| `description` | String | No | Volume description. |
| `availability_zone` | String | No | Availability zone. Forces new resource. |

#### Attribute Reference

| Attribute | Type | Description |
|---|---|---|
| `id` | String | Volume ID. |
| `uuid` | String | Volume UUID. |
| `state` | String | Current state. |
| `failed_state_error` | String | Error message if in failed state. |
| `created_at` | String | Creation timestamp. |
| `created_by` | String | Creator. |
| `provider_volume_id` | String | Provider-side volume ID. |

#### Import

```bash
terraform import airtelcloud_file_storage.basic <id>
```

---

### airtelcloud_postgres

Manages a PostgreSQL cluster. v1 supports create, read, import, and delete. Changing configuration forces a new cluster.

#### Example Usage

```terraform
variable "postgres_password" {
  type      = string
  sensitive = true
}

resource "airtelcloud_postgres" "app" {
  cluster_name      = "app-db"
  version           = "17"
  database_name     = "app"
  postgres_username = "dbadmin"
  password          = var.postgres_password
  compute_size      = "db.postgres.uhper.ccs.xlarge"
  storage_size      = 200
  availability_zone = "S1"
  vpc               = "copper-vpc1"
  subnet            = "vlan-dbaas-91"
  custom_cidr       = ["192.168.1.0/24"]
  high_availability = true
  num_replicas      = 1

  backup = {
    enabled         = true
    protection_plan = "weekly-full-daily-incr"
    schedule_time   = "02:00"
    schedule_day    = "Monday"
  }
}
```

#### Argument Reference

| Argument | Type | Required | Description |
|---|---|---|---|
| `cluster_name` | String | Yes | Display name. Forces new resource. |
| `version` | String | Yes | PostgreSQL major version. Forces new resource. |
| `database_name` | String | Yes | Initial database name. Forces new resource. |
| `postgres_username` | String | Yes | Admin username. Forces new resource. |
| `password` | String | Yes | Admin password. Sensitive. Forces new resource. |
| `compute_size` | String | Yes | Flavor name. Resolved internally. Forces new resource. |
| `storage_size` | Number | Yes | Size in GB (minimum 200). Forces new resource. |
| `availability_zone` | String | Yes | Zone code (for example `S1`). Forces new resource. |
| `description` | String | No | Description. Forces new resource. |
| `vpc` | String | No | With `subnet`, required when `custom_cidr` is omitted. Not sent on create. Forces new resource. |
| `subnet` | String | No | With `vpc`, required when `custom_cidr` is omitted. Subnet CIDR is sent as an allowed IP. Forces new resource. |
| `custom_cidr` | List of String | No | Custom CIDRs for API `security_group.allowed_ips`. Required when `vpc`/`subnet` omitted. Can be combined with them. Forces new resource. |
| `high_availability` | Boolean | No | Primary-standby topology when true. Default: `false`. Forces new resource. |
| `num_replicas` | Number | No | `1` to `10` when HA is true. Default: `0`. Forces new resource. |
| `is_superuser` | Boolean | No | Default: `false`. Forces new resource. |
| `network_type` | String | No | Default: `private`. Forces new resource. |
| `storage_type` | String | No | Catalog label. Default: `High Performance`. Forces new resource. |
| `pg_extensions` | List of String | No | Extensions such as `pgvector`. Forces new resource. |
| `labels` | List of String | No | Labels. Forces new resource. |
| `backup` | Object | No | Backup settings. Forces new resource. |
| `backup.enabled` | Boolean | No | Whether backup is enabled. Default: `false`. |
| `backup.protection_plan` | String | No | Plan value from the protection-plans catalog. |
| `backup.compression_level` | Number | No | Compression level. Default: `6`. |
| `backup.retention` | Number | No | Retention in days. Default: `15`. |
| `backup.schedule_time` | String | No | Backup schedule time in `HH:MM` format. Required when `backup.enabled` is true. |
| `backup.schedule_day` | String | No | Backup schedule day. Must be `Monday` through `Sunday`. Required when `backup.enabled` is true. |

#### Attribute Reference

| Attribute | Type | Description |
|---|---|---|
| `id` | String | Cluster UUID. |
| `status` | String | Current status. |
| `topology` | String | `standalone` or `primary-standby`. |
| `connection_string` | String | Connection string (password masked by the API). |
| `created_at` | String | Creation timestamp. |

#### Import

```bash
terraform import airtelcloud_postgres.app <cluster-uuid>
```

-> **Note:** The API does not return the admin password, VPC, or subnet. Import cannot populate those values.

---

### airtelcloud_file_storage_export_path

Manages an NFS export path (mount point) for a file storage volume.

#### Example Usage

```terraform
resource "airtelcloud_file_storage_export_path" "nfsv4_export" {
  volume              = airtelcloud_file_storage.basic.name
  description         = "NFSv4 export for application servers"
  protocol            = "NFSv4"
  availability_zone   = "S2"
  default_access_type = "ReadWrite"
  default_user_squash = "RootSquash"
}
```

#### Argument Reference

| Argument | Type | Required | Description |
|---|---|---|---|
| `volume` | String | Yes | File storage volume name. Forces new resource. |
| `description` | String | No | Export path description. |
| `protocol` | String | No | NFS protocol: `NFSv3` or `NFSv4`. Default: `NFSv4`. |
| `availability_zone` | String | No | Availability zone. Forces new resource. |
| `nfs_export_path` | String | No | Custom NFS export path. |
| `default_access_type` | String | No | Access type: `NoAccess`, `ReadOnly`, or `ReadWrite`. Default: `ReadWrite`. |
| `default_user_squash` | String | No | Squash mode: `NoSquash`, `RootIdSquash`, `RootSquash`, or `AllSquash`. Default: `NoSquash`. |

#### Attribute Reference

| Attribute | Type | Description |
|---|---|---|
| `id` | String | Export path ID. |
| `path_id` | String | Path identifier. |
| `created_at` | String | Creation timestamp. |
| `created_by` | String | Creator. |
| `provider_export_path_id` | String | Provider-side export path ID. |

#### Import

```bash
terraform import airtelcloud_file_storage_export_path.nfsv4_export <path-id>
```

---

## DNS

### airtelcloud_dns_zone

Manages a DNS zone (DNSaaS). Zone names and types are immutable after creation.

#### Example Usage

```terraform
resource "airtelcloud_dns_zone" "main" {
  zone_name   = "example-domain.com"
  zone_type   = "forward"
  description = "Primary DNS zone"
}

resource "airtelcloud_dns_zone" "internal" {
  zone_name   = "internal.example-domain.com"
  zone_type   = "forward"
  description = "Internal services DNS zone"
}
```

#### Argument Reference

| Argument | Type | Required | Description |
|---|---|---|---|
| `zone_name` | String | Yes | DNS zone name. Forces new resource. |
| `zone_type` | String | No | Zone type. Default: `forward`. Forces new resource. |
| `description` | String | No | Zone description. Updatable. |

#### Attribute Reference

| Attribute | Type | Description |
|---|---|---|
| `id` | String | Zone UUID. |
| `dns_zone_template` | String | Zone template. |
| `org_name` | String | Organization name. |
| `org_id` | String | Organization ID. |
| `created_by` | String | Creator. |
| `created_at` | Float64 | Creation timestamp (Unix). |
| `updated_at` | Float64 | Last update timestamp (Unix). |

#### Import

```bash
terraform import airtelcloud_dns_zone.main <zone-uuid>
```

---

### airtelcloud_dns_record

Manages a DNS record within a zone. Supports A, AAAA, CNAME, MX, TXT, NS, SRV, CAA, and PTR record types.

#### Example Usage

```terraform
# A record
resource "airtelcloud_dns_record" "apex" {
  zone_id     = airtelcloud_dns_zone.main.id
  owner       = "apex"
  record_type = "A"
  data        = "192.168.1.10"
  ttl         = 300
  description = "Apex domain A record"
}

# TXT record (SPF)
resource "airtelcloud_dns_record" "spf" {
  zone_id     = airtelcloud_dns_zone.main.id
  owner       = "spf"
  record_type = "TXT"
  data        = "v=spf1 include:_spf.example.com ~all"
  ttl         = 3600
  description = "SPF record for email authentication"
}

# AAAA record (IPv6)
resource "airtelcloud_dns_record" "ipv6" {
  zone_id     = airtelcloud_dns_zone.main.id
  owner       = "www"
  record_type = "AAAA"
  data        = "2001:db8::1"
  ttl         = 300
  description = "IPv6 address for www"
}
```

#### Argument Reference

| Argument | Type | Required | Description |
|---|---|---|---|
| `zone_id` | String | Yes | Parent zone UUID. Forces new resource. |
| `record_type` | String | Yes | Record type (e.g., `A`, `AAAA`, `CNAME`, `MX`, `TXT`). Forces new resource. |
| `owner` | String | No | Record owner / hostname. |
| `data` | String | No | Record data (IP address, CNAME target, etc.). |
| `ttl` | Int64 | No | Time to live in seconds. Default: `300`. |
| `description` | String | No | Record description. |
| `preference` | Int64 | No | MX record preference (priority). Only used for MX records. |

#### Attribute Reference

| Attribute | Type | Description |
|---|---|---|
| `id` | String | Record UUID. |
| `zone_name` | String | Parent zone name. |
| `org_name` | String | Organization name. |
| `org_id` | String | Organization ID. |
| `created_by` | String | Creator. |
| `created_at` | Float64 | Creation timestamp (Unix). |
| `updated_at` | Float64 | Last update timestamp (Unix). |

#### Import

```bash
terraform import airtelcloud_dns_record.apex <zone_id>/<record_id>
```

---

## Load Balancing

Load balancer resources form a dependency chain: **LB Service** -> **LB VIP** -> **LB Virtual Server**.

### airtelcloud_lb_service

Manages a load balancer service. All user-settable attributes are immutable -- any change requires replacement.

#### Example Usage

```terraform
resource "airtelcloud_lb_service" "web_lb" {
  name        = "web-lb"
  description = "Load balancer for web tier"
  network_id  = "862f1f29-f4d2-4bcb-afdd-3bd96c0ef66e"
  vpc_id      = "029ac9b8-d93e-4691-a7cb-2f651c607cfe"
  vpc_name    = "my-vpc"
  subnet_name = "my-subnet"
  ha          = false

  timeouts {
    create = "15m"
    delete = "10m"
  }
}
```

#### Argument Reference

| Argument | Type | Required | Description |
|---|---|---|---|
| `vpc_id` | String | Yes* | VPC ID. Exactly one of `vpc_id` or `vpc_name` is required. Forces new resource. |
| `vpc_name` | String | Yes* | VPC name, resolved to `vpc_id`. Exactly one of `vpc_id` or `vpc_name` is required. Forces new resource. |
| `subnet_id` | String | Yes* | Subnet ID the LB is created in. Exactly one of `subnet_id` or `subnet_name` is required. Forces new resource. |
| `subnet_name` | String | Yes* | Subnet name, resolved to `subnet_id` within the VPC. Exactly one of `subnet_id` or `subnet_name` is required. Forces new resource. |
| `name` | String | No | Service name. Forces new resource. |
| `description` | String | No | Service description. Forces new resource. |
| `ha` | Bool | No | Enable high availability. Default: `false`. Forces new resource. |

#### Attribute Reference

| Attribute | Type | Description |
|---|---|---|
| `id` | String | LB service ID. |
| `flavor_id` | Int64 | Auto-resolved flavor ID. |
| `status` | String | Provisioning status. |
| `operating_status` | String | Operating status. |
| `az_name` | String | Availability zone. |
| `created` | String | Creation timestamp. |

#### Timeouts

| Operation | Default |
|---|---|
| `create` | 10 minutes |
| `delete` | 10 minutes |

#### Import

```bash
terraform import airtelcloud_lb_service.web_lb <lb-service-id>
```

---

### airtelcloud_lb_vip

Manages a VIP (Virtual IP) port for a load balancer service. Only requires the parent LB service ID -- the VIP is allocated automatically.

#### Example Usage

```terraform
resource "airtelcloud_lb_vip" "web_vip" {
  lb_service_id = airtelcloud_lb_service.web_lb.id
}
```

#### Argument Reference

| Argument | Type | Required | Description |
|---|---|---|---|
| `lb_service_id` | String | Yes | Parent LB service ID. Forces new resource. |

#### Attribute Reference

| Attribute | Type | Description |
|---|---|---|
| `id` | String | VIP port ID. |
| `name` | String | VIP name. |
| `status` | String | Current status. |
| `fixed_ips` | String | Assigned fixed IPs. |
| `public_ip` | String | Public IP (if assigned). |
| `provider_port_id` | String | Provider-side port ID. |

#### Import

```bash
terraform import airtelcloud_lb_vip.web_vip <lb_service_id>/<vip_id>
```

---

### airtelcloud_lb_virtual_server

Manages a virtual server on a load balancer service. Defines L4/L7 load balancing rules with backend nodes. Supports in-place updates for routing algorithm, persistence settings, and forwarding options.

#### Example Usage

```terraform
resource "airtelcloud_lb_virtual_server" "http" {
  lb_service_id     = airtelcloud_lb_service.web_lb.id
  name              = "http-vs"
  vip               = airtelcloud_lb_vip.web_vip.fixed_ips
  protocol          = "HTTP"
  port              = 80
  routing_algorithm = "ROUND_ROBIN"
  vpc_id            = "029ac9b8-d93e-4691-a7cb-2f651c607cfe"
  interval          = 30

  nodes = [
    {
     # VM member (default). Reference by name or by id (UUID) — mutually exclusive.
      compute_name = airtelcloud_vm.web1.instance_name
      compute_ip   = airtelcloud_vm.web1.private_ip
      port         = 8080
      weight       = 50
    },
    {
      # Baremetal member. Only servers in the "Ready" state are usable.
      resource_type = "bm"
      compute_name  = "amd-test2"
      compute_ip    = "10.10.49.70"
      port          = 8080
      weight        = 50
    },
  ]

  persistence_enabled = true
  persistence_type    = "source_ip"
  x_forwarded_for     = true

  timeouts {
    create = "5m"
    delete = "5m"
  }
}
```

 **Note:** `vip_port_id` is now computed. Set `vip` to the VIP's fixed IP (e.g. `airtelcloud_lb_vip.web_vip.fixed_ips`) and the provider resolves it to the port ID.

#### Argument Reference

| Argument | Type | Required | Description |
|---|---|---|---|
 `lb_service_id` | String | Yes | Parent LB service ID. Forces new resource. |
| `vip` | String | Yes | VIP fixed IP to bind to (from `airtelcloud_lb_vip.<name>.fixed_ips`). Resolved to `vip_port_id`. Forces new resource. |
| `protocol` | String | Yes | Protocol (e.g., `HTTP`, `HTTPS`, `TCP`). Forces new resource. |
| `port` | Int64 | Yes | Listening port. Forces new resource. |
| `routing_algorithm` | String | Yes | Algorithm (e.g., `ROUND_ROBIN`, `LEAST_CONNECTION`). Updatable. |
| `vpc_id` | String | Yes | VPC ID. Forces new resource. |
| `interval` | Int64 | Yes | Health check interval in seconds. |
| `nodes` | List of Object | Yes | Backend nodes (see below). |
| `name` | String | No | Virtual server name. |
| `persistence_enabled` | Bool | No | Enable session persistence. Default: `false`. Updatable. |
| `persistence_type` | String | No | Persistence type (e.g., `source_ip`). Updatable. |
| `x_forwarded_for` | Bool | No | Add X-Forwarded-For header. Default: `false`. Updatable. |
| `redirect_https` | Bool | No | Redirect HTTP to HTTPS. Default: `false`. |
| `certificate_id` | String | No | SSL certificate ID (for HTTPS). |
| `monitor_protocol` | String | No | Health check monitor protocol. |
| `monitor_port` | Int64 | No | Health check monitor port. |
| `monitor_name` | String | Conditional | Health check monitor name. Required unless `redirect_https` is enabled. |
| `pool_name` | String | No | Backend pool name. |
| `timeout` | Int64 | No | Health check timeout in seconds. |

**Node Object Attributes:**

 Argument | Type | Required | Description |
|---|---|---|---|
| `compute_ip` | String | Yes | Backend member IP address (sent as `resource_ip`). |
| `port` | Int64 | Yes | Backend port. |
| `compute_name` | String | Conditional | Backend member name. Provide exactly one of `compute_name` or `compute_id`. Resolved to the member's ID. |
| `compute_id` | String | Conditional | Backend member ID (UUID). Provide exactly one of `compute_name` or `compute_id`. |
| `resource_type` | String | No | Member kind: `compute` (a VM, the default) or `bm` (a baremetal server). Baremetal servers must be in the `Ready` state. |
| `weight` | Int64 | No | Load balancing weight. |
| `max_conn` | Int64 | No | Maximum connections. |

#### Attribute Reference

| Attribute | Type | Description |
|---|---|---|
| `id` | String | Virtual server ID. |
| `vip_port_id` | Int64 | VIP port ID resolved from `vip`. |
| `status` | String | Current status. |

#### Timeouts

| Operation | Default |
|---|---|
| `create` | 5 minutes |
| `delete` | 5 minutes |

#### Import

```bash
terraform import airtelcloud_lb_virtual_server.http <lb_service_id>/<virtual_server_id>
```

---

## Backup & Protection

### airtelcloud_protection_plan

Manages a backup protection plan that defines schedule and retention policies.

~> **Warning:** The Airtel Cloud API does not support deletion of protection plans. Running `terraform destroy` will only remove the plan from Terraform state -- the plan will continue to exist in the Airtel Cloud platform.

Set `vm_name` to an existing VM. AZ (`selector_value`) and subnet header come from that VM. `selector_key` is always `AZ`; `retention_unit` is always `DAYS`. The API name is `{name}-daily` or `{name}-weekly`.

#### Example Usage

```terraform
resource "airtelcloud_protection_plan" "daily" {
  name              = "test"
  description       = "Daily backup with 30-day retention"
  vm_name           = airtelcloud_vm.web1.instance_name
  recurrence        = 1
  recurrence_period = "daily"
  retention         = 30
}
```

#### Argument Reference

All arguments force replacement on change (protection plans are immutable).

| Argument | Type | Required | Description |
|---|---|---|---|
| `name` | String | Yes | Plan name (API suffix `-daily` / `-weekly` is added). |
| `description` | String | Yes | Plan description. |
| `vm_name` | String | Yes | Existing VM instance name. AZ and subnet are read from it. |
| `recurrence` | Number | Yes | Count of period units, 1–30. |
| `recurrence_period` | String | Yes | `daily` or `weekly`. |
| `retention` | Number | Yes | Retention in days, 1–365. |

#### Attribute Reference

| Attribute | Type | Description |
|---|---|---|
| `id` | String | Plan ID. |

#### Import

```bash
terraform import airtelcloud_protection_plan.daily <plan-id>
```

---

### airtelcloud_protection

Manages a backup protection policy for a compute instance. Links a VM to a protection plan with scheduling options. Supports in-place updates for name, description, schedule, and plan assignment.

#### Example Usage

```terraform
resource "airtelcloud_protection" "web_server" {
  description     = "Backup policy for web server"
  vm_name         = airtelcloud_vm.web1.instance_name
  protection_plan = airtelcloud_protection_plan.daily.id
  start_date      = "10/06/2026"
  start_time      = "02:00 AM"
}
```

Policy `name` is the VM name. `compute_id` is looked up from `vm_name`.

#### Argument Reference

| Argument | Type | Required | Description |
|---|---|---|---|
| `vm_name` | String | Yes | VM `instance_name`. Sent as form `name`. Forces new resource. |
| `protection_plan` | String | Yes | Plan UUID or console name. Prefer `.id`. |
| `description` | String | No | Policy description. Updatable. |
| `policy_type_id` | String | No | Policy type ID. |
| `enable_scheduler` | String | No | Compatibility only; console create does not send this. |
| `start_date` | String | No | `YYYY-MM-DD` or `MM/DD/YYYY`. Mutually exclusive with `weekday`. |
| `end_date` | String | No | Schedule end date. Updatable. |
| `start_time` | String | No | IST `HH:MM` or `H:MM AM/PM`. |
| `weekday` | String | No | `monday`..`sunday`. Mutually exclusive with `start_date`. |

#### Attribute Reference

| Attribute | Type | Description |
|---|---|---|
| `id` | String | Protection policy ID. |
| `status` | String | Current status. |
| `region` | String | Region. |
| `az_name` | String | Availability zone. |
| `created` | String | Creation timestamp. |

#### Import

```bash
terraform import airtelcloud_protection.web_server <protection-id>
```

---

## Additional Resources

The following resources are available in the provider but were not included in the main walkthrough because they require specific prerequisites.

### airtelcloud_vpc_peering

Creates a peering connection between two VPCs. Requires two existing VPCs.

```terraform
resource "airtelcloud_vpc_peering" "example" {
  name            = "vpc-peering"
  description     = "VPC peering between two networks"
  vpc_source_name = "vpc-1"
  vpc_target_name = "vpc-2"
  az              = "S2"
  region          = "south"
  is_pcl_enabled  = false

  timeouts {
    create = "25m"
    delete = "15m"
  }
}
```

| Argument | Type | Required | Description |
|---|---|---|---|
| `name` | String | Yes | Peering name. Forces new resource. |
| `az` | String | Yes | Availability zone. Forces new resource. |
| `region` | String | Yes | Region. Forces new resource. |
| `description` | String | No | Description. Forces new resource. |
| `vpc_source_id` | String | No | Source VPC ID. One of `vpc_source_id` or `vpc_source_name` required. |
| `vpc_source_name` | String | No | Source VPC name. |
| `vpc_target_id` | String | No | Target VPC ID. One of `vpc_target_id` or `vpc_target_name` required. |
| `vpc_target_name` | String | No | Target VPC name. |
| `is_pcl_enabled` | Bool | No | Enable peering control list. |
| `allowed_subnet_list` | List of String | No | Allowed subnet IDs (only when `is_pcl_enabled = true`). |
| `blocked_subnet_list` | List of String | No | Blocked subnet IDs (only when `is_pcl_enabled = true`). |

Timeouts: create (5m default), delete (5m default). Import: `terraform import airtelcloud_vpc_peering.example <id>`

---

### airtelcloud_compute_snapshot

Creates an immutable point-in-time snapshot of a VM. Requires an existing compute instance.

```terraform
resource "airtelcloud_compute_snapshot" "web_snapshot" {
  compute_id    = airtelcloud_vm.web1.id
  snapshot_name = "web1-snapshot"

  timeouts {
    create = "15m"
    delete = "10m"
  }
}

# Alternatively, reference the compute by name (resolved to compute_id at apply):
resource "airtelcloud_compute_snapshot" "web_snapshot_by_name" {
  compute_name  = "web1"
  snapshot_name = "web1-snapshot"
}
```

| Argument | Type | Required | Description |
|---|---|---|---|
| `compute_id` | String | Conditional | VM ID to snapshot. Forces new resource. Provide exactly one of `compute_id` or `compute_name`. Computed when `compute_name` is used. |
| `compute_name` | String | Conditional | VM name to snapshot; resolved to `compute_id` at apply. Provide exactly one of `compute_id` or `compute_name`. |
| `snapshot_name` | String | Yes | Name to give the snapshot. Forces new resource. |

Computed: `id` (UUID), `name`, `status`, `is_active`, `is_image`, `image_id`, `created`, `updated`. Timeouts: create (10m default), delete (10m default).

Import with either the snapshot UUID alone, or `<compute_id>:<snapshot_uuid>` (which skips a project-wide lookup):

```shell
terraform import airtelcloud_compute_snapshot.web_snapshot <snapshot_uuid>
terraform import airtelcloud_compute_snapshot.web_snapshot <compute_id>:<snapshot_uuid>
```

-> **Note:** Snapshots are immutable and cannot be updated.

---

### airtelcloud_lb_certificate

Uploads an SSL certificate to a load balancer service for HTTPS termination. Requires PEM-encoded certificate files.

```terraform
resource "airtelcloud_lb_certificate" "web_cert" {
  lb_service_id   = airtelcloud_lb_service.web_lb.id
  name            = "web-cert"
  ssl_cert        = file("${path.module}/certs/server.pem")
  ssl_private_key = file("${path.module}/certs/server-key.pem")
}
```

| Argument | Type | Required | Description |
|---|---|---|---|
| `lb_service_id` | String | Yes | Parent LB service ID. Forces new resource. |
| `name` | String | Yes | Certificate name. Forces new resource. |
| `ssl_cert` | String | Yes | PEM-encoded certificate. Sensitive. Forces new resource. |
| `ssl_private_key` | String | Yes | PEM-encoded private key. Sensitive. Forces new resource. |
| `ca_cert` | String | No | PEM-encoded CA certificate. Sensitive. Forces new resource. |

Computed: `id`, `status`. Import: `terraform import airtelcloud_lb_certificate.web_cert <lb_service_id>/<certificate_id>`

-> **Note:** Certificate content is write-only and cannot be read back from the API.

---

## Resource Dependency Graph

The following diagram shows the provisioning order used in the complete example:

```
Security Group ──> Security Group Rules
                                                   ┌──> Compute Snapshot
VPC ──> Subnet ──> VM ──────────────────────┤
                    │                               └──> Protection ──> Protection Plan
                    │
                    ├──> Autoscaling Group (optional existing LB Service)
                    ├──> Volume (attach)
                    │
                    └──> Public IP ──> Policy Rule

File Storage ──> NFS Export Path

DNS Zone ──> DNS Record

LB Service ──> LB VIP ──────────────────┐
               LB Certificate ──────────┤
                                        └──> LB Virtual Server (references VM IPs)

Object Storage Bucket (independent)
```

---

## Importing Existing Resources

To import an existing Airtel Cloud resource into Terraform state:

```bash
terraform import <resource_type>.<name> <import_id>
```

### Import ID Formats

| Resource | Import ID Format | Example |
|---|---|---|
| `airtelcloud_security_group` | `<numeric-id>` | `42` |
| `airtelcloud_security_group_rule` | `<sg_id>/<rule_id>` | `42/10` |
| `airtelcloud_subnet` | `<vpc_name>/<subnet_id>` | `app-vpc/35df...` |
| `airtelcloud_public_ip` | `<uuid>` | `a1b2c3d4-...` |
| `airtelcloud_public_ip_policy_rule` | `<public_ip_id>/<target_vip>/<public_ip>/<rule_id>` | `uuid/10.1.1.5/203.0.113.5/uuid` |
| `airtelcloud_vm` | `<compute-id>` | `b603ccb5-...` |
| `airtelcloud_asg` | `<asg-uuid>` | `a1b2c3d4-...` |
| `airtelcloud_storage_bucket` | `<bucket-name>` | `my-bucket` |
| `airtelcloud_volume` | `<uuid>` | `a1b2c3d4-...` |
| `airtelcloud_file_storage` | `<id>` | `fs-abc123` |
| `airtelcloud_postgres` | `<cluster-uuid>` | `e9953b5d-...` |
| `airtelcloud_file_storage_export_path` | `<path-id>` | `exp-xyz789` |
| `airtelcloud_dns_zone` | `<zone-uuid>` | `a1b2c3d4-...` |
| `airtelcloud_dns_record` | `<zone_id>/<record_id>` | `zone-uuid/record-uuid` |
| `airtelcloud_lb_service` | `<lb-service-id>` | `lb-svc-1` |
| `airtelcloud_lb_vip` | `<lb_service_id>/<vip_id>` | `lb-svc-1/vip-1` |
| `airtelcloud_lb_virtual_server` | `<lb_service_id>/<vs_id>` | `lb-svc-1/vs-1` |
| `airtelcloud_lb_certificate` | `<lb_service_id>/<cert_id>` | `lb-svc-1/cert-1` |
| `airtelcloud_protection_plan` | `<plan-id>` | `1` |
| `airtelcloud_protection` | `<protection-id>` | `5` |
| `airtelcloud_vpc_peering` | `<peering-id>` | `peer-abc123` |
| `airtelcloud_compute_snapshot` | `<snapshot-uuid>` | `snap-uuid-1234` |

---

## Troubleshooting

### 401 Unauthorized

Verify your `api_key` and `api_secret` are correct. The provider uses HMAC-SHA256 authentication with a 120-second token expiry -- ensure your system clock is synchronized.

### Region Mismatch

Ensure the `region` in your provider configuration matches the region where your resources exist. The default is `south`.

### Timeout Errors

For resources that support timeouts (`subnet`, `lb_service`, `lb_virtual_server`, `public_ip`, `vpc_peering`, `compute_snapshot`, `asg`, `postgres`), increase the timeout value:

```terraform
timeouts {
  create = "30m"
  delete = "15m"
}
```

### Protection Plan Cannot Be Deleted

The Airtel Cloud API does not support deleting protection plans. Running `terraform destroy` removes the plan from Terraform state only. The plan continues to exist on the platform. This is expected behavior.

### Provider Not Found

If Terraform cannot find the provider, ensure the `required_providers` block is configured correctly and you have run `terraform init`. For local development builds, use `dev_overrides` in your Terraform CLI configuration -- see the [Getting Started Guide](getting-started) for details.
