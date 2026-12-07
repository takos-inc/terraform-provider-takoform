# Lookup by exact Host-issued Resource UID:
data "takoform_resource" "by_id" {
  id = "res-01JEXAMPLEUID000000000000"
}

# Or lookup by exact Form URL and portable Resource name:
data "takoform_resource" "by_form_and_name" {
  form = "https://vendor.example/forms/ManagedPostgres/1.0.0/"
  name = "shared-analytics-db"
}
