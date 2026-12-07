package provider_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	tfpluginprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/takos-inc/takoform-provider-sdk-go/hostv1"
	"github.com/takos-inc/takoform-provider-sdk-go/testkit"
	"github.com/takos-inc/takoform-provider-sdk-go/tfprovider"

	"github.com/takos-inc/terraform-provider-takoform/internal/provider"
)

func TestProviderSurfaceAndMetadata(t *testing.T) {
	p := provider.New("1.0.0-test")()

	var meta tfpluginprovider.MetadataResponse
	p.Metadata(t.Context(), tfpluginprovider.MetadataRequest{}, &meta)
	if meta.TypeName != "takoform" {
		t.Fatalf("TypeName = %q, want %q", meta.TypeName, "takoform")
	}
	if meta.Version != "1.0.0-test" {
		t.Fatalf("Version = %q, want %q", meta.Version, "1.0.0-test")
	}

	var pSchema tfpluginprovider.SchemaResponse
	p.Schema(t.Context(), tfpluginprovider.SchemaRequest{}, &pSchema)
	if pSchema.Diagnostics.HasError() {
		t.Fatalf("provider schema diagnostics: %v", pSchema.Diagnostics)
	}
	wantProviderAttrs := []string{
		"allow_insecure_loopback",
		"endpoint",
		"host_api_root",
		"settlement_allowance_id",
		"token",
		"token_file",
	}
	var gotProviderAttrs []string
	for k := range pSchema.Schema.Attributes {
		gotProviderAttrs = append(gotProviderAttrs, k)
	}
	slices.Sort(gotProviderAttrs)
	if !slices.Equal(gotProviderAttrs, wantProviderAttrs) {
		t.Fatalf("provider attributes = %v, want %v", gotProviderAttrs, wantProviderAttrs)
	}
	for _, legacy := range []string{"runtime_inputs", "runtime_input_nonce", "space"} {
		if _, exists := pSchema.Schema.Attributes[legacy]; exists {
			t.Fatalf("legacy provider attribute %q must not exist", legacy)
		}
	}

	var resourceNames []string
	for _, factory := range p.Resources(t.Context()) {
		r := factory()
		var rm resource.MetadataResponse
		r.Metadata(t.Context(), resource.MetadataRequest{}, &rm)
		resourceNames = append(resourceNames, rm.TypeName)
	}
	slices.Sort(resourceNames)
	wantResources := []string{"takoform_resource"}
	if !slices.Equal(resourceNames, wantResources) {
		t.Fatalf("resources = %v, want %v", resourceNames, wantResources)
	}

	var dataSourceNames []string
	for _, factory := range p.DataSources(t.Context()) {
		d := factory()
		var dm datasource.MetadataResponse
		d.Metadata(t.Context(), datasource.MetadataRequest{}, &dm)
		dataSourceNames = append(dataSourceNames, dm.TypeName)
	}
	slices.Sort(dataSourceNames)
	wantDataSources := []string{"takoform_host", "takoform_offering", "takoform_resource"}
	if !slices.Equal(dataSourceNames, wantDataSources) {
		t.Fatalf("data sources = %v, want %v", dataSourceNames, wantDataSources)
	}
}

