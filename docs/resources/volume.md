---
page_title: "airtelcloud_volume Resource - Airtel Cloud"
subcategory: "Storage"
description: |-
  Manages an Airtel Cloud block storage volume.
---

# airtelcloud_volume (Resource)

Creates a block storage volume in a VPC subnet. You can leave it unattached, or attach it to a virtual machine with `compute_name`.

Pick `type` from the same three tiers shown in the console. The provider matches the console label, and letter case does not matter.

| Console option | Set `type` to |
|---|---|
| Base | `Base` |
| Standard | `Standard` |
| High Performance | `High Performance` |

If the console shows a longer label, such as `Standard Performance` or `High Performance`, copy that text. An unknown tier fails at apply and lists the tiers available in that subnet.

## Example Usage

### Standard volume

```terraform
resource "airtelcloud_volume" "data" {
  name              = "data-volume"
  size              = 100
  availability_zone = "S1"
  vpc_name          = "copper-vpc1"
  subnet_name       = "app-subnet"
  type              = "Standard"
}
```

### High Performance volume, encrypted and attached

```terraform
resource "airtelcloud_volume" "encrypted" {
  name              = "encrypted-volume"
  size              = 100
  availability_zone = "S1"
  vpc_name          = "copper-vpc1"
  subnet_name       = "app-subnet"
  type              = "High Performance"

  compute_name  = "web-1"
  is_encrypted  = true
  enable_backup = true
  labels        = ["app"]
}
```

### Base volume

```terraform
resource "airtelcloud_volume" "base" {
  name              = "archive-volume"
  size              = 200
  availability_zone = "S1"
  vpc_name          = "copper-vpc1"
  subnet_name       = "app-subnet"
  type              = "Base"
}
```

### Move the volume to another virtual machine

Change `compute_name`. Terraform detaches the volume from the old virtual machine and attaches it to the new one. The volume is not recreated.

```terraform
resource "airtelcloud_volume" "data" {
  name              = "data-volume"
  size              = 100
  availability_zone = "S1"
  vpc_name          = "copper-vpc1"
  subnet_name       = "app-subnet"
  type              = "Standard"

  compute_name = "web-2"
}
```

## What you can change later

| Change | What happens |
|---|---|
| Increase `size` | The volume grows in place. Size must stay between 50 and 4095 GB. A smaller size is rejected. |
| `name`, `labels`, `enable_backup` | Updated in place. |
| `compute_name` | Detaches from the current virtual machine, then attaches to the new one. Leave it unset to keep the volume unattached. |
| `vpc_name`, `subnet_name`, `is_encrypted`, `bootable` | Terraform creates a new volume. |
| `type`, `availability_zone` | Do not change these on an existing volume. Create a new volume in the tier or zone you want. |

Destroy detaches the volume from its virtual machine, then deletes the volume and its data.

## Argument Reference

### Required

- `name` (String) - Volume name.
- `size` (Number) - Size in GB. Minimum 50, maximum 4095. You can increase it later. You cannot shrink it.
- `availability_zone` (String) - Zone shown in the console, such as `S1`.
- `type` (String) - Console tier: `Base`, `Standard`, or `High Performance`.
- `vpc_name` (String) - VPC name. Changing it creates a new volume.
- `subnet_name` (String) - Subnet name in that VPC. Changing it creates a new volume.

### Optional

- `compute_name` (String) - Virtual machine to attach. Leave it out for an unattached volume. Changing it moves the attachment.
- `labels` (List of String) - Labels. Applied after the volume is created.
- `is_encrypted` (Boolean) - Encrypt the volume. Default: `false`. Changing it creates a new volume.
- `bootable` (Boolean) - Bootable volume. Default: `false`. Changing it creates a new volume.
- `enable_backup` (Boolean) - Enable backup. Default: `false`.

## Attribute Reference

- `id` (Number) - Numeric volume ID.
- `uuid` (String) - Volume UUID. Use this to import.
- `provider_volume_id` (String) - Provider volume ID.
- `status` (String) - Current status, such as `available` or `in-use`.
- `attached_to` (String) - Compute ID when the volume is attached.
- `attachment_device` (String) - Device name when attached, such as `/dev/sdb`.

## Import

Import with the volume UUID:

```shell
terraform import airtelcloud_volume.data <volume-uuid>
```
