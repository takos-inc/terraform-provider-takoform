---
page_title: "takoform_resource Data Source - takoform"
subcategory: ""
description: |-
  Reads an existing Takoform v1 Resource by exact UID (id) or by exact Form URL plus name (form and name).
---

# takoform_resource (Data Source)

Reads an existing Takoform v1 Resource in read-only mode, looked up either by its exact Host-issued UID (`id`) or by its exact Form HTTPS URL plus portable name (`form` and `name`).

Specify either `id` alone, or both `form` and `name` together — not both.

## Example Usage

### Lookup by Resource UID

```hcl
data "takoform_resource" "by_id" {
  id = "res-01JEXAMPLEUID000000000000"
}

output "resource_phase" {
  value = data.takoform_resource.by_id.phase
}
```

### Lookup by Form URL and Name

```hcl
data "takoform_resource" "by_form_and_name" {
  form = "https://vendor.example/forms/ManagedPostgres/1.0.0/"
  name = "shared-analytics-db"
}

output "shared_db_uid" {
  value = data.takoform_resource.by_form_and_name.id
}

output "shared_db_output" {
  value = jsondecode(data.takoform_resource.by_form_and_name.output_json)
}
```

## Schema

### Optional

- `form` (String) Exact Takoform v1 Form HTTPS URL. Must be set together with `name` and is mutually exclusive with `id`.
- `id` (String) Exact Host-issued Resource UID. Mutually exclusive with `form` and `name`.
- `name` (String) Portable Takoform Resource name. Must be set together with `form` and is mutually exclusive with `id`.

### Read-Only

- `client_reference` (String) Caller-supplied correlation identifier recorded on the Resource, or `null`.
- `confirmed_generation` (Number) Latest Host-confirmed desired-state generation, or `null` if not yet confirmed.
- `generation` (Number) Current desired-state generation counter on the Host.
- `last_error_code` (String) Machine-readable error code from `lastError`, or `null` when no error is recorded.
- `last_error_message` (String) Human-readable error message from `lastError`, or `null` when no error is recorded.
- `last_operation` (String) Identifier of the most recent Host Operation executed for this Resource.
- `observed_json` (String) Strict JSON encoding of the Resource's observed state object.
- `output_json` (String) Strict JSON encoding of the Resource's output object.
- `phase` (String) Current Host lifecycle phase of the Resource.
- `spec_json` (String) Strict JSON encoding of the Resource's desired spec object.
