terraform {
  required_version = ">= 1.11.0"

  required_providers {
    takoform = {
      source  = "takos-inc/takoform"
      version = "~> 1.0"
    }
  }
}

# Inherits TAKOFORM_ENDPOINT, TAKOFORM_TOKEN (or TAKOFORM_TOKEN_FILE),
# and TAKOFORM_ALLOWANCE_ID from the environment.
provider "takoform" {}

variable "db_bootstrap_password" {
  type        = string
  sensitive   = true
  description = "Bootstrap secret delivered via Write-Only private_inputs_wo."
}

data "takoform_host" "this" {}

data "takoform_offering" "postgres" {
  form = "https://vendor.example/forms/ManagedPostgres/1.0.0/"
}

resource "takoform_resource" "analytics_db" {
  form              = "https://vendor.example/forms/ManagedPostgres/1.0.0/"
  name              = "analytics-db"
  offering_id       = data.takoform_offering.postgres.id
  offering_revision = data.takoform_offering.postgres.revision

  spec_json = jsonencode({
    plan   = "small"
    region = "iad"
  })

  private_inputs_wo = {
    BOOTSTRAP_PASSWORD = var.db_bootstrap_password
  }
  private_inputs_wo_version = "1"
}

output "host_api" {
  value = data.takoform_host.this.api
}

output "analytics_db_id" {
  value = takoform_resource.analytics_db.id
}

output "analytics_db_output" {
  value = jsondecode(takoform_resource.analytics_db.output_json)
}
