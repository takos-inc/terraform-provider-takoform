variable "api_secret" {
  type      = string
  sensitive = true
}

resource "takoform_resource" "example" {
  form = "https://vendor.example/forms/ManagedPostgres/1.0.0/"
  name = "analytics-db"

  spec_json = jsonencode({
    plan   = "small"
    region = "iad"
  })

  private_inputs_wo = {
    API_SECRET = var.api_secret
  }
  private_inputs_wo_version = "1"
}
