package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	"github.com/Airtel-Cloud-Platform/terraform-provider-airtelcloud/internal/client"
)

func TestSecurityGroupRuleReadMatchesLiveAPIKeyAndPreservesNulls(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet && r.URL.Path == "/api/v2.1/networks/domain/test-org/project/test-proj/networks/security-groups/sg-uuid-1/" {
			_, _ = w.Write([]byte(`{
				"id": 42,
				"uuid": "sg-uuid-1",
				"security_group_name": "app-sg",
				"status": "Active",
				"security_group_rule_security_group": [
					{
						"id": 1001,
						"uuid": "rule-uuid-1",
						"direction": "ingress",
						"protocol": "tcp",
						"port_range_min": "443",
						"port_range_max": "443",
						"remote_ip_prefix": "10.0.0.0/8",
						"remote_group_id": null,
						"ethertype": "IPv4",
						"description": null,
						"status": "Active"
					}
				]
			}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(map[string]string{"message": "not found"})
	}))
	defer srv.Close()

	c, err := client.NewClient(srv.URL, "k", "s", "south", "test-org", "test-proj", "")
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	ctx := context.Background()
	res := &SecurityGroupRuleResource{client: c}
	var schemaResp resource.SchemaResponse
	res.Schema(ctx, resource.SchemaRequest{}, &schemaResp)

	initial := SecurityGroupRuleResourceModel{
		ID:                          types.Int64Value(1001),
		UUID:                        types.StringValue("rule-uuid-1"),
		SecurityGroupID:             types.Int64Value(42),
		SecurityGroupName:           types.StringValue("app-sg"),
		SecurityGroupUUID:           types.StringValue("sg-uuid-1"),
		Direction:                   types.StringValue("ingress"),
		Protocol:                    types.StringValue("tcp"),
		PortRangeMin:                types.StringValue("443"),
		PortRangeMax:                types.StringValue("443"),
		RemoteIPPrefix:              types.StringValue("10.0.0.0/8"),
		RemoteGroupID:               types.StringNull(),
		Ethertype:                   types.StringValue("IPv4"),
		Description:                 types.StringNull(),
		Status:                      types.StringValue("Active"),
		ProviderSecurityGroupRuleID: types.StringValue("prov-rule-1"),
	}

	state := tfsdk.State{
		Schema: schemaResp.Schema,
		Raw:    tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil),
	}
	if diags := state.Set(ctx, &initial); diags.HasError() {
		t.Fatalf("state.Set: %v", diags)
	}

	readResp := resource.ReadResponse{State: state}
	res.Read(ctx, resource.ReadRequest{State: state}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("Read diagnostics: %v", readResp.Diagnostics)
	}
	if readResp.State.Raw.IsNull() {
		t.Fatal("Read unexpectedly removed existing rule from state")
	}

	var got SecurityGroupRuleResourceModel
	if diags := readResp.State.Get(ctx, &got); diags.HasError() {
		t.Fatalf("State.Get: %v", diags)
	}
	if got.UUID.ValueString() != "rule-uuid-1" {
		t.Fatalf("UUID = %q, want rule-uuid-1", got.UUID.ValueString())
	}
	if !got.Description.IsNull() {
		t.Fatalf("Description = %v, want null (no drift when omitted)", got.Description)
	}
	if !got.RemoteGroupID.IsNull() {
		t.Fatalf("RemoteGroupID = %v, want null", got.RemoteGroupID)
	}
	if got.ProviderSecurityGroupRuleID.ValueString() != "prov-rule-1" {
		t.Fatalf("ProviderSecurityGroupRuleID = %q, want prov-rule-1", got.ProviderSecurityGroupRuleID.ValueString())
	}
}
