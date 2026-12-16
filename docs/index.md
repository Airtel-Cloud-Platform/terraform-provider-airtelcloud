---
page_title: "Airtel Cloud Provider"
description: |-
  The Airtel Cloud provider for Terraform allows you to manage Airtel Cloud resources.
---

# Airtel Cloud Provider

The Airtel Cloud provider allows Terraform to manage Airtel Cloud infrastructure resources such as virtual machines, volumes, VPCs, subnets, object storage buckets, file storage (NFS), and DNS records.

-> **New to this provider?** See the [Getting Started Guide](guides/getting-started) for a full walkthrough.

-> **Complete Resource Guide:** See the [User Guide](guides/user-guide) for all 26 resources with examples, argument references, and import instructions.

## Example Usage

```terraform
terraform {
  required_providers {
    airtelcloud = {
      source  = "Airtel-Cloud-Platform/airtelcloud"
      version = "2.0.6"
    }
  }
}

provider "airtelcloud" {
  api_endpoint = "https://iam-dev.cloud.airtel.in:8081/cmp-api"
  api_key      = var.airtel_api_key
  api_secret   = var.airtel_api_secret
  sts_endpoint = "https://cloud-console-iam-qa.apps.n1cs1ocp-prod-01.airteluat.cloud/iam-qa/iam/role/AssumeRoleWithAccessKey/?api-version=2026-06-02"
  role_acr     = var.airtel_role_acr
  region       = "south"
  organization = var.organization
  project_name = var.project_name
}
```

## Authentication

The provider authenticates exclusively using **Cloud IAM (APC SigV4)** and supports two modes:

1. **STS AssumeRole (Default)** — Provide `api_key`, `api_secret`, and `role_acr`. `api_endpoint` defaults to `https://iam-dev.cloud.airtel.in:8081/cmp-api` and `sts_endpoint` defaults to `https://cloud-console-iam-qa.apps.n1cs1ocp-prod-01.airteluat.cloud/iam-qa/iam/role/AssumeRoleWithAccessKey/?api-version=2026-06-02`, with automatic STS credential caching and refresh.
2. **Direct STS Credentials** — Provide temporary STS `api_key`, `api_secret`, and `session_token` (with optional `credential_expiration`) when using pre-issued temporary credentials.

You can supply credentials via provider configuration, environment variables, or Terraform variable files.

### Cloud IAM Configuration (STS AssumeRole — Default)

```terraform
provider "airtelcloud" {
  api_endpoint = "https://iam-dev.cloud.airtel.in:8081/cmp-api"
  api_key      = var.airtel_api_key
  api_secret   = var.airtel_api_secret
  sts_endpoint = "https://cloud-console-iam-qa.apps.n1cs1ocp-prod-01.airteluat.cloud/iam-qa/iam/role/AssumeRoleWithAccessKey/?api-version=2026-06-02"
  role_acr     = var.airtel_role_acr
  region       = "south"
  organization = var.organization
  project_name = var.project_name
  cell_id      = var.cell_id # optional; defaults to project_name
}
```

### Cloud IAM Configuration (Direct STS Credentials)

```terraform
provider "airtelcloud" {
  api_endpoint          = "https://iam-dev.cloud.airtel.in:8081/cmp-api"
  api_key               = var.sts_access_key_id
  api_secret            = var.sts_secret_access_key
  session_token         = var.sts_session_token
  credential_expiration = var.sts_expiration # optional RFC3339 UTC timestamp
  region                = "south"
  organization          = var.organization
  project_name          = var.project_name
}
```

### Environment Variables

```bash
export AIRTEL_API_KEY="your-iam-access-key"
export AIRTEL_API_SECRET="your-iam-secret-key"
export AIRTEL_ROLE_ACR="your-role-acr"

# Optional provider setting fallbacks
export AIRTEL_API_ENDPOINT="https://iam-dev.cloud.airtel.in:8081/cmp-api"
export AIRTEL_STS_ENDPOINT="https://cloud-console-iam-qa.apps.n1cs1ocp-prod-01.airteluat.cloud/iam-qa/iam/role/AssumeRoleWithAccessKey/?api-version=2026-06-02"
export AIRTEL_REGION="south"
export AIRTEL_ORGANIZATION="your-organization"
export AIRTEL_PROJECT_NAME="your-project"
export AIRTEL_SUBNET_ID="your-default-subnet-id"

# Optional Cloud IAM overrides / Direct STS mode
export AIRTEL_SESSION_TOKEN="your-sts-session-token"
export AIRTEL_CREDENTIAL_EXPIRATION="2026-11-06T18:00:00Z"
export AIRTEL_CELL_ID="your-cell-id"
export AIRTEL_AUTH_REGION="us-east-1"
export AIRTEL_AUTH_SERVICE="cmp-api"
```

