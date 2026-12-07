---
page_title: "takoform_host Data Source - takoform"
subcategory: ""
description: |-
  Reads Takoform v1 Host discovery metadata and the catalog of Forms supported by the configured Host.
---

# takoform_host (Data Source)

Reads Takoform v1 Host discovery metadata (`/.well-known/takoform`) and the catalog of Forms supported by the configured Host.

## Example Usage

```hcl
data "takoform_host" "this" {}

output "host_api" {
  value = data.takoform_host.this.api
}

output "supported_form_urls" {
  value = [for f in data.takoform_host.this.forms : f.form]
}

output "settlement_enabled" {
  value = data.takoform_host.this.settlement_enabled
}
```

## Schema

### Read-Only

- `api` (String) Takoform protocol API identifier advertised by the Host (`takoform.com/v1`).
- `base_url` (String) Exact Host API base URL discovered at `/.well-known/takoform`.
- `documentation` (String) Optional Host documentation URL advertised in discovery, or `null` if omitted.
- `forms` (Attributes List) Catalog of Takoform v1 Forms supported by this Host. (see [below for nested schema](#nestedatt--forms))
- `login` (Boolean) Whether the Host advertises Direct Login support.
- `name` (String) Optional human-readable Host name advertised in discovery, or `null` if omitted.
- `private_inputs` (Boolean) Whether the Host supports apply-time `privateInputs`.
- `public_forms` (Boolean) Whether the Host allows unauthenticated reads of the Form catalog.
- `settlement_enabled` (Boolean) Whether the Host advertises Settlement support.
- `terms_url` (String) Settlement terms URL advertised by the Host, or `null` if Settlement is not enabled.

<a id="nestedatt--forms"></a>
### Nested Schema for `forms`

Read-Only:

- `form` (String) Exact Takoform v1 Form HTTPS URL.
- `interfaces` (List of String) Sorted list of exact Interface URLs implemented by this Form.
- `private_inputs` (Boolean) Whether this Form accepts apply-time `privateInputs` on this Host.
- `update` (Boolean) Whether this Form supports in-place `PUT` updates on this Host.
