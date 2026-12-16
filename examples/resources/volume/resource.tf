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

# Create a block storage volume with all common attributes
resource "airtelcloud_volume" "data_volume" {
  name              = "${var.resource_prefix}-storage-volume"
  size              = 50
  type              = "s1_wkld_ntp02_4iops_backend"
  availability_zone = "S1"
  compute_name      = "my-instance"

  # Networking
  vpc_name    = "copper-vpc01"
  subnet_name = "subnet-26jun"

  is_encrypted = false
  bootable     = false
}

# Create a secondary volume (alternative configuration)
#resource "airtelcloud_volume" "backup_volume" {
#  name              = "${var.resource_prefix}-backup-volume"
#  size              = 100
#  type              = "s1_wkld_ntp02_4iops_backend"
#  availability_zone = "S1"
#  compute_name      = "my-instance"
#
#  vpc_name    = "copper-vpc01"
#  subnet_name = "subnet-26jun"
#
#  is_encrypted = true
#  bootable     = false
#}

# Output volume details
output "data_volume_uuid" {
  description = "UUID of the data volume"
  value       = airtelcloud_volume.data_volume.uuid
}

output "data_volume_status" {
  description = "Status of the data volume"
  value       = airtelcloud_volume.data_volume.status
}

#output "backup_volume_uuid" {
#  description = "UUID of the backup volume"
#  value       = airtelcloud_volume.backup_volume.uuid
#}
