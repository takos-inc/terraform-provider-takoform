---
page_title: "takoform_resource Resource - takoform"
subcategory: ""
description: |-
  Manages any Takoform v1 (takoform.com/v1) Resource identified by its exact Form URL on the configured Host, supporting third-party Forms, Settlement, Write-Only privateInputs, and native multi-provider composition.
---

# takoform_resource (Resource)

Manages any **Takoform v1** (`takoform.com/v1`) Resource identified by its exact Form HTTPS URL on the configured Host.

- Compares `spec_json` semantically (ignoring JSON key ordering and whitespace) for zero-drift plans.
- Supports Settlement Offerings (`offering_id`, `offering_revision`, `allowance_id`) with automatic single-offering selection and in-place billing updates.
- Supports Write-Only `private_inputs_wo` + `private_inputs_wo_version` (OpenTofu >= 1.11 / Terraform >= 1.11), guaranteeing secrets are never written to state and are automatically replaced with `[REDACTED]` in diagnostics.
- Automatically determines whether `spec_json` or `private_inputs_wo_version` updates happen in place (`update = true`) or require replacement (`update = false`) based on the Host's Form support metadata.

## Example Usage

```hcl
variable "db_password" {
  type      = string
  sensitive = true
}

resource "takoform_resource" "analytics_db" {
  form = "https://vendor.example/forms/ManagedPostgres/1.0.0/"
  name = "analytics-db"

  spec_json = jsonencode({
    plan   = "small"
    region = "iad"
  })

  private_inputs_wo = {
    BOOTSTRAP_PASSWORD = var.db_password
  }
  private_inputs_wo_version = "1"
}

output "db_uid" {
  value = takoform_resource.analytics_db.id
}

output "db_host" {
  value = jsondecode(takoform_resource.analytics_db.output_json).host
}
```

## Schema

### Required

- `form` (String) Exact Takoform v1 Form HTTPS URL (for example `https://forms.example/forms/Widget/1.0.0/`) supported by the configured Host. Changing this forces replacement.
- `name` (String) Portable Takoform Resource name (1..128 ASCII letters, digits, `.`, `_`, or `-`, starting with an ASCII letter or digit). Changing this forces replacement.

### Optional

- `allowance_id` (String) Optional Settlement Allowance ID (`settlement.allowanceId`). Defaults to provider `settlement_allowance_id` (`TAKOFORM_ALLOWANCE_ID`) for paid (`metered` or `included`) Offerings. Omit for `free` Offerings. Updated in place.
- `client_reference` (String) Optional caller-supplied correlation identifier (UTF-8, at most 128 Unicode scalar values). Generated automatically as a UUID when omitted for create crash recovery. Changing a configured value forces replacement.
- `force_update` (Boolean) When `true`, sends `force: true` on update to request Host reconciliation even without a `spec_json` change.
- `offering_id` (String) Optional Settlement Offering ID (`settlement.offering.id`). Auto-selected when the Host advertises exactly one active Offering for this Form. Updated in place.
- `offering_revision` (String) Optional Settlement Offering revision (`settlement.offering.revision`). Requires `offering_id`. Updated in place.
- `private_inputs_wo` (Map of String, Sensitive, Write-Only) Write-only map of secret key/value pairs delivered to the Host as `privateInputs` on apply. Never written to Terraform/OpenTofu state and redacted from all diagnostics. Must be paired with `private_inputs_wo_version`.
- `private_inputs_wo_version` (String) Non-empty version tag (1..128 UTF-8 characters) paired with `private_inputs_wo`. Stored in state to track rotations without storing secret values. Changing this value triggers secret delivery or replacement.
- `spec_json` (String) Strict JSON object encoding the Form's public desired spec (default `"{}"`; compared semantically ignoring key order and whitespace). Never place secrets here; use `private_inputs_wo` instead.

### Read-Only

- `confirmed_generation` (Number) Latest Host-confirmed desired-state generation, or `null` if initial creation has not yet been confirmed.
- `generation` (Number) Current desired-state generation counter on the Host, used for generation-fenced updates and deletes.
- `id` (String) Immutable Host-issued Resource UID. Pass this value to dependent resources and use it for import.
- `last_error_code` (String) Machine-readable error code from the Host's `lastError` object, or `null` when no error is recorded.
- `last_error_message` (String) Redacted human-readable error message from the Host's `lastError` object, or `null` when no error is recorded.
- `last_operation` (String) Identifier of the most recent Host Operation executed for this Resource.
- `observed_json` (String) Strict JSON encoding of the Host's observed state object for this Resource.
- `output_json` (String) Strict JSON encoding of the Host's output object for this Resource. Decode with `jsondecode()` to pass outputs to other Resources or Providers.
- `phase` (String) Current Host lifecycle phase of the Resource (for example `pending`, `idle`, or `error`).

## Import

Import any existing Takoform v1 Resource using its pure Host-issued Resource UID:

```shell
tofu import takoform_resource.analytics_db <resource-uid>
```

Or with an `import` block:

```hcl
import {
  to = takoform_resource.analytics_db
  id = "<resource-uid>"
}
```

After import, `private_inputs_wo` and `private_inputs_wo_version` remain `null` and introduce no drift unless you explicitly configure a secret rotation.
