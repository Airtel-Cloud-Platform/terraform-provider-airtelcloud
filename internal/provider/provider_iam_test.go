package provider

import (
	"context"
	"testing"

	fwprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/Airtel-Cloud-Platform/terraform-provider-airtelcloud/internal/client"
)

func configureProviderForTest(t *testing.T, overrides map[string]tftypes.Value) (*fwprovider.ConfigureResponse, *client.Client) {
	t.Helper()

	p := New("test")().(*AirtelCloudProvider)
	var schemaResp fwprovider.SchemaResponse
	p.Schema(context.Background(), fwprovider.SchemaRequest{}, &schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("Schema() diagnostics: %v", schemaResp.Diagnostics)
	}

	attrTypes := map[string]tftypes.Type{
		"api_endpoint":          tftypes.String,
		"api_key":               tftypes.String,
		"api_secret":            tftypes.String,
		"region":                tftypes.String,
		"organization":          tftypes.String,
		"project_name":          tftypes.String,
		"subnet_id":             tftypes.String,
		"sts_endpoint":          tftypes.String,
		"role_acr":              tftypes.String,
		"session_token":         tftypes.String,
		"credential_expiration": tftypes.String,
		"cell_id":               tftypes.String,
		"auth_region":           tftypes.String,
		"auth_service":          tftypes.String,
		"allow_http":            tftypes.Bool,
		"insecure_skip_verify":  tftypes.Bool,
	}

	vals := make(map[string]tftypes.Value, len(attrTypes))
	for k, typ := range attrTypes {
		vals[k] = tftypes.NewValue(typ, nil)
	}
	for k, v := range overrides {
		vals[k] = v
	}

	raw := tftypes.NewValue(tftypes.Object{AttributeTypes: attrTypes}, vals)
	cfg := tfsdk.Config{
		Raw:    raw,
		Schema: schemaResp.Schema,
	}

	var resp fwprovider.ConfigureResponse
	p.Configure(context.Background(), fwprovider.ConfigureRequest{Config: cfg}, &resp)

	c, _ := resp.ResourceData.(*client.Client)
	return &resp, c
}

func clearAirtelEnv(t *testing.T) {
	t.Helper()
	for _, env := range []string{
		"AIRTEL_API_ENDPOINT",
		"AIRTEL_API_KEY",
		"AIRTEL_API_SECRET",
		"AIRTEL_REGION",
		"AIRTEL_ORGANIZATION",
		"AIRTEL_PROJECT_NAME",
		"AIRTEL_SUBNET_ID",
		"AIRTEL_STS_ENDPOINT",
		"AIRTEL_ROLE_ACR",
		"AIRTEL_SESSION_TOKEN",
		"AIRTEL_CREDENTIAL_EXPIRATION",
		"AIRTEL_CELL_ID",
		"AIRTEL_AUTH_REGION",
		"AIRTEL_AUTH_SERVICE",
		"AIRTEL_ALLOW_HTTP",
		"AIRTEL_INSECURE_SKIP_VERIFY",
	} {
		t.Setenv(env, "")
	}
}

func TestProviderConfigure_IAMAssumeRoleDefaultEndpoints(t *testing.T) {
	clearAirtelEnv(t)

	resp, c := configureProviderForTest(t, map[string]tftypes.Value{
		"api_key":    tftypes.NewValue(tftypes.String, "TESTKEY"),
		"api_secret": tftypes.NewValue(tftypes.String, "test-secret"),
		"role_acr":   tftypes.NewValue(tftypes.String, "acr:apc:iam::123:role/terraform"),
	})
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	if c == nil {
		t.Fatal("expected configured client, got nil")
	}
	if got := c.BaseURL.String(); got != defaultAPIEndpoint {
		t.Fatalf("expected default api_endpoint %q, got %q", defaultAPIEndpoint, got)
	}
}

func TestProviderConfigure_IAMAssumeRoleMode(t *testing.T) {
	clearAirtelEnv(t)

	resp, c := configureProviderForTest(t, map[string]tftypes.Value{
		"api_endpoint": tftypes.NewValue(tftypes.String, "https://gateway.example.test/cmp-api"),
		"api_key":      tftypes.NewValue(tftypes.String, "TESTKEY"),
		"api_secret":   tftypes.NewValue(tftypes.String, "test-secret"),
		"sts_endpoint": tftypes.NewValue(tftypes.String, "https://sts.example.test/api/v1/sts/assume-role"),
		"role_acr":     tftypes.NewValue(tftypes.String, "acr:apc:iam::123:role/terraform"),
		"cell_id":      tftypes.NewValue(tftypes.String, "cell-123"),
		"auth_region":  tftypes.NewValue(tftypes.String, "us-east-1"),
		"auth_service": tftypes.NewValue(tftypes.String, "cmp-api"),
	})
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	if c == nil {
		t.Fatal("expected configured client, got nil")
	}
}

