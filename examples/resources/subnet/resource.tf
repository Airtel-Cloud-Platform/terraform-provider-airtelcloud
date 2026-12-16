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

# Create a private subnet
resource "airtelcloud_subnet" "private" {
  vpc_name           = "app-vpc"
  name               = "${var.resource_prefix}-tf1-subnet"
  ipv4_address_space = "10.1.19.0/24"
  subnet_sub_role    = "Private"
  availability_zone  = "S2"
  labels             = ["Provider Test"]

  timeouts {
    create = "5m"
    delete = "4m"
  }
}

# Create a VIP subnet
#resource "airtelcloud_subnet" "vip" {
#  vpc_name           = "app-vpc"
#  name               = "${var.resource_prefix}-vip-subnet"
#  ipv4_address_space = "10.1.12.0/24"
#  availability_zone  = "S2"
#  subnet_sub_role    = "Zonal VIP"
#  labels             = ["VIP Provider Test"]
#  description        = "VIP subnet for load balancers"
#
#  timeouts {
#    create = "5m"
#    delete = "4m"
#  }
#}

# Output subnet details
output "private_subnet_id" {
  description = "ID of the private subnet"
  value       = airtelcloud_subnet.private.id
}

#output "vip_subnet_id" {
#  description = "ID of the VIP subnet"
#  value       = airtelcloud_subnet.vip.id
#}
