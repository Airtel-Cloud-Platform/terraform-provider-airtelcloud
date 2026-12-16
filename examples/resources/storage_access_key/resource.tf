terraform {
  required_providers {
    airtelcloud = {
      source  = "Airtel-Cloud-Platform/airtelcloud"
      version = "2.0.6"
    }
  }
}

provider "airtelcloud" {
  api_endpoint = "https://south.cloud.airtel.in"
  api_key      = var.airtel_api_key
  api_secret   = var.airtel_api_secret
  region       = "south"
  organization = var.organization
  project_name = var.project_name
}

variable "airtel_api_key" {
  description = "Airtel Cloud API key"
  type        = string
  sensitive   = true
}

variable "airtel_api_secret" {
  description = "Airtel Cloud API secret"
  type        = string
  sensitive   = true
}

variable "organization" {
  description = "organization for the resources"
  type        = string
}

variable "project_name" {
  description = "Project for the resources"
  type        = string
}

# Bucket-scoped access key
resource "airtelcloud_storage_access_key" "bucket_key" {
  bucket_name = "pktest1312-s2"
  read_only   = false
  expiry      = 2592000
}

output "storage_url" {
  value = airtelcloud_storage_access_key.bucket_key.url
}

output "storage_access_key" {
  value     = airtelcloud_storage_access_key.bucket_key.access_key
  sensitive = true
}

output "storage_secret_key" {
  value     = airtelcloud_storage_access_key.bucket_key.secret_key
  sensitive = true
}