func TestProviderProtocolV6Integration(t *testing.T) {
	const (
		formURL     = "https://vendor.example/forms/ManagedWidget/1.0.0/"
		bearerToken = "proto6-test-token"
		secretVal   = "PROTO6_SUPER_SECRET_VALUE_42"
	)

	host := testkit.NewFakeHost(t,
		testkit.WithToken(bearerToken),
		testkit.WithName("Protocol6 Fake Host"),
		testkit.WithDocumentation("https://docs.example/proto6"),
		testkit.WithSettlement(&hostv1.SettlementDiscovery{
			PublicOfferings:        true,
			TaxMode:                "exclusive",
			TermsURL:               "https://host.example/terms",
			ReconcileLimitSeconds:  60,
			UsageDelayLimitSeconds: 60,
			PaymentMethods:         []hostv1.PaymentMethodSupport{},
		}),
		testkit.WithOutputGenerator(func(_, name, uid string, _ map[string]any, _ map[string]string) (map[string]any, map[string]any, *hostv1.OperationError) {
			return map[string]any{"ready": true}, map[string]any{"url": "https://" + name + ".widget.example", "uid": uid}, nil
		}),
	)
	host.RegisterForm(hostv1.FormSupport{
		Form:          formURL,
		Update:        true,
		PrivateInputs: true,
		Interfaces:    []string{"https://interfaces.example/Widget/1.0.0/"},
	})
	host.RegisterOffering(hostv1.Offering{
		ID:               "widget-free",
		Revision:         "rev-1",
		Form:             formURL,
		Pricing:          "free",
		Asset:            "USD",
		TaxMode:          "exclusive",
		BillingPrecision: 2,
		ExitGraceSeconds: 3600,
		TermsURL:         "https://host.example/terms",
	})

	seedRef := "seed-proto6"
	host.PutResource(hostv1.Resource{
		UID:             "res-seeded-1",
		Form:            formURL,
		Name:            "existing-widget",
		ClientReference: &seedRef,
		Generation:      1,
		Confirmed:       &hostv1.ConfirmedState{Generation: 1, Spec: map[string]any{"tier": "starter"}},
		Phase:           "idle",
		Spec:            map[string]any{"tier": "starter"},
		Observed:        map[string]any{"ready": true},
		Output:          map[string]any{"url": "https://existing.widget.example"},
		LastOperation:   "op-seed-1",
		Billing: &hostv1.ResourceBilling{
			Offering:         hostv1.OfferingRef{ID: "widget-free", Revision: "rev-1"},
			ExitGraceSeconds: 3600,
		},
	})

	// Configure via unified TAKOFORM_* environment variables.
	t.Setenv(tfprovider.EnvEndpoint, host.URL())
	t.Setenv(tfprovider.EnvToken, bearerToken)
	t.Setenv(tfprovider.EnvAllowInsecureLoopback, "true")

	p := provider.NewWithHTTPClient("1.0.0-test", host.HTTPClient())()
	srv := providerserver.NewProtocol6(p)()
	if _, err := srv.GetProviderSchema(t.Context(), &tfprotov6.GetProviderSchemaRequest{}); err != nil {
		t.Fatalf("GetProviderSchema: %v", err)
	}

	var ps tfpluginprovider.SchemaResponse
	p.Schema(t.Context(), tfpluginprovider.SchemaRequest{}, &ps)
	providerObjType := ps.Schema.Type().TerraformType(t.Context()).(tftypes.Object)
	cfgResp, err := srv.ConfigureProvider(t.Context(), &tfprotov6.ConfigureProviderRequest{
		Config: mustDynamic(t, objectFromValues(t, providerObjType, nil)),
	})
	if err != nil {
		t.Fatalf("ConfigureProvider RPC: %v", err)
	}
	if hasErrorDiag(cfgResp.Diagnostics) {
		t.Fatalf("ConfigureProvider diagnostics: %s", formatDiags(cfgResp.Diagnostics))
	}

	dsType := func(name string) tftypes.Object {
		t.Helper()
		for _, factory := range p.DataSources(t.Context()) {
			d := factory()
			var m datasource.MetadataResponse
			d.Metadata(t.Context(), datasource.MetadataRequest{}, &m)
			if m.TypeName == name {
				var s datasource.SchemaResponse
				d.Schema(t.Context(), datasource.SchemaRequest{}, &s)
				return s.Schema.Type().TerraformType(t.Context()).(tftypes.Object)
			}
		}
		t.Fatalf("data source %q not found", name)
		return tftypes.Object{}
	}

	resType := func(name string) tftypes.Object {
		t.Helper()
		for _, factory := range p.Resources(t.Context()) {
			r := factory()
			var m resource.MetadataResponse
			r.Metadata(t.Context(), resource.MetadataRequest{}, &m)
			if m.TypeName == name {
				var s resource.SchemaResponse
				r.Schema(t.Context(), resource.SchemaRequest{}, &s)
				return s.Schema.Type().TerraformType(t.Context()).(tftypes.Object)
			}
		}
		t.Fatalf("resource %q not found", name)
		return tftypes.Object{}
	}

	// 1. Data source: takoform_host
	hostObjType := dsType("takoform_host")
	hostResp, err := srv.ReadDataSource(t.Context(), &tfprotov6.ReadDataSourceRequest{
		TypeName: "takoform_host",
		Config:   mustDynamic(t, objectFromValues(t, hostObjType, nil)),
	})
	if err != nil || hasErrorDiag(hostResp.Diagnostics) {
		t.Fatalf("ReadDataSource(takoform_host): err=%v diags=%s", err, formatDiags(hostResp.Diagnostics))
	}
	hostState := mustUnmarshal(t, hostResp.State, hostObjType)
	if got := attrString(t, hostState, "api"); got != hostv1.APIVersion {
		t.Fatalf("takoform_host.api = %q, want %q", got, hostv1.APIVersion)
	}
	if got := attrString(t, hostState, "name"); got != "Protocol6 Fake Host" {
		t.Fatalf("takoform_host.name = %q", got)
	}

	// 2. Data source: takoform_offering
	offObjType := dsType("takoform_offering")
	offResp, err := srv.ReadDataSource(t.Context(), &tfprotov6.ReadDataSourceRequest{
		TypeName: "takoform_offering",
		Config: mustDynamic(t, objectFromValues(t, offObjType, map[string]tftypes.Value{
			"form": tftypes.NewValue(tftypes.String, formURL),
		})),
	})
	if err != nil || hasErrorDiag(offResp.Diagnostics) {
		t.Fatalf("ReadDataSource(takoform_offering): err=%v diags=%s", err, formatDiags(offResp.Diagnostics))
	}
	offState := mustUnmarshal(t, offResp.State, offObjType)
	if got := attrString(t, offState, "id"); got != "widget-free" {
		t.Fatalf("takoform_offering.id = %q, want widget-free", got)
	}
	if got := attrString(t, offState, "pricing_model"); got != "free" {
		t.Fatalf("takoform_offering.pricing_model = %q, want free", got)
	}

	// 3. Data source: takoform_resource (by id, by form+name, and invalid combination)
	resDSObjType := dsType("takoform_resource")
	byIDResp, err := srv.ReadDataSource(t.Context(), &tfprotov6.ReadDataSourceRequest{
		TypeName: "takoform_resource",
		Config: mustDynamic(t, objectFromValues(t, resDSObjType, map[string]tftypes.Value{
			"id": tftypes.NewValue(tftypes.String, "res-seeded-1"),
		})),
	})
	if err != nil || hasErrorDiag(byIDResp.Diagnostics) {
		t.Fatalf("ReadDataSource(takoform_resource by id): err=%v diags=%s", err, formatDiags(byIDResp.Diagnostics))
	}
	byIDState := mustUnmarshal(t, byIDResp.State, resDSObjType)
	if got := attrString(t, byIDState, "name"); got != "existing-widget" {
		t.Fatalf("takoform_resource(by_id).name = %q", got)
	}

	byNameResp, err := srv.ReadDataSource(t.Context(), &tfprotov6.ReadDataSourceRequest{
		TypeName: "takoform_resource",
		Config: mustDynamic(t, objectFromValues(t, resDSObjType, map[string]tftypes.Value{
			"form": tftypes.NewValue(tftypes.String, formURL),
			"name": tftypes.NewValue(tftypes.String, "existing-widget"),
		})),
	})
	if err != nil || hasErrorDiag(byNameResp.Diagnostics) {
		t.Fatalf("ReadDataSource(takoform_resource by form+name): err=%v diags=%s", err, formatDiags(byNameResp.Diagnostics))
	}
	byNameState := mustUnmarshal(t, byNameResp.State, resDSObjType)
	if got := attrString(t, byNameState, "id"); got != "res-seeded-1" {
		t.Fatalf("takoform_resource(by_name).id = %q", got)
	}

	badLookupResp, err := srv.ValidateDataResourceConfig(t.Context(), &tfprotov6.ValidateDataResourceConfigRequest{
		TypeName: "takoform_resource",
		Config: mustDynamic(t, objectFromValues(t, resDSObjType, map[string]tftypes.Value{
			"id":   tftypes.NewValue(tftypes.String, "res-seeded-1"),
			"form": tftypes.NewValue(tftypes.String, formURL),
			"name": tftypes.NewValue(tftypes.String, "existing-widget"),
		})),
	})
	if err != nil || !hasErrorDiag(badLookupResp.Diagnostics) {
		t.Fatalf("expected conflict diagnostic when both id and form+name are set, err=%v diags=%s", err, formatDiags(badLookupResp.Diagnostics))
	}

	// 4. Resource: takoform_resource ValidateConfig rejects private_inputs_wo without version.
	resObjType := resType("takoform_resource")
	badWOResp, err := srv.ValidateResourceConfig(t.Context(), &tfprotov6.ValidateResourceConfigRequest{
		TypeName: "takoform_resource",
		Config: mustDynamic(t, objectFromValues(t, resObjType, map[string]tftypes.Value{
			"form": tftypes.NewValue(tftypes.String, formURL),
			"name": tftypes.NewValue(tftypes.String, "bad-wo"),
			"private_inputs_wo": tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, map[string]tftypes.Value{
				"TOKEN": tftypes.NewValue(tftypes.String, secretVal),
			}),
		})),
	})
	if err != nil || !hasErrorDiag(badWOResp.Diagnostics) {
		t.Fatalf("expected error when private_inputs_wo is set without private_inputs_wo_version, err=%v", err)
	}

	// 5. Resource: takoform_resource pure-UID ImportState + Read + secret redaction on error.
	impResp, err := srv.ImportResourceState(t.Context(), &tfprotov6.ImportResourceStateRequest{
		TypeName: "takoform_resource",
		ID:       "res-seeded-1",
	})
	if err != nil || hasErrorDiag(impResp.Diagnostics) || len(impResp.ImportedResources) != 1 {
		t.Fatalf("ImportResourceState: err=%v diags=%s count=%d", err, formatDiags(impResp.Diagnostics), len(impResp.ImportedResources))
	}
	impState := mustUnmarshal(t, impResp.ImportedResources[0].State, resObjType)
	readResp, err := srv.ReadResource(t.Context(), &tfprotov6.ReadResourceRequest{
		TypeName:     "takoform_resource",
		CurrentState: mustDynamic(t, impState),
	})
	if err != nil || hasErrorDiag(readResp.Diagnostics) {
		t.Fatalf("ReadResource after import: err=%v diags=%s", err, formatDiags(readResp.Diagnostics))
	}
	readState := mustUnmarshal(t, readResp.NewState, resObjType)
	if got := attrString(t, readState, "form"); got != formURL {
		t.Fatalf("imported resource form = %q, want %q", got, formURL)
	}
	if got := attrInt64(t, readState, "generation"); got != 1 {
		t.Fatalf("imported resource generation = %d, want 1", got)
	}

	// Inject an operation error that echoes the secret back, and verify redaction.
	host.SetNextOperationFailure("upstream_rejected", "upstream rejected value "+secretVal)
	createCfg := objectFromValues(t, resObjType, map[string]tftypes.Value{
		"form":                      tftypes.NewValue(tftypes.String, formURL),
		"name":                      tftypes.NewValue(tftypes.String, "redaction-check"),
		"spec_json":                 tftypes.NewValue(tftypes.String, `{"tier":"pro"}`),
		"private_inputs_wo_version": tftypes.NewValue(tftypes.String, "1"),
		"private_inputs_wo": tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, map[string]tftypes.Value{
			"TOKEN": tftypes.NewValue(tftypes.String, secretVal),
		}),
	})
	planResp, err := srv.PlanResourceChange(t.Context(), &tfprotov6.PlanResourceChangeRequest{
		TypeName:         "takoform_resource",
		PriorState:       mustDynamic(t, tftypes.NewValue(resObjType, nil)),
		ProposedNewState: mustDynamic(t, createCfg),
		Config:           mustDynamic(t, createCfg),
	})
	if err != nil || hasErrorDiag(planResp.Diagnostics) {
		t.Fatalf("PlanResourceChange: err=%v diags=%s", err, formatDiags(planResp.Diagnostics))
	}
	applyResp, err := srv.ApplyResourceChange(t.Context(), &tfprotov6.ApplyResourceChangeRequest{
		TypeName:     "takoform_resource",
		PriorState:   mustDynamic(t, tftypes.NewValue(resObjType, nil)),
		PlannedState: planResp.PlannedState,
		Config:       mustDynamic(t, createCfg),
	})
	if err != nil {
		t.Fatalf("ApplyResourceChange RPC: %v", err)
	}
	if !hasErrorDiag(applyResp.Diagnostics) {
		t.Fatal("expected error diagnostic from injected operation failure")
	}
	diagText := formatDiags(applyResp.Diagnostics)
	if strings.Contains(diagText, secretVal) {
		t.Fatalf("SECURITY VIOLATION: secret leaked in diagnostics: %s", diagText)
	}
	if !strings.Contains(diagText, "[REDACTED]") {
		t.Fatalf("expected [REDACTED] placeholder in diagnostics, got: %s", diagText)
	}
}

