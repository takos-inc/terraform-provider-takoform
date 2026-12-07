# terraform-provider-takoform

Protocol-pure generic **Takoform v1** (`takoform.com/v1`) provider for OpenTofu and Terraform (Plugin Protocol v6).

Built on [`github.com/takos-inc/takoform-provider-sdk-go`](https://github.com/takos-inc/takoform-provider-sdk-go), `takos-inc/takoform` is intentionally Form-agnostic: it ships zero hardcoded Form schemas and works against **any** Takoform v1 Host and **any** exact Form URL.

## Role in the Takoform Ecosystem

| Provider / Package | Purpose |
| --- | --- |
| **`takos-inc/takoform`** (this repo) | Protocol-pure generic provider: `takoform_resource` for any exact Form URL, plus read-only data sources (`takoform_host`, `takoform_offering`, `takoform_resource`). |
| **`takos-inc/edge`** | Typed provider for the 18 `edge.forms.takoform.com` `1.0.0` Edge Forms (`edge_*`). |
| **`takos-inc/takoform-provider-sdk-go`** | Shared Go SDK (`hostv1`, `tfprovider`, `testkit`) powering `takos-inc/takoform`, `takos-inc/edge`, and third-party Form providers. |

Because Takoform v1 Resource references are plain string UIDs and all SDK-based providers share the same `TAKOFORM_*` environment variables, `takos-inc/takoform` composes cleanly in a single HCL graph alongside `takos-inc/edge`, third-party Takoform Form providers, Cloudflare, AWS, and any other Terraform/OpenTofu provider.

## Requirements

- **OpenTofu `>= 1.11.0`** or **Terraform `>= 1.11.0`** (required for Protocol v6 Write-Only `private_inputs_wo` support)
- **Go `1.25+`** (for building from source)

## Surface

- **Resources (1)**
  - `takoform_resource` — manages any Takoform v1 Resource by exact Form URL with semantic `spec_json`, Settlement support, Write-Only `private_inputs_wo` + `private_inputs_wo_version`, and pure-UID `import`.
- **Data Sources (3)**
  - `takoform_host` — reads Host `/.well-known/takoform` discovery metadata and the catalog of supported Forms.
  - `takoform_offering` — resolves active Settlement Offerings and tariff metadata for a Form URL.
  - `takoform_resource` — reads an existing Takoform v1 Resource by exact UID (`id`) or by `form` + `name`.

## Unified `TAKOFORM_*` Configuration

All SDK-based Takoform providers inherit the same environment variables, eliminating duplicate `provider` block configuration when targeting the same Host:

| Provider Attribute | Environment Variable | Description |
| --- | --- | --- |
| `endpoint` | `TAKOFORM_ENDPOINT` | Exact Takoform v1 Host origin (e.g. `https://api.takoserver.com`). Required via attribute or env var. |
| `host_api_root` | `TAKOFORM_HOST_API_ROOT` | Optional exact API base URL (no trailing slash), verified against discovery `baseUrl`. |
| `token` | `TAKOFORM_TOKEN` | Static Bearer token (`Sensitive`; mutually exclusive with `token_file`). |
| `token_file` | `TAKOFORM_TOKEN_FILE` | Path to a private `0600` regular file re-read on every authenticated request (POSIX only). |
| `settlement_allowance_id` | `TAKOFORM_ALLOWANCE_ID` | Default Settlement Allowance ID for paid (`metered` / `included`) Offerings; never sent for `free` Offerings. |
| `allow_insecure_loopback` | `TAKOFORM_ALLOW_INSECURE_LOOPBACK` | Opt-in plain `http://` for loopback endpoints only (`127.0.0.1`, `::1`, `localhost`). |

To target multiple Takoform Hosts in the same configuration, define standard provider `alias` blocks with per-Host `endpoint` and credentials (see [`examples/multi-host/main.tf`](examples/multi-host/main.tf)).

## Quick Start & Multi-Provider Composition

```hcl
terraform {
  required_version = ">= 1.11.0"

  required_providers {
    takoform = {
      source  = "takos-inc/takoform"
      version = "~> 1.0"
    }
    edge = {
      source  = "takos-inc/edge"
      version = "~> 1.0"
    }
    cloudflare = {
      source  = "cloudflare/cloudflare"
      version = "~> 5.0"
    }
  }
}

# Both providers inherit TAKOFORM_ENDPOINT, TAKOFORM_TOKEN, and TAKOFORM_ALLOWANCE_ID.
provider "takoform" {}
provider "edge" {}

data "takoform_host" "this" {}

data "takoform_offering" "db" {
  form = "https://vendor.example/forms/ManagedPostgres/1.0.0/"
}

resource "takoform_resource" "analytics_db" {
  form        = "https://vendor.example/forms/ManagedPostgres/1.0.0/"
  name        = "analytics-db"
  offering_id = data.takoform_offering.db.id

  spec_json = jsonencode({
    plan   = "small"
    region = "iad"
  })

  # Write-Only secrets: delivered on apply, never written to state, redacted from diagnostics.
  private_inputs_wo = {
    BOOTSTRAP_PASSWORD = var.db_bootstrap_password
  }
  private_inputs_wo_version = "1"
}

locals {
  db_output = jsondecode(takoform_resource.analytics_db.output_json)
}
```

## Write-Only `private_inputs_wo`

`takoform_resource` delivers apply-time `privateInputs` using OpenTofu/Terraform 1.11+ Write-Only attributes:

- `private_inputs_wo` (`map(string)`, `WriteOnly`, `Sensitive`) is read strictly from configuration during apply, **never persisted to `terraform.tfstate`**, and automatically replaced with `[REDACTED]` in any provider diagnostic or recorded error message.
- `private_inputs_wo_version` (`string`, 1..128 non-empty UTF-8 characters) is stored in state to trigger explicit rotations:
  - When the Form advertises `update = true`, changing `private_inputs_wo_version` rotates secrets **in place**.
  - When the Form advertises `update = false`, changing `private_inputs_wo_version` triggers **replacement** (pair with `lifecycle { create_before_destroy = true }` for zero-downtime rotation).
- Both attributes must be set together or omitted together. After `tofu import`, both remain `null` for zero drift.

## Pure-UID Import

Import any existing Takoform v1 Resource using its Host-issued Resource UID:

```bash
tofu import takoform_resource.analytics_db <resource-uid>
```

## Development & Testing

```bash
gofmt -l .
go vet ./...
go test -race -count=1 ./...
```

When `tofu` (OpenTofu 1.11+) is available in `PATH`, `go test -race -count=1 ./...` compiles the root provider binary and runs a full end-to-end suite covering multi-Host `alias` composition, all three data sources, Write-Only secret rotation (in-place and replace) with state-cleanliness verification, zero-drift planning, pure-UID import, and destroy.

## License

MIT — Copyright (c) 2026 Takos Inc.
