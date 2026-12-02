resource "airtelcloud_storage_access_key" "application" {
  # 30 days. Changing this deletes the key and creates a new one.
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
