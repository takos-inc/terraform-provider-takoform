---
page_title: "takoform_offering Data Source - takoform"
subcategory: ""
description: |-
  Resolves Takoform v1 Settlement Offerings advertised by the Host for a given exact Form URL.
---

# takoform_offering (Data Source)

Resolves Takoform v1 Settlement Offerings advertised by the Host for a given exact Form HTTPS URL.

When `offering_id` is omitted, the Host must advertise exactly one active Offering for `form`. Set `offering_id` (and optionally `revision`) to select a specific Offering when multiple Offerings exist.

## Example Usage

```hcl
data "takoform_offering" "db" {
  form = "https://vendor.example/forms/ManagedPostgres/1.0.0/"
}

output "offering_id" {
  value = data.takoform_offering.db.id
}

output "offering_revision" {
  value = data.takoform_offering.db.revision
}

output "pricing_model" {
  value = data.takoform_offering.db.pricing_model
}

output "tariff_components" {
  value = jsondecode(data.takoform_offering.db.prices_json)
}
```

## Schema

### Required

- `form` (String) Exact Takoform v1 Form HTTPS URL to look up Offerings for.

### Optional

- `offering_id` (String) Optional Offering ID to select when multiple Offerings exist for the Form.
- `revision` (String) Optional Offering revision to look up (requires `offering_id`). Resolves to the selected Offering's revision.

### Read-Only

- `accepted_methods` (List of String) Exact Payment Method URLs accepted by the resolved Offering.
- `billing_precision` (Number) Decimal billing precision (`0..8`) for the resolved Offering.
- `currency` (String) Resolved Offering billing asset or ISO 4217 currency code (`Offering.asset`).
- `exit_grace_seconds` (Number) Exit grace period in seconds for the resolved Offering.
- `id` (String) Resolved Offering ID.
- `offerings_json` (String) Strict JSON array of all active Offerings advertised by the Host for this Form.
- `prices_json` (String) Strict JSON array of the resolved Offering's tariff components.
- `pricing_model` (String) Resolved Offering pricing model (`free`, `metered`, or `included`).
- `tax_mode` (String) Resolved Offering tax mode (`exclusive` or `inclusive`).
- `terms_url` (String) Terms URL for the resolved Offering.