### Using Variables

```terraform
variable "airtel_api_key" {
  description = "Cloud IAM access key"
  type        = string
  sensitive   = true
}

variable "airtel_api_secret" {
  description = "Cloud IAM secret key"
  type        = string
  sensitive   = true
}

variable "airtel_role_acr" {
  description = "Cloud IAM role ACR to assume via STS"
  type        = string
}

provider "airtelcloud" {
  api_key    = var.airtel_api_key
  api_secret = var.airtel_api_secret
  role_acr   = var.airtel_role_acr
  region     = "south"
}
```

## Configuration Reference

The following arguments are supported in the provider configuration:

- `api_endpoint` (Optional) - The Airtel Cloud IAM API gateway base URL. Defaults to `https://iam-dev.cloud.airtel.in:8081/cmp-api`. Env: `AIRTEL_API_ENDPOINT`.
- `api_key` (Required) - Cloud IAM long-term access key (default STS AssumeRole mode) or temporary STS `access_key_id` (with `session_token`). Env: `AIRTEL_API_KEY`.
- `api_secret` (Required) - Cloud IAM long-term secret key (default STS AssumeRole mode) or temporary STS `secret_access_key` (with `session_token`). Env: `AIRTEL_API_SECRET`.
- `role_acr` (Optional) - Cloud IAM role ACR to assume via STS. Required for the default STS AssumeRole mode unless authenticating with a direct STS `session_token`. Env: `AIRTEL_ROLE_ACR`.
- `sts_endpoint` (Optional) - Cloud IAM STS `AssumeRoleWithAccessKey` URL. Defaults to `https://cloud-console-iam-qa.apps.n1cs1ocp-prod-01.airteluat.cloud/iam-qa/iam/role/AssumeRoleWithAccessKey/?api-version=2026-06-02` in STS AssumeRole mode. Env: `AIRTEL_STS_ENDPOINT`.
- `region` (Optional) - The default region for resources. Defaults to `south`. Env: `AIRTEL_REGION`.
- `organization` (Optional) - Organization name or domain for Airtel Cloud. Env: `AIRTEL_ORGANIZATION`.
- `project_name` (Optional) - Project name for Airtel Cloud API calls. Env: `AIRTEL_PROJECT_NAME`.
- `subnet_id` (Optional) - Default subnet ID used for volume API provider lookup. Env: `AIRTEL_SUBNET_ID`.
- `session_token` (Optional, Sensitive) - Temporary STS session token for direct STS mode (or optional parent session token for STS AssumeRole). Env: `AIRTEL_SESSION_TOKEN`.
- `credential_expiration` (Optional, Sensitive) - RFC3339 UTC expiration timestamp for direct STS credentials. Env: `AIRTEL_CREDENTIAL_EXPIRATION`.
- `cell_id` (Optional) - Cell ID sent in the `Cellid` header. Defaults to `project_name` when omitted. Env: `AIRTEL_CELL_ID`.
- `auth_region` (Optional) - APC SigV4 signing scope region. Defaults to `us-east-1`. Env: `AIRTEL_AUTH_REGION`.
- `auth_service` (Optional) - APC SigV4 signing service name (e.g. `cmp-api`, `iam`, `orgs`). Defaults to `cmp-api`. Env: `AIRTEL_AUTH_SERVICE`.
- `allow_http` (Optional) - Allow plain HTTP endpoints for Cloud IAM authentication on trusted QA networks only. Defaults to `false`. Env: `AIRTEL_ALLOW_HTTP`.
- `insecure_skip_verify` (Optional) - Skip TLS certificate verification for Cloud IAM authentication on QA endpoints only. Defaults to `false`. Env: `AIRTEL_INSECURE_SKIP_VERIFY`.

## Available Resources

The provider supports the following 31 resources:

