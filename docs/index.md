---
page_title: "takoform Provider"
subcategory: ""
description: |-
  Protocol-pure generic Takoform v1 (takoform.com/v1) provider for managing any exact Form URL and reading Host discovery, Settlement Offerings, and Resources.
---

# takoform Provider

The `takoform` provider (`takos-inc/takoform`, latest `v1.0.1` on
[Terraform Registry](https://registry.terraform.io/providers/takos-inc/takoform/latest)
and [OpenTofu Registry](https://search.opentofu.org/provider/takos-inc/takoform/latest))
is a generic **Takoform v1** (`takoform.com/v1`) provider for OpenTofu and Terraform (Plugin Protocol v6).

Use `takos-inc/takoform` to:

- Manage any Takoform v1 Resource by exact Form HTTPS URL via [`takoform_resource`](resources/resource.md), including third-party or custom Forms without a dedicated typed provider.
- Inspect Host capabilities and supported Forms via [`data.takoform_host`](data-sources/host.md).
- Query Settlement Offerings and tariff metadata via [`data.takoform_offering`](data-sources/offering.md).
- Read existing Takoform Resources by UID or by `form` + `name` via [`data.takoform_resource`](data-sources/resource.md).
- Compose with typed Takoform Form providers (such as `takos-inc/edge`) and non-Takoform providers (such as Cloudflare or AWS) in one HCL graph.

-> **OpenTofu / Terraform Version Requirement**: OpenTofu `>= 1.11.0` or Terraform `>= 1.11.0` is required for Write-Only `private_inputs_wo`.

## Example Usage

### Single Host via Unified `TAKOFORM_*` Environment Variables

All providers built on `takos-inc/takoform-provider-sdk-go` share `TAKOFORM_*` environment variables, so `provider "takoform" {}` and `provider "edge" {}` share one Host configuration:

```hcl
terraform {
  required_version = ">= 1.11.0"

  required_providers {
    takoform = {
      source  = "takos-inc/takoform"
      version = ">= 1.0.1, < 2.0"
    }
  }
}

# Reads TAKOFORM_ENDPOINT, TAKOFORM_TOKEN (or TAKOFORM_TOKEN_FILE), and TAKOFORM_ALLOWANCE_ID.
provider "takoform" {}

data "takoform_host" "this" {}
```

### Multi-Host Composition with Provider Aliases

```hcl
provider "takoform" {
  endpoint                = "https://primary.host.example"
  token                   = var.primary_token
  settlement_allowance_id = var.primary_allowance_id
}

provider "takoform" {
  alias    = "secondary"
  endpoint = "https://secondary.host.example"
  token    = var.secondary_token
}

data "takoform_host" "primary" {}

data "takoform_host" "secondary" {
  provider = takoform.secondary
}
```

## Schema

### Optional

- `allow_insecure_loopback` (Boolean) When `true`, allows plain `http://` only for explicit IPv4, IPv6, or `localhost` loopback endpoints (such as `http://127.0.0.1:8787`). Non-loopback endpoints always require HTTPS. May also be set via `TAKOFORM_ALLOW_INSECURE_LOOPBACK`.
- `endpoint` (String) Exact Takoform v1 Host origin (for example `https://host.example`) with no path, query, fragment, or userinfo. Required via this attribute or `TAKOFORM_ENDPOINT`.
- `host_api_root` (String) Optional exact Host API base URL without a trailing slash, sharing the same origin as `endpoint`. When set, it must match the Host discovery `baseUrl`. May also be set via `TAKOFORM_HOST_API_ROOT`.
- `settlement_allowance_id` (String) Optional default Settlement Allowance ID used for paid (`metered` or `included`) Offerings when a resource omits `allowance_id`. Never injected for `free` Offerings. May also be set via `TAKOFORM_ALLOWANCE_ID`.
- `token` (String, Sensitive) Static Bearer token for authenticating with the Host. May also be set via `TAKOFORM_TOKEN`; mutually exclusive with `token_file` and `TAKOFORM_TOKEN_FILE`.
- `token_file` (String) Path to a private `0600` regular file containing a Bearer token, re-read on every authenticated Host request (POSIX only). May also be set via `TAKOFORM_TOKEN_FILE`; mutually exclusive with `token` and `TAKOFORM_TOKEN`.