func TestMainBinaryVersionFlag(t *testing.T) {
	binPath := filepath.Join(t.TempDir(), "terraform-provider-takoform")
	build := exec.Command("go", "build", "-ldflags", "-X main.version=1.2.3-test", "-o", binPath, "../..")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build root main.go failed: %v\n%s", err, out)
	}
	out, err := exec.Command(binPath, "-version").CombinedOutput()
	if err != nil {
		t.Fatalf("-version failed: %v\n%s", err, out)
	}
	if got := strings.TrimSpace(string(out)); got != "terraform-provider-takoform 1.2.3-test" {
		t.Fatalf("-version output = %q, want %q", got, "terraform-provider-takoform 1.2.3-test")
	}
}

func TestOpenTofuEndToEndMultiHostWriteOnlyImportAndDestroy(t *testing.T) {
	tofuBin, err := exec.LookPath("tofu")
	if err != nil {
		t.Skip("tofu binary not found in PATH; skipping real OpenTofu E2E test")
	}

	const (
		primaryFormURL   = "https://vendor-a.example/forms/ManagedService/1.0.0/"
		secondaryFormURL = "https://vendor-b.example/forms/FrozenReplica/1.0.0/"

		primaryToken   = "host-a-bearer-token"
		secondaryToken = "host-b-bearer-token"
		allowanceID    = "allow-host-a-1"

		primarySecretV1   = "PRIMARY_SECRET_V1_NEVER_IN_STATE"
		primarySecretV2   = "PRIMARY_SECRET_V2_NEVER_IN_STATE"
		secondarySecretV1 = "SECONDARY_SECRET_V1_NEVER_IN_STATE"
		secondarySecretV2 = "SECONDARY_SECRET_V2_NEVER_IN_STATE"
	)

	// 1. Build the real root provider binary from main.go.
	binDir := t.TempDir()
	providerBin := filepath.Join(binDir, "terraform-provider-takoform")
	buildCmd := exec.Command("go", "build", "-o", providerBin, "../..")
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("go build main.go failed: %v\n%s", err, out)
	}

	// 2. Start TWO independent FakeHost instances for multi-Host alias composition.
	hostA := testkit.NewFakeHost(t,
		testkit.WithToken(primaryToken),
		testkit.WithName("Primary Takoform Host"),
		testkit.WithDocumentation("https://docs.vendor-a.example"),
		testkit.WithSettlement(&hostv1.SettlementDiscovery{
			PublicOfferings:        true,
			TaxMode:                "exclusive",
			TermsURL:               "https://vendor-a.example/terms",
			ReconcileLimitSeconds:  60,
			UsageDelayLimitSeconds: 60,
			PaymentMethods:         []hostv1.PaymentMethodSupport{},
		}),
		testkit.WithOutputGenerator(func(_, name, uid string, _ map[string]any, _ map[string]string) (map[string]any, map[string]any, *hostv1.OperationError) {
			return map[string]any{"healthy": true},
				map[string]any{"endpoint": "https://" + name + ".vendor-a.example", "uid": uid},
				nil
		}),
	)
	hostA.RegisterForm(hostv1.FormSupport{
		Form:          primaryFormURL,
		Update:        true,
		PrivateInputs: true,
		Interfaces:    []string{"https://interfaces.example/Service/1.0.0/"},
	})
	hostA.RegisterOffering(hostv1.Offering{
		ID:               "svc-paid",
		Revision:         "rev-1",
		Form:             primaryFormURL,
		Pricing:          "metered",
		Asset:            "USD",
		TaxMode:          "exclusive",
		BillingPrecision: 4,
		Components: []hostv1.TariffComponent{
			{ID: "requests", Kind: "metered", Meter: "https://meters.example/req/1.0.0", UnitQuantity: "1000", UnitPrice: "0.01"},
		},
		ExitGraceSeconds: 3600,
		TermsURL:         "https://vendor-a.example/terms",
	})

	// Seed a read-only resource on Host A for data.takoform_resource lookups (by id and by form+name).
	seedRORef := "seed-ro-ref"
	allowCopy := allowanceID
	hostA.PutResource(hostv1.Resource{
		UID:             "res-seeded-ro",
		Form:            primaryFormURL,
		Name:            "shared-catalog",
		ClientReference: &seedRORef,
		Generation:      1,
		Confirmed:       &hostv1.ConfirmedState{Generation: 1, Spec: map[string]any{"tier": "shared"}},
		Phase:           "idle",
		Spec:            map[string]any{"tier": "shared"},
		Observed:        map[string]any{"healthy": true},
		Output:          map[string]any{"endpoint": "https://shared-catalog.vendor-a.example"},
		LastOperation:   "op-seed-ro",
		Billing: &hostv1.ResourceBilling{
			Offering:         hostv1.OfferingRef{ID: "svc-paid", Revision: "rev-1"},
			AllowanceID:      &allowCopy,
			ExitGraceSeconds: 3600,
		},
	})

	// Seed an existing resource on Host A to exercise pure-UID `tofu import` later.
	importRef := "seed-import-ref"
	allowCopy2 := allowanceID
	hostA.PutResource(hostv1.Resource{
		UID:             "res-import-target",
		Form:            primaryFormURL,
		Name:            "imported-service",
		ClientReference: &importRef,
		Generation:      2,
		Confirmed:       &hostv1.ConfirmedState{Generation: 2, Spec: map[string]any{"tier": "pro", "replicas": 3}},
		Phase:           "idle",
		Spec:            map[string]any{"tier": "pro", "replicas": 3},
		Observed:        map[string]any{"healthy": true},
		Output:          map[string]any{"endpoint": "https://imported-service.vendor-a.example"},
		LastOperation:   "op-seed-import",
		Billing: &hostv1.ResourceBilling{
			Offering:         hostv1.OfferingRef{ID: "svc-paid", Revision: "rev-1"},
			AllowanceID:      &allowCopy2,
			ExitGraceSeconds: 3600,
		},
	})

	// Host B: independent origin, independent token, immutable Form (update = false), free Offering.
	hostB := testkit.NewFakeHost(t,
		testkit.WithToken(secondaryToken),
		testkit.WithName("Secondary Takoform Host"),
		testkit.WithDocumentation("https://docs.vendor-b.example"),
		testkit.WithSettlement(&hostv1.SettlementDiscovery{
			PublicOfferings:        true,
			TaxMode:                "inclusive",
			TermsURL:               "https://vendor-b.example/terms",
			ReconcileLimitSeconds:  60,
			UsageDelayLimitSeconds: 60,
			PaymentMethods:         []hostv1.PaymentMethodSupport{},
		}),
		testkit.WithOutputGenerator(func(_, name, uid string, spec map[string]any, _ map[string]string) (map[string]any, map[string]any, *hostv1.OperationError) {
			return map[string]any{"synced": true},
				map[string]any{"replica_uid": uid, "replica_name": name, "linked_upstream": spec["upstream_uid"]},
				nil
		}),
	)
	hostB.RegisterForm(hostv1.FormSupport{
		Form:          secondaryFormURL,
		Update:        false, // Immutable Form: secret rotation MUST force replace!
		PrivateInputs: true,
	})
	hostB.RegisterOffering(hostv1.Offering{
		ID:               "replica-free",
		Revision:         "rev-1",
		Form:             secondaryFormURL,
		Pricing:          "free",
		Asset:            "USD",
		TaxMode:          "inclusive",
		BillingPrecision: 2,
		ExitGraceSeconds: 1800,
		TermsURL:         "https://vendor-b.example/terms",
	})

	// 3. Configure OpenTofu dev_overrides for registry.terraform.io/takos-inc/takoform.
	workDir := t.TempDir()
	cliCfgPath := filepath.Join(workDir, "dev.tfrc")
	cliCfg := fmt.Sprintf(`provider_installation {
  dev_overrides {
    "registry.terraform.io/takos-inc/takoform" = %q
  }
  direct {}
}
`, binDir)
	if err := os.WriteFile(cliCfgPath, []byte(cliCfg), 0o600); err != nil {
		t.Fatal(err)
	}

	env := append(os.Environ(),
		"TF_CLI_CONFIG_FILE="+cliCfgPath,
		// Default provider "takoform" {} inherits Host A settings via TAKOFORM_* env vars.
		tfprovider.EnvEndpoint+"="+hostA.URL(),
		tfprovider.EnvToken+"="+primaryToken,
		tfprovider.EnvAllowInsecureLoopback+"=true",
		tfprovider.EnvSettlementAllowanceID+"="+allowanceID,
	)

	runTofu := func(args ...string) (string, int) {
		t.Helper()
		cmd := exec.Command(tofuBin, args...)
		cmd.Dir = workDir
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		if err == nil {
			return string(out), 0
		}
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return string(out), exitErr.ExitCode()
		}
		t.Fatalf("tofu %v exec error: %v\n%s", args, err, out)
		return "", -1
	}

	renderHCL := func(primaryVer, primarySecret, secondaryVer, secondarySecret string, includeImported bool) string {
		importedBlock := ""
		if includeImported {
			// Deliberately different JSON key order/whitespace to prove semantic JSON comparison!
			importedBlock = fmt.Sprintf(`
resource "takoform_resource" "imported" {
  form      = %q
  name      = "imported-service"
  spec_json = jsonencode({ replicas = 3, tier = "pro" })
}
`, primaryFormURL)
		}

		return fmt.Sprintf(`terraform {
  required_version = ">= 1.11.0"

  required_providers {
    takoform = {
      source = "registry.terraform.io/takos-inc/takoform"
    }
  }
}

# Host A via unified TAKOFORM_* env vars
provider "takoform" {}

# Host B via explicit alias configuration
provider "takoform" {
  alias                   = "secondary"
  endpoint                = %q
  token                   = %q
  allow_insecure_loopback = true
}

data "takoform_host" "primary" {}

data "takoform_host" "secondary" {
  provider = takoform.secondary
}

data "takoform_offering" "primary" {
  form = %q
}

data "takoform_offering" "secondary" {
  provider = takoform.secondary
  form     = %q
}

data "takoform_resource" "by_id" {
  id = "res-seeded-ro"
}

data "takoform_resource" "by_form_name" {
  form = %q
  name = "shared-catalog"
}

resource "takoform_resource" "primary_app" {
  form      = %q
  name      = "primary-app"
  spec_json = jsonencode({ tier = "gold", replicas = 2 })

  private_inputs_wo = {
    API_KEY = %q
  }
  private_inputs_wo_version = %q
}

resource "takoform_resource" "secondary_replica" {
  provider = takoform.secondary
  form     = %q
  name     = "secondary-replica"

  spec_json = jsonencode({
    upstream_uid      = takoform_resource.primary_app.id
    upstream_endpoint = jsondecode(takoform_resource.primary_app.output_json).endpoint
  })

  private_inputs_wo = {
    REPLICA_SECRET = %q
  }
  private_inputs_wo_version = %q
}
%s
output "primary_host_name"      { value = data.takoform_host.primary.name }
output "secondary_host_name"    { value = data.takoform_host.secondary.name }
output "primary_offering_id"    { value = data.takoform_offering.primary.id }
output "primary_offering_model" { value = data.takoform_offering.primary.pricing_model }
output "secondary_offering_id"  { value = data.takoform_offering.secondary.id }
output "res_by_id_name"         { value = data.takoform_resource.by_id.name }
output "res_by_form_name_id"    { value = data.takoform_resource.by_form_name.id }
output "primary_app_id"         { value = takoform_resource.primary_app.id }
output "primary_app_gen"        { value = takoform_resource.primary_app.generation }
output "secondary_replica_id"   { value = takoform_resource.secondary_replica.id }
output "secondary_linked_uid"   { value = jsondecode(takoform_resource.secondary_replica.output_json).linked_upstream }
`,
			hostB.URL(), secondaryToken,
			primaryFormURL, secondaryFormURL,
			primaryFormURL,
			primaryFormURL, primarySecret, primaryVer,
			secondaryFormURL, secondarySecret, secondaryVer,
			importedBlock,
		)
	}

	mainTF := filepath.Join(workDir, "main.tf")
	if err := os.WriteFile(mainTF, []byte(renderHCL("1", primarySecretV1, "1", secondarySecretV1, false)), 0o600); err != nil {
		t.Fatal(err)
	}

	readOutputs := func() map[string]any {
		t.Helper()
		outJSON, code := runTofu("output", "-json")
		if code != 0 {
			t.Fatalf("tofu output -json failed (exit %d):\n%s", code, outJSON)
		}
		var raw map[string]struct {
			Value any `json:"value"`
		}
		if err := json.Unmarshal([]byte(outJSON), &raw); err != nil {
			t.Fatalf("parse tofu output: %v\n%s", err, outJSON)
		}
		res := make(map[string]any, len(raw))
		for k, v := range raw {
			res[k] = v.Value
		}
		return res
	}

	assertCleanState := func(label string, secrets ...string) {
		t.Helper()
		stateBytes, err := os.ReadFile(filepath.Join(workDir, "terraform.tfstate"))
		if err != nil {
			t.Fatalf("%s: read terraform.tfstate: %v", label, err)
		}
		stateStr := string(stateBytes)
		for _, secret := range secrets {
			if strings.Contains(stateStr, secret) {
				t.Fatalf("%s: SECURITY VIOLATION: secret %q found in terraform.tfstate!", label, secret)
			}
		}
		var doc struct {
			Resources []struct {
				Mode      string `json:"mode"`
				Type      string `json:"type"`
				Name      string `json:"name"`
				Instances []struct {
					Attributes map[string]any `json:"attributes"`
				} `json:"instances"`
			} `json:"resources"`
		}
		if err := json.Unmarshal(stateBytes, &doc); err != nil {
			t.Fatalf("%s: parse terraform.tfstate: %v", label, err)
		}
		for _, res := range doc.Resources {
			if res.Mode != "managed" {
				continue
			}
			for _, inst := range res.Instances {
				if val, exists := inst.Attributes["private_inputs_wo"]; exists && val != nil {
					t.Fatalf("%s: %s.%s has non-null private_inputs_wo in state: %#v", label, res.Type, res.Name, val)
				}
			}
		}
	}

	// 4. Initial apply across both Hosts.
	if out, code := runTofu("apply", "-auto-approve", "-no-color"); code != 0 {
		t.Fatalf("initial tofu apply failed (exit %d):\n%s", code, out)
	}

	outputs := readOutputs()
	if outputs["primary_host_name"] != "Primary Takoform Host" ||
		outputs["secondary_host_name"] != "Secondary Takoform Host" ||
		outputs["primary_offering_id"] != "svc-paid" ||
		outputs["primary_offering_model"] != "metered" ||
		outputs["secondary_offering_id"] != "replica-free" ||
		outputs["res_by_id_name"] != "shared-catalog" ||
		outputs["res_by_form_name_id"] != "res-seeded-ro" {
		t.Fatalf("unexpected data source outputs: %+v", outputs)
	}

	primaryIDv1 := outputs["primary_app_id"].(string)
	secondaryIDv1 := outputs["secondary_replica_id"].(string)
	if outputs["secondary_linked_uid"] != primaryIDv1 {
		t.Fatalf("cross-host dependency mismatch: secondary_linked_uid=%v, want %q", outputs["secondary_linked_uid"], primaryIDv1)
	}

	// Verify both Hosts received their respective v1 secrets.
	if got, ok := hostA.LastPrivateInputs(primaryIDv1); !ok || got["API_KEY"] != primarySecretV1 {
		t.Fatalf("hostA v1 privateInputs = %+v (ok=%v)", got, ok)
	}
	if got, ok := hostB.LastPrivateInputs(secondaryIDv1); !ok || got["REPLICA_SECRET"] != secondarySecretV1 {
		t.Fatalf("hostB v1 privateInputs = %+v (ok=%v)", got, ok)
	}

	// Verify free offering on Host B never received an allowanceId.
	if recB, ok := hostB.Resource(secondaryIDv1); !ok || recB.Billing == nil || recB.Billing.AllowanceID != nil {
		t.Fatalf("hostB free offering should have nil allowanceId, got %+v", recB.Billing)
	}

	assertCleanState("after initial apply", primarySecretV1, secondarySecretV1)

	// 5. Verify zero drift immediately after apply.
	if out, code := runTofu("plan", "-detailed-exitcode", "-no-color"); code != 0 {
		t.Fatalf("expected zero drift (exit 0), got exit %d:\n%s", code, out)
	}

	// 6. Rotate private_inputs_wo_version ("1" -> "2") on BOTH Hosts!
	//    Host A Form has update=true  -> in-place update
	//    Host B Form has update=false -> replace
	if err := os.WriteFile(mainTF, []byte(renderHCL("2", primarySecretV2, "2", secondarySecretV2, false)), 0o600); err != nil {
		t.Fatal(err)
	}
	planFile := filepath.Join(workDir, "rotate.tfplan")
	if out, code := runTofu("plan", "-detailed-exitcode", "-out="+planFile, "-no-color"); code != 2 {
		t.Fatalf("expected plan changes (exit 2) for rotation, got exit %d:\n%s", code, out)
	}

	planShowJSON, code := runTofu("show", "-json", planFile)
	if code != 0 {
		t.Fatalf("tofu show -json failed (exit %d):\n%s", code, planShowJSON)
	}
	var planDoc struct {
		ResourceChanges []struct {
			Address string `json:"address"`
			Change  struct {
				Actions []string `json:"actions"`
			} `json:"change"`
		} `json:"resource_changes"`
	}
	if err := json.Unmarshal([]byte(planShowJSON), &planDoc); err != nil {
		t.Fatalf("parse plan JSON: %v", err)
	}
	actionsByAddr := map[string][]string{}
	for _, rc := range planDoc.ResourceChanges {
		actionsByAddr[rc.Address] = rc.Change.Actions
	}
	if got := actionsByAddr["takoform_resource.primary_app"]; !slices.Equal(got, []string{"update"}) {
		t.Fatalf("expected in-place [update] for mutable Form rotation, got %v", got)
	}
	secActions := actionsByAddr["takoform_resource.secondary_replica"]
	if !slices.Equal(secActions, []string{"delete", "create"}) && !slices.Equal(secActions, []string{"create", "delete"}) {
		t.Fatalf("expected replace actions for immutable Form rotation, got %v", secActions)
	}

	if out, code := runTofu("apply", "-auto-approve", "-no-color", planFile); code != 0 {
		t.Fatalf("rotation tofu apply failed (exit %d):\n%s", code, out)
	}

	outputs2 := readOutputs()
	primaryIDv2 := outputs2["primary_app_id"].(string)
	primaryGen2 := outputs2["primary_app_gen"].(float64)
	secondaryIDv2 := outputs2["secondary_replica_id"].(string)

	if primaryIDv2 != primaryIDv1 || primaryGen2 != 2 {
		t.Fatalf("primary_app not updated in place: id=%q (want %q), gen=%v (want 2)", primaryIDv2, primaryIDv1, primaryGen2)
	}
	if secondaryIDv2 == secondaryIDv1 {
		t.Fatalf("secondary_replica was not replaced on immutable Form rotation: id stayed %q", secondaryIDv2)
	}
	if got, ok := hostA.LastPrivateInputs(primaryIDv2); !ok || got["API_KEY"] != primarySecretV2 {
		t.Fatalf("hostA v2 privateInputs = %+v (ok=%v)", got, ok)
	}
	if got, ok := hostB.LastPrivateInputs(secondaryIDv2); !ok || got["REPLICA_SECRET"] != secondarySecretV2 {
		t.Fatalf("hostB v2 privateInputs = %+v (ok=%v)", got, ok)
	}

	assertCleanState("after rotation", primarySecretV1, primarySecretV2, secondarySecretV1, secondarySecretV2)

	// Verify zero drift after rotation.
	if out, code := runTofu("plan", "-detailed-exitcode", "-no-color"); code != 0 {
		t.Fatalf("expected zero drift after rotation (exit 0), got exit %d:\n%s", code, out)
	}

	// 7. Pure-UID `tofu import` of existing resource on Host A + zero-drift semantic JSON check!
	if err := os.WriteFile(mainTF, []byte(renderHCL("2", primarySecretV2, "2", secondarySecretV2, true)), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, code := runTofu("import", "-no-color", "takoform_resource.imported", "res-import-target"); code != 0 {
		t.Fatalf("tofu import failed (exit %d):\n%s", code, out)
	}
	if out, code := runTofu("plan", "-detailed-exitcode", "-no-color"); code != 0 {
		t.Fatalf("expected zero drift immediately after pure-UID import (exit 0), got exit %d:\n%s", code, out)
	}
	assertCleanState("after pure-UID import", primarySecretV1, primarySecretV2, secondarySecretV1, secondarySecretV2)

	// 8. Destroy cleanly across both Hosts.
	if out, code := runTofu("destroy", "-auto-approve", "-no-color"); code != 0 {
		t.Fatalf("tofu destroy failed (exit %d):\n%s", code, out)
	}
	remainingA := hostA.Resources()
	if len(remainingA) != 1 || remainingA[0].UID != "res-seeded-ro" {
		t.Fatalf("expected only unmanaged seeded resource on hostA after destroy, got %+v", remainingA)
	}
	if remainingB := hostB.Resources(); len(remainingB) != 0 {
		t.Fatalf("expected zero resources on hostB after destroy, got %+v", remainingB)
	}
}