**Compute:**
- [`airtelcloud_vm`](resources/vm) - Virtual Machine
- [`airtelcloud_asg`](resources/asg) - Autoscaling Group
- [`airtelcloud_baremetal`](resources/baremetal) - Baremetal Server
- [`airtelcloud_kubernetes`](resources/kubernetes) - Kubernetes Cluster (CKP)
- [`airtelcloud_compute_snapshot`](resources/compute_snapshot) - Compute Snapshot

**Storage:**
- [`airtelcloud_volume`](resources/volume) - Block Storage Volume
- [`airtelcloud_storage_bucket`](resources/storage_bucket) - Object Storage Bucket
- [`airtelcloud_storage_access_key`](resources/storage_access_key) - Object Storage Access Key
- [`airtelcloud_file_storage`](resources/file_storage) - File Storage (NFS Volume)
- [`airtelcloud_file_storage_export_path`](resources/file_storage_export_path) - File Storage Export Path
- [`airtelcloud_baremetal_storage`](resources/baremetal_storage) - Baremetal Block Storage

**Database:**
- [`airtelcloud_postgres`](resources/postgres) - PostgreSQL Cluster
- [`airtelcloud_mssql`](resources/mssql) - Microsoft SQL Server Instance
- [`airtelcloud_mariadb`](resources/mariadb) - MariaDB Cluster

**Networking:**
- [`airtelcloud_vpc`](resources/vpc) - Virtual Private Cloud
- [`airtelcloud_subnet`](resources/subnet) - VPC Subnet
- [`airtelcloud_security_group`](resources/security_group) - Security Group
- [`airtelcloud_security_group_rule`](resources/security_group_rule) - Security Group Rule
- [`airtelcloud_vpc_peering`](resources/vpc_peering) - VPC Peering
- [`airtelcloud_lb_service`](resources/lb_service) - Load Balancer Service
- [`airtelcloud_lb_vip`](resources/lb_vip) - Load Balancer VIP
- [`airtelcloud_lb_certificate`](resources/lb_certificate) - Load Balancer Certificate
- [`airtelcloud_lb_virtual_server`](resources/lb_virtual_server) - Load Balancer Virtual Server

**Security:**
- [`airtelcloud_public_ip`](resources/public_ip) - Public IP reservation
- [`airtelcloud_public_ip_attachment`](resources/public_ip_attachment) - Public IP attach to VM or LB
- [`airtelcloud_public_ip_policy_rule`](resources/public_ip_policy_rule) - Public IP Policy Rule

**DNS:**
- [`airtelcloud_dns_zone`](resources/dns_zone) - DNS Zone
- [`airtelcloud_dns_record`](resources/dns_record) - DNS Record

**Alerting:**
- [`airtelcloud_alert`](resources/alert) - Metric Alert

**Backup:**
- [`airtelcloud_protection_plan`](resources/protection_plan) - Protection Plan
- [`airtelcloud_protection`](resources/protection) - Protection Policy

## Example Infrastructure

Here's an example that creates an object storage bucket and an NFS volume with an export path:

```terraform
# Create a private bucket with versioning
resource "airtelcloud_storage_bucket" "private_bucket" {
  name              = "tf-private-bucket"
  replication_type  = "Local"
  replication_tag   = "south_S1"
  availability_zone = "S1"
  versioning        = true
  object_locking    = false
}

# Create an NFS volume
resource "airtelcloud_file_storage" "basic" {
  name              = "basic-nfs"
  size              = "300"
  availability_zone = "S2"
}

# Create an NFS export path
resource "airtelcloud_file_storage_export_path" "nfsv4_export" {
  volume              = airtelcloud_file_storage.basic.name
  description         = "NFSv4 export for application servers"
  protocol            = "NFSv4"
  availability_zone   = "S2"
  nfs_export_path     = "/exports/app"
  default_access_type = "ReadWrite"
  default_user_squash = "RootSquash"
}
```

For a more complete example, see [`examples/complete/main.tf`](https://github.com/Airtel-Cloud-Platform/terraform-provider-airtelcloud/tree/main/examples/complete).

## Support and Contributing

For support, please refer to the [GitHub repository](https://github.com/Airtel-Cloud-Platform/terraform-provider-airtelcloud) or open an issue.

Contributions are welcome! Please read the contributing guidelines before submitting pull requests.
