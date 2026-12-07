// Package provider wires the protocol-pure generic Takoform v1 (takoform.com/v1)
// Terraform and OpenTofu provider on top of github.com/takos-inc/takoform-provider-sdk-go.
package provider

import (
	"net/http"

	tfpluginprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/takos-inc/takoform-provider-sdk-go/tfprovider"
)

// TypeName is the Terraform/OpenTofu provider type prefix for takos-inc/takoform.
const TypeName = "takoform"

const (
	providerDescription = "Protocol-pure generic Takoform v1 (takoform.com/v1) provider for managing any exact Form URL and reading Host discovery, Settlement Offerings, and existing Resources."

	providerMarkdownDescription = "Protocol-pure generic **Takoform v1** (`takoform.com/v1`) provider.\n\n" +
		"Manages any Takoform v1 Resource by exact Form URL via `takoform_resource` and provides read-only data sources (`takoform_host`, `takoform_offering`, and `takoform_resource`) for Host discovery, Settlement Offerings, and Resource inspection.\n\n" +
		"Designed to compose cleanly alongside typed Form providers (such as `takos-inc/edge`) and third-party Terraform/OpenTofu providers via unified `TAKOFORM_*` environment variables and pure string Resource UIDs."
)

func providerSpec(version string) tfprovider.ProviderSpec {
	return tfprovider.ProviderSpec{
		TypeName:               TypeName,
		Version:                version,
		Description:            providerDescription,
		MarkdownDescription:    providerMarkdownDescription,
		IncludeGenericResource: true,
		IncludeDataSources:     true,
	}
}

// New returns a Terraform/OpenTofu Plugin Framework provider factory using the
// SDK's hardened default HTTP client.
func New(version string) func() tfpluginprovider.Provider {
	return tfprovider.New(providerSpec(version))
}

// NewWithHTTPClient returns a provider factory using the supplied HTTP client.
// Intended primarily for unit and protocol integration tests.
func NewWithHTTPClient(version string, httpClient *http.Client) func() tfpluginprovider.Provider {
	return tfprovider.NewWithHTTPClient(providerSpec(version), httpClient)
}
