---
page_title: "airtelcloud_lb_service Resource - Airtel Cloud"
subcategory: "Networking"
description: |-
  Creates an Airtel Cloud load balancer service.
---

# airtelcloud_lb_service (Resource)

Creates a load balancer that spreads incoming traffic across your servers.

Pick the VPC and subnet by the names you see in the console (`vpc_name` and `subnet_name`). Airtel Cloud automatically sets up high availability and selects the load balancer size for you, so you do not need to configure them.

| Console field | Argument | Required |
|---|---|---|
| Name | `name` | No |
| Description | `description` | No |
| VPC | `vpc_name` (or `vpc_id`) | Yes |
| Subnet | `subnet_name` (or `subnet_id`) | Yes |

Use a VIP subnet (such as a `Zonal VIP` subnet) for `subnet_name`. After creating the load balancer service, add a VIP with `airtelcloud_lb_vip` and routing rules with `airtelcloud_lb_virtual_server`.

## Example Usage

### Basic load balancer (recommended)

Use the VPC name and subnet name shown in the console:

```terraform
resource "airtelcloud_lb_service" "example" {
  name        = "my-lb-service"
  description = "Production load balancer"
  vpc_name    = "my-vpc"
  subnet_name = "my-vip-subnet"

  timeouts {
    create = "15m"
    delete = "10m"
  }
}
```

### Using IDs instead of names

If you already have the VPC ID and subnet ID (for example from another Terraform resource), use `vpc_id` and `subnet_id`:

```terraform
resource "airtelcloud_lb_service" "by_id" {
  name      = "my-lb-service"
  vpc_id    = airtelcloud_vpc.main.id
  subnet_id = airtelcloud_subnet.zonal_vip.id
}
```

## What happens if you change something later

Any change to `name`, `description`, `vpc_name`, `vpc_id`, `subnet_name`, or `subnet_id` deletes the existing load balancer and creates a new one.

Create waits until the load balancer is `Active` (or `Created`). Delete waits until it is removed. Both wait up to 10 minutes by default; increase `timeouts` if needed.

## Argument Reference

### Required

Set one VPC argument and one subnet argument (do not set both name and ID for the same one):

- `vpc_name` (String) - VPC name shown in the console. Cannot be used with `vpc_id`.
- `vpc_id` (String) - VPC ID. Cannot be used with `vpc_name`.
- `subnet_name` (String) - VIP subnet name inside the VPC. Cannot be used with `subnet_id`.
- `subnet_id` (String) - VIP subnet ID. Cannot be used with `subnet_name`.

### Optional

- `name` (String) - Name for the load balancer.
- `description` (String) - Short note describing what this load balancer is for.

### Timeouts

- `create` (String) - How long to wait for creation to finish. Default: `10m`.
- `delete` (String) - How long to wait for deletion to finish. Default: `10m`.

## Attribute Reference

Values returned by Airtel Cloud after the load balancer is created:

- `id` (String) - Load balancer ID. Pass this to `airtelcloud_lb_vip` and `airtelcloud_lb_virtual_server`.
- `vpc_id` (String) - VPC ID.
- `subnet_id` (String) - Subnet ID.
- `flavor_id` (Number) - Load balancer size ID chosen automatically by Airtel Cloud.
- `status` (String) - Provisioning status (for example `Active` or `Created`).
- `operating_status` (String) - Operating health status.
- `az_name` (String) - Availability zone where the load balancer runs.
- `created` (String) - Time when the load balancer was created.

## Import

To bring an existing load balancer under Terraform management, import it using its ID:

```shell
terraform import airtelcloud_lb_service.example <load-balancer-service-id>
```

Then run `terraform plan` to confirm your configuration matches the existing load balancer.
