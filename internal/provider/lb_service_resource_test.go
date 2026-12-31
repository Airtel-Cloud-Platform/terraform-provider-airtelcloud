package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestLBServiceSchemaExcludesHA(t *testing.T) {
	t.Parallel()

	var resp resource.SchemaResponse
	(&LBServiceResource{}).Schema(context.Background(), resource.SchemaRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("Schema diagnostics: %v", resp.Diagnostics)
	}

	if _, exists := resp.Schema.Attributes["ha"]; exists {
		t.Fatal("ha must not be exposed on airtelcloud_lb_service (not a CMP GUI option)")
	}

	for _, name := range []string{"id", "name", "description", "vpc_name", "vpc_id", "subnet_name", "subnet_id", "flavor_id", "status", "operating_status", "az_name", "created"} {
		if _, exists := resp.Schema.Attributes[name]; !exists {
			t.Fatalf("missing attribute %q", name)
		}
	}
}

func TestLBServiceValidateConfig(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	var schemaResp resource.SchemaResponse
	(&LBServiceResource{}).Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	rootType := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)

	buildCfg := func(overrides map[string]string) tfsdk.Config {
		vals := make(map[string]tftypes.Value, len(rootType.AttributeTypes))
		for k, typ := range rootType.AttributeTypes {
			vals[k] = tftypes.NewValue(typ, nil)
		}
		for k, v := range overrides {
			vals[k] = tftypes.NewValue(tftypes.String, v)
		}
		return tfsdk.Config{
			Schema: schemaResp.Schema,
			Raw:    tftypes.NewValue(rootType, vals),
		}
	}

	tests := map[string]struct {
		fields  map[string]string
		wantErr bool
	}{
		"valid vpc_name and subnet_name": {
			fields: map[string]string{"name": "web-lb", "vpc_name": "my-vpc", "subnet_name": "my-subnet"},
		},
		"valid vpc_id and subnet_id": {
			fields: map[string]string{"name": "web-lb", "vpc_id": "vpc-1", "subnet_id": "sub-1"},
		},
		"both vpc_id and vpc_name": {
			fields:  map[string]string{"vpc_id": "vpc-1", "vpc_name": "my-vpc", "subnet_name": "my-subnet"},
			wantErr: true,
		},
		"missing vpc": {
			fields:  map[string]string{"subnet_name": "my-subnet"},
			wantErr: true,
		},
		"both subnet_id and subnet_name": {
			fields:  map[string]string{"vpc_name": "my-vpc", "subnet_id": "sub-1", "subnet_name": "my-subnet"},
			wantErr: true,
		},
		"missing subnet": {
			fields:  map[string]string{"vpc_name": "my-vpc"},
			wantErr: true,
		},
	}

	r := &LBServiceResource{}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var resp resource.ValidateConfigResponse
			r.ValidateConfig(ctx, resource.ValidateConfigRequest{
				Config: buildCfg(tc.fields),
			}, &resp)
			if tc.wantErr && !resp.Diagnostics.HasError() {
				t.Fatal("expected validation error, got none")
			}
			if !tc.wantErr && resp.Diagnostics.HasError() {
				t.Fatalf("unexpected validation error: %v", resp.Diagnostics)
			}
		})
	}
}
