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
  description = "Organization for the resources"
  type        = string
}

variable "project_name" {
  description = "Project for the resources"
  type        = string
}

variable "mssql_password" {
  description = "Admin password for the MSSQL instance"
  type        = string
  sensitive   = true
}

# Network access by VPC and subnet. The subnet CIDR is allowed to connect.
resource "airtelcloud_mssql" "app" {
  name              = "hello"
  description       = "Application MSSQL instance"
  database_edition  = "web"
  collation         = "SQL_Latin1_General_CP1_CI_AS"
  features          = ["SQLENGINE"]
  compute_size      = "db.mssqlweb.uhper.cci.xlarge"
  storage_size      = 200
  storage_type      = "High Performance"
  availability_zone = "S1"
  vpc               = "copper-vpc1"
  subnet            = "temporal-subnet"
  db_name           = "AppDb"
  mssql_username    = "DbAdmin"
  password          = var.mssql_password

  backup = {
    protection_plan = "CH26_AZ1_PaaS_MSSQLIP_DAILY_FULL_2100_PP"
  }
}

# Network access by custom CIDR only. `vpc` and `subnet` are not needed.
# Create and delete each default to 30 minutes; raise them if your instance is slow (create typically takes about 14 minutes).
resource "airtelcloud_mssql" "cidr_only" {
  name              = "hello-cidr"
  database_edition  = "web"
  collation         = "SQL_Latin1_General_CP1_CI_AS"
  features          = ["SQLENGINE"]
  compute_size      = "db.mssqlweb.uhper.cci.xlarge"
  storage_size      = 200
  availability_zone = "S1"
  custom_cidr       = ["192.168.1.0/24"]
  db_name           = "AppDb"
  mssql_username    = "DbAdmin"
  password          = var.mssql_password

  timeouts {
    create = "45m"
    delete = "45m"
  }
}

output "mssql_id" {
  description = "UUID of the MSSQL instance"
  value       = airtelcloud_mssql.app.id
}

output "mssql_status" {
  description = "Status of the MSSQL instance"
  value       = airtelcloud_mssql.app.status
}

output "mssql_version" {
  description = "Version resolved from the selected edition"
  value       = airtelcloud_mssql.app.version
}