// Protocol v6 test helpers.

func objectFromValues(t *testing.T, objType tftypes.Object, overrides map[string]tftypes.Value) tftypes.Value {
	t.Helper()
	vals := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for k, typ := range objType.AttributeTypes {
		if v, ok := overrides[k]; ok {
			vals[k] = v
		} else {
			vals[k] = tftypes.NewValue(typ, nil)
		}
	}
	return tftypes.NewValue(objType, vals)
}

func mustDynamic(t *testing.T, val tftypes.Value) *tfprotov6.DynamicValue {
	t.Helper()
	dv, err := tfprotov6.NewDynamicValue(val.Type(), val)
	if err != nil {
		t.Fatalf("NewDynamicValue: %v", err)
	}
	return &dv
}

func mustUnmarshal(t *testing.T, dv *tfprotov6.DynamicValue, typ tftypes.Type) tftypes.Value {
	t.Helper()
	if dv == nil {
		t.Fatal("unexpected nil DynamicValue")
	}
	v, err := dv.Unmarshal(typ)
	if err != nil {
		t.Fatalf("DynamicValue.Unmarshal: %v", err)
	}
	return v
}

func hasErrorDiag(diags []*tfprotov6.Diagnostic) bool {
	for _, d := range diags {
		if d.Severity == tfprotov6.DiagnosticSeverityError {
			return true
		}
	}
	return false
}

