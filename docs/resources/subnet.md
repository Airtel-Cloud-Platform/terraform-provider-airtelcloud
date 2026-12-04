---
page_title: "airtelcloud_subnet Resource - Airtel Cloud"
subcategory: "Networking"
description: |-
  Manages an Airtel Cloud VPC subnet.
---

# airtelcloud_subnet (Resource)

Creates a subnet in a VPC. Set `vpc_name` to the VPC name. The provider looks up the VPC ID.

| Console field | Argument | Required |
|---|---|---|
| Name | `name` | Yes |
| Description | `description` | No |
| Subnet Sub Role | `subnet_sub_role` | Yes |
| Availability Zone | `availability_zone` | Yes for `Private` and `Zonal VIP`; omit for `Regional VIP` |
| IPv4 CIDR | `ipv4_address_space` | Yes |
| Labels | `labels` | No |

`subnet_sub_role` is one of the three console roles:

| Console option | Set `subnet_sub_role` to |
|---|---|
| Private | `Private` |
| Zonal VIP | `Zonal VIP` |
| Regional VIP | `Regional VIP` |

## Example Usage

### Private subnet

```terraform
resource "airtelcloud_subnet" "private" {
  vpc_name           = "app-vpc"
  name               = "app-private"
  description        = "Application servers"
  subnet_sub_role    = "Private"
  availability_zone  = "S1"
  ipv4_address_space = "10.1.14.0/24"
  labels             = ["app"]

  timeouts {
    create = "10m"
    delete = "10m"
  }
}
```

### Zonal VIP subnet

Use this role for a load balancer VIP in one zone.

```terraform
resource "airtelcloud_subnet" "zonal_vip" {
  vpc_name           = "app-vpc"
  name               = "app-zonal-vip"
  subnet_sub_role    = "Zonal VIP"
  availability_zone  = "S1"
  ipv4_address_space = "10.1.20.0/24"
}
```

### Regional VIP subnet

Regional VIP subnets span the provider `region` rather than a single zone. Omit `availability_zone`.

```terraform
resource "airtelcloud_subnet" "regional_vip" {
  vpc_name           = "app-vpc"
  name               = "app-regional-vip"
  subnet_sub_role    = "Regional VIP"
  ipv4_address_space = "10.1.21.0/24"
}
```

## What you can change later

| Change | What happens |
|---|---|
| `description` | Updated in place. |
| `name`, `subnet_sub_role`, `availability_zone`, `ipv4_address_space`, `vpc_name` | Terraform creates a new subnet. |
| `labels` | Sent when the subnet is created. A later change is not applied to the existing subnet. |

Create waits until the subnet state is `Allocated`. Delete waits until the subnet is gone. Both default to 10 minutes.

## Argument Reference

### Required

- `vpc_name` (String) - VPC name. The provider looks up the VPC ID. Changing it creates a new subnet.
- `name` (String) - Subnet name. Changing it creates a new subnet.
- `subnet_sub_role` (String) - `Private`, `Zonal VIP`, or `Regional VIP`. Changing it creates a new subnet.
- `ipv4_address_space` (String) - IPv4 CIDR, such as `10.1.14.0/24`. Changing it creates a new subnet.

### Optional

- `availability_zone` (String) - Zone shown in the console, such as `S1`. Required for `Private` and `Zonal VIP` subnets; omit for `Regional VIP`. Changing it creates a new subnet.
- `description` (String) - Description. You can change this later.
- `labels` (List of String) - Labels sent at create.

### Timeouts

- `create` (String) - Time to wait for state `Allocated`. Default: `10m`.
- `delete` (String) - Time to wait for the subnet to disappear. Default: `10m`.

## Attribute Reference

- `id` (String) - Subnet ID.
- `state` (String) - Current state, such as `Allocated`.
- `region` (String) - Region returned by the API.
- `ipv6_address_space` (String) - IPv6 address space, when the API returns one.
- `created_by` (String) - User who created the subnet.
- `create_time` (String) - Creation time.

## Import

Import with the VPC name and the subnet ID:

```shell
terraform import airtelcloud_subnet.private <vpc_name>/<subnet_id>
```
