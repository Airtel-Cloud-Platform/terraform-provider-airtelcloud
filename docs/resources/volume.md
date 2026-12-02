---
page_title: "airtelcloud_volume Resource - Airtel Cloud"
subcategory: "Storage"
description: |-
  Manages an Airtel Cloud block storage volume.
---

# airtelcloud_volume (Resource)

Creates a disk you can attach to a virtual machine, or leave unused until you need it.

Set `type` to the name you see in the console. Capital letters do not matter. `standard performance` and `Standard Performance` are the same.

| What you need the disk for | Type this in `type` |
|---|---|
| Files you do not open often | `Base Performance` |
| Everyday files | `Standard Performance` |
| Files that should open faster | `High Performance` |
| A busy application | `Ultra Performance` |
| The fastest disk | `Extreme performance` |

Start with `Standard Performance` unless you were told to use another one.

A virtual machine's own root disk is different. On a VM in zone N1, set `volume_type_id = "33"`. That number is the Default backend and is only for the root disk. For an extra disk on the VM, use a number instead of the name:

| Name | Number for an extra disk on a VM in zone N1 |
|---|---|
| Base Performance | `31` |
| Standard Performance | `3` |
| High Performance | `1` |
| Ultra Performance | `45` |
| Extreme performance | `50` |

If the VM is in S1, S2, or another zone, copy the number shown next to that name in the console. The name stays the same. The number changes.

`size` is in GB. The smallest disk is 50. Go up in steps of 5 (50, 55, 60) up to 4095. You can make a disk bigger later. You cannot make it smaller.

## Example Usage

### Standard volume

```terraform
resource "airtelcloud_volume" "data" {
  name              = "data-volume"
  size              = 100
  availability_zone = "S1"
  vpc_name          = "copper-vpc1"
  subnet_name       = "app-subnet"
  type              = "Standard Performance"
}
```

### Extreme performance volume, encrypted and attached

```terraform
resource "airtelcloud_volume" "encrypted" {
  name              = "encrypted-volume"
  size              = 100
  availability_zone = "S1"
  vpc_name          = "copper-vpc1"
  subnet_name       = "app-subnet"
  type              = "Extreme performance"

  compute_name  = "web-1"
  is_encrypted  = true
  enable_backup = true
  labels        = ["app"]
}
```

### Base Performance volume

```terraform
resource "airtelcloud_volume" "base" {
  name              = "archive-volume"
  size              = 200
  availability_zone = "S1"
  vpc_name          = "copper-vpc1"
  subnet_name       = "app-subnet"
  type              = "Base Performance"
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
  type              = "Standard Performance"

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
- `type` (String) - Disk speed. Use `Base Performance`, `Standard Performance`, `High Performance`, `Ultra Performance`, or `Extreme performance`. Start with `Standard Performance`. A VM root disk in zone N1 is not set here. On the VM, use `volume_type_id = "33"`.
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