func formatDiags(diags []*tfprotov6.Diagnostic) string {
	parts := make([]string, 0, len(diags))
	for _, d := range diags {
		parts = append(parts, fmt.Sprintf("[%v] %s: %s", d.Severity, d.Summary, d.Detail))
	}
	return strings.Join(parts, "; ")
}

func attrString(t *testing.T, obj tftypes.Value, name string) string {
	t.Helper()
	var fields map[string]tftypes.Value
	if err := obj.As(&fields); err != nil {
		t.Fatalf("obj.As: %v", err)
	}
	v, ok := fields[name]
	if !ok {
		t.Fatalf("missing attribute %q", name)
	}
	if v.IsNull() || !v.IsKnown() {
		return ""
	}
	var s string
	if err := v.As(&s); err != nil {
		t.Fatalf("attribute %q as string: %v", name, err)
	}
	return s
}

func attrInt64(t *testing.T, obj tftypes.Value, name string) int64 {
	t.Helper()
	var fields map[string]tftypes.Value
	if err := obj.As(&fields); err != nil {
		t.Fatalf("obj.As: %v", err)
	}
	v, ok := fields[name]
	if !ok {
		t.Fatalf("missing attribute %q", name)
	}
	if v.IsNull() || !v.IsKnown() {
		return 0
	}
	f := new(big.Float)
	if err := v.As(&f); err != nil {
		t.Fatalf("attribute %q as number: %v", name, err)
	}
	n, _ := f.Int64()
	return n
}