func TestProviderConfigure_IAMDirectSTSAndEnvVars(t *testing.T) {
	clearAirtelEnv(t)
	t.Setenv("AIRTEL_API_ENDPOINT", "http://qa-gateway.example.test/cmp-api")
	t.Setenv("AIRTEL_API_KEY", "STSKEY")
	t.Setenv("AIRTEL_API_SECRET", "sts-secret")
	t.Setenv("AIRTEL_SESSION_TOKEN", "sts-session-token")
	t.Setenv("AIRTEL_CREDENTIAL_EXPIRATION", "2099-01-01T00:00:00Z")
	t.Setenv("AIRTEL_ALLOW_HTTP", "true")

	resp, c := configureProviderForTest(t, nil)
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	if c == nil {
		t.Fatal("expected configured client, got nil")
	}
}

func TestProviderConfigure_IAMValidationErrors(t *testing.T) {
	tests := []struct {
		name      string
		env       map[string]string
		overrides map[string]tftypes.Value
	}{
		{
			name: "missing role_acr and session_token",
			overrides: map[string]tftypes.Value{
				"api_key":    tftypes.NewValue(tftypes.String, "TESTKEY"),
				"api_secret": tftypes.NewValue(tftypes.String, "test-secret"),
			},
		},
		{
			name: "sts_endpoint without role_acr",
			overrides: map[string]tftypes.Value{
				"api_key":      tftypes.NewValue(tftypes.String, "TESTKEY"),
				"api_secret":   tftypes.NewValue(tftypes.String, "test-secret"),
				"sts_endpoint": tftypes.NewValue(tftypes.String, "https://sts.example.test/assume"),
			},
		},
		{
			name: "credential_expiration in assume-role mode",
			overrides: map[string]tftypes.Value{
				"api_key":               tftypes.NewValue(tftypes.String, "TESTKEY"),
				"api_secret":            tftypes.NewValue(tftypes.String, "test-secret"),
				"role_acr":              tftypes.NewValue(tftypes.String, "acr:role"),
				"session_token":         tftypes.NewValue(tftypes.String, "parent-tok"),
				"credential_expiration": tftypes.NewValue(tftypes.String, "2099-01-01T00:00:00Z"),
			},
		},
		{
			name: "invalid credential_expiration format",
			overrides: map[string]tftypes.Value{
				"api_key":               tftypes.NewValue(tftypes.String, "TESTKEY"),
				"api_secret":            tftypes.NewValue(tftypes.String, "test-secret"),
				"session_token":         tftypes.NewValue(tftypes.String, "tok"),
				"credential_expiration": tftypes.NewValue(tftypes.String, "not-a-timestamp"),
			},
		},
		{
			name: "invalid AIRTEL_ALLOW_HTTP boolean",
			env: map[string]string{
				"AIRTEL_ALLOW_HTTP": "not-a-bool",
			},
			overrides: map[string]tftypes.Value{
				"api_key":    tftypes.NewValue(tftypes.String, "TESTKEY"),
				"api_secret": tftypes.NewValue(tftypes.String, "test-secret"),
				"role_acr":   tftypes.NewValue(tftypes.String, "acr:role"),
			},
		},
		{
			name: "http api_endpoint rejected without allow_http in IAM mode",
			overrides: map[string]tftypes.Value{
				"api_endpoint": tftypes.NewValue(tftypes.String, "http://qa.example.test/cmp-api"),
				"api_key":      tftypes.NewValue(tftypes.String, "TESTKEY"),
				"api_secret":   tftypes.NewValue(tftypes.String, "test-secret"),
				"role_acr":     tftypes.NewValue(tftypes.String, "acr:role"),
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			clearAirtelEnv(t)
			for k, v := range tc.env {
				t.Setenv(k, v)
			}
			resp, _ := configureProviderForTest(t, tc.overrides)
			if !resp.Diagnostics.HasError() {
				t.Fatalf("expected error diagnostic for %s, got none", tc.name)
			}
		})
	}
}
