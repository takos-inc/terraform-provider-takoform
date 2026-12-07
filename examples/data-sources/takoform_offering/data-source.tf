data "takoform_offering" "example" {
  form = "https://vendor.example/forms/ManagedPostgres/1.0.0/"
}

output "offering_id" {
  value = data.takoform_offering.example.id
}

output "offering_pricing_model" {
  value = data.takoform_offering.example.pricing_model
}

output "offering_currency" {
  value = data.takoform_offering.example.currency
}
