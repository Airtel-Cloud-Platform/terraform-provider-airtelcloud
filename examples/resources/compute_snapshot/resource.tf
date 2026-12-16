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
  region       = "north"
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

variable "airtel_role_acr" {
  description = "Cloud IAM role ACR to assume via STS"
  type        = string
}

variable "organization" {
  description = "organization for the resources"
  type        = string
}

variable "project_name" {
  description = "Project for the resources"
  type        = string
}

variable "resource_prefix" {
  description = "Prefix for resource names"
  type        = string
  default     = "tft"
}

# Create a snapshot of a compute instance.
#
# Specify the target compute by ID or by name (exactly one of compute_id /
# compute_name). When compute_name is set it is resolved to compute_id at apply.
#
# Import an existing snapshot with either of:
#   terraform import airtelcloud_compute_snapshot.example <snapshot_uuid>
#   terraform import airtelcloud_compute_snapshot.example <compute_id>:<snapshot_uuid>
resource "airtelcloud_compute_snapshot" "example" {
  #compute_id = "aa8ad6fc-5400-452f-95ee-8ecb95a7f3d4"
  # Or reference the compute by name instead of compute_id:
  compute_name  = "aakash"
  snapshot_name = "${var.resource_prefix}-snapshot"

  timeouts {
    create = "10m"
    delete = "10m"
  }
}

# Output snapshot details
output "snapshot_id" {
  description = "ID of the compute snapshot"
  value       = airtelcloud_compute_snapshot.example.id
}

output "snapshot_name" {
  description = "Name of the compute snapshot"
  value       = airtelcloud_compute_snapshot.example.name
}

output "snapshot_status" {
  description = "Status of the compute snapshot"
  value       = airtelcloud_compute_snapshot.example.status
}

output "snapshot_is_active" {
  description = "Whether the snapshot is active"
  value       = airtelcloud_compute_snapshot.example.is_active
}

output "snapshot_created" {
  description = "Creation timestamp of the snapshot"
  value       = airtelcloud_compute_snapshot.example.created
}
