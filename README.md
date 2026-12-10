# terraform-provider-takoform (`takos-inc/takoform`)

Generic **Takoform v1** (`takoform.com/v1`) provider for OpenTofu and Terraform (Plugin Protocol v6).

- **Latest release:** `v1.0.1` ([Terraform Registry](https://registry.terraform.io/providers/takos-inc/takoform/latest) · [OpenTofu Registry](https://search.opentofu.org/provider/takos-inc/takoform/latest))
- **Form-agnostic:** Built on [`takos-inc/takoform-provider-sdk-go`](https://github.com/takos-inc/takoform-provider-sdk-go) (`v1.0.1`), ships zero hardcoded Form schemas, and works against any Takoform v1 Host and any exact Form URL.

## Ecosystem Packages

| Provider / Package | Purpose |
| --- | --- |
| **`takos-inc/takoform`** (this repo) | Generic provider: `takoform_resource` for any exact Form URL, plus read-only data sources (`takoform_host`, `takoform_offering`, `takoform_resource`). |
| **`takos-inc/edge`** | Typed provider for all 18 `edge.forms.takoform.com` `1.0.0` Edge Forms (`edge_*`). |
| **`takos-inc/takoform-provider-sdk-go`** | Shared Go SDK (`hostv1`, `tfprovider`, `testkit`) used by `takos-inc/takoform`, `takos-inc/edge`, and third-party providers. |

Takoform v1 Resource references are plain string UIDs and all SDK providers share `TAKOFORM_*` environment variables, so `takos-inc/takoform` works in one HCL graph alongside `takos-inc/edge`, third-party Takoform providers, Cloudflare, and AWS.

## Requirements

- **OpenTofu `>= 1.11.0`** or **Terraform `>= 1.11.0`** (required for Write-Only `private_inputs_wo`)
- **Go `1.25+`** (building from source)

## Surface

- **Resources (1)**
  - `takoform_resource` — manages any Takoform v1 Resource by exact Form URL with semantic `spec_json`, Settlement support, Write-Only `private_inputs_wo` + `private_inputs_wo_version`, and pure-UID `import`.
- **Data Sources (3)**
  - `takoform_host` — reads Host `/.well-known/takoform` discovery metadata and the supported Forms catalog.
  - `takoform_offering` — resolves active Settlement Offerings and tariff metadata for a Form URL.
  - `takoform_resource` — reads an existing Takoform v1 Resource by exact UID (`id`) or by `form` + `name`.

## Unified `TAKOFORM_*` Configuration

All SDK-based Takoform providers inherit the same environment variables, avoiding duplicated `provider` blocks when targeting one Host:

| Provider Attribute | Environment Variable | Description |
| --- | --- | --- |
| `endpoint` | `TAKOFORM_ENDPOINT` | Exact Takoform v1 Host origin (e.g. `https://api.takoserver.com`). Required via attribute or env var. |
| `host_api_root` | `TAKOFORM_HOST_API_ROOT` | Optional exact API base URL (no trailing slash), verified against discovery `baseUrl`. |
| `token` | `TAKOFORM_TOKEN` | Static Bearer token (`Sensitive`; mutually exclusive with `token_file`). |
| `token_file` | `TAKOFORM_TOKEN_FILE` | Path to a private `0600` regular file re-read on every authenticated request (POSIX only). |
| `settlement_allowance_id` | `TAKOFORM_ALLOWANCE_ID` | Default Settlement Allowance ID for metered/included Offerings (never sent for `free` Offerings). |
| `allow_insecure_loopback` | `TAKOFORM_ALLOW_INSECURE_LOOPBACK` | Opt-in plain `http://` for loopback endpoints only (`127.0.0.1`, `::1`, `localhost`). |

For multiple Takoform Hosts in one configuration, use standard provider `alias` blocks (see [`examples/multi-host/main.tf`](examples/multi-host/main.tf)).

## Quick Start & Multi-Provider Composition

```hcl
terraform {
  required_version = ">= 1.11.0"

  required_providers {
    takoform = {
      source  = "takos-inc/takoform"
      version = ">= 1.0.1, < 2.0"
    }
    edge = {
      source  = "takos-inc/edge"
      version = ">= 1.0.1, < 2.0"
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
