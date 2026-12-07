data "takoform_host" "this" {}

output "host_api" {
  value = data.takoform_host.this.api
}

output "supported_forms" {
  value = [for f in data.takoform_host.this.forms : f.form]
}
