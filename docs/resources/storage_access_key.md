---
page_title: "airtelcloud_storage_access_key Resource - Airtel Cloud"
subcategory: "Storage"
description: |-
  Creates an object storage access key so a program can upload and download files in a bucket.
---

# airtelcloud_storage_access_key (Resource)

Creates a login for object storage buckets. A program uses this key to upload and download files. It is not the console login, and it is not used for file storage.

Set `expiry` to how many seconds the key stays valid. Optionally set `bucket_name` to scope the key to a single bucket and `read_only` to restrict a bucket key to read-only access. Terraform creates the key and gives you three values to put in the program:

| Value | What to do with it |
|---|---|
| `url` | The address of the object storage service. |
| `access_key` | The key the program sends. |
| `secret_key` | The secret that proves the key is yours. |

## Example Usage

`2592000` is 30 days.

### Project-level access key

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

### Bucket-scoped access key

```terraform
resource "airtelcloud_storage_access_key" "bucket_key" {
  bucket_name = airtelcloud_storage_bucket.private_bucket.name
  read_only   = false
  expiry      = 2592000
}
```

After `terraform apply`, run `terraform output storage_secret_key` to see the secret. Copy `url`, `access_key`, and `secret_key` into the program that talks to the bucket.

## How long the key lasts

| Lifetime | Set `expiry` to |
|---|---|
| 1 day | `86400` |
| 7 days | `604800` |
| 30 days | `2592000` |
| 90 days | `7776000` |

Changing `expiry`, `bucket_name`, or `read_only` deletes this key and creates a new one. The program must be given the new `access_key` and `secret_key`. The old pair stops working.

`secret_key` is saved in the Terraform state file. The API does not return the full secret on a later read. Keep the state file private. If the state file is lost, create a new key.

## Argument Reference

### Required

- `expiry` (Number) - How long the key stays valid, in seconds. `2592000` is 30 days. Changing it deletes the key and creates a new one.

### Optional

- `bucket_name` (String) - Name of the object storage bucket to scope this access key to. Omit to create a project-level access key. Changing it deletes the key and creates a new one.
- `read_only` (Boolean) - Whether the bucket access key has read-only permissions. Defaults to `false` (read/write). Only supported when `bucket_name` is set. Changing it deletes the key and creates a new one.

## Attribute Reference

- `id` (String) - Same value as `access_key_id`.
- `access_key_id` (String) - Id used to find or delete this key.
- `access_key` (String, Sensitive) - Key the program sends.
- `secret_key` (String, Sensitive) - Secret for this key. Shown in full only when the key is created.
- `url` (String) - Object storage address.
- `create_time` (Number) - When the key was created, as a Unix time.
- `expiry_timestamp` (Number) - When the key stops working, as a Unix time.

## Import

Project-level access key:

```shell
terraform import airtelcloud_storage_access_key.application <access_key_id>
```

Bucket-scoped access key:

```shell
terraform import airtelcloud_storage_access_key.bucket_key <bucket_name>/<access_key_id>
```

Import does not recover `expiry` or `secret_key`. The next apply deletes the imported key and creates a new one. Create the key with Terraform when the program needs the secret.
