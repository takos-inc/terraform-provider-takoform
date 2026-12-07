terraform {
  required_version = ">= 1.11.0"

  required_providers {
    takoform = {
      source  = "takos-inc/takoform"
      version = "~> 1.0"
    }
  }
}

variable "primary_endpoint" {
  type        = string
  description = "Exact origin of the primary Takoform v1 Host."
}

variable "primary_token" {
  type        = string
  sensitive   = true
  description = "Bearer token for the primary Host."
}

variable "secondary_endpoint" {
  type        = string
  description = "Exact origin of the secondary Takoform v1 Host."
}

variable "secondary_token" {
  type        = string
  sensitive   = true
  description = "Bearer token for the secondary Host."
}

variable "replication_secret" {
  type        = string
  sensitive   = true
  description = "Shared secret delivered to both Hosts via Write-Only private_inputs_wo."
}

provider "takoform" {
  endpoint = var.primary_endpoint
  token    = var.primary_token
}

provider "takoform" {
  alias    = "secondary"
  endpoint = var.secondary_endpoint
  token    = var.secondary_token
}

data "takoform_host" "primary" {}

data "takoform_host" "secondary" {
  provider = takoform.secondary
}

resource "takoform_resource" "primary_store" {
  form = "https://vendor.example/forms/ManagedStore/1.0.0/"
  name = "orders-primary"

  spec_json = jsonencode({
    role   = "primary"
    region = "us-east"
  })

  private_inputs_wo = {
    REPLICATION_TOKEN = var.replication_secret
  }
  private_inputs_wo_version = "1"
}

resource "takoform_resource" "secondary_replica" {
  provider = takoform.secondary
  form     = "https://vendor.example/forms/ManagedStoreReplica/1.0.0/"
  name     = "orders-replica"

  spec_json = jsonencode({
    upstream_uid      = takoform_resource.primary_store.id
    upstream_endpoint = jsondecode(takoform_resource.primary_store.output_json).endpoint
  })

  private_inputs_wo = {
    REPLICATION_TOKEN = var.replication_secret
  }
  private_inputs_wo_version = "1"

  lifecycle {
    create_before_destroy = true
  }
}

output "primary_host_name" {
  value = data.takoform_host.primary.name
}

output "secondary_host_name" {
  value = data.takoform_host.secondary.name
}

output "primary_store_id" {
  value = takoform_resource.primary_store.id
}

output "secondary_replica_id" {
  value = takoform_resource.secondary_replica.id
}
