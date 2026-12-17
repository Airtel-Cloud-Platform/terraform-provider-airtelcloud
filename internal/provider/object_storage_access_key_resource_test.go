package provider

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestBuildCreateAccessKeyRequestProjectLevel(t *testing.T) {
	req := buildCreateAccessKeyRequest(ObjectStorageAccessKeyResourceModel{
		BucketName: types.StringNull(),
		ReadOnly:   types.BoolValue(false),
		Expiry:     types.Int64Value(2592000),
	}, 1795426371)

	body, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	got := string(body)
	if strings.Contains(got, `"read_only"`) {
		t.Fatalf("project-level request should omit read_only: %s", got)
	}
	if !strings.Contains(got, `"expiry":1798018371`) {
		t.Fatalf("unexpected expiry in body: %s", got)
	}
}

func TestBuildCreateAccessKeyRequestBucketLevel(t *testing.T) {
	for _, tc := range []struct {
		name     string
		readOnly bool
		want     string
	}{
		{name: "read-write default", readOnly: false, want: `"read_only":false`},
		{name: "read-only true", readOnly: true, want: `"read_only":true`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := buildCreateAccessKeyRequest(ObjectStorageAccessKeyResourceModel{
				BucketName: types.StringValue("pktest1312-s2"),
				ReadOnly:   types.BoolValue(tc.readOnly),
				Expiry:     types.Int64Value(2592000),
			}, 1795426371)

			body, err := json.Marshal(req)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			got := string(body)
			if !strings.Contains(got, tc.want) {
				t.Fatalf("body %s missing %s", got, tc.want)
			}
			if !strings.Contains(got, `"expiry":1798018371`) {
				t.Fatalf("body %s missing expiry", got)
			}
		})
	}
}

func TestObjectStorageAccessKeyValidateConfig(t *testing.T) {
	ctx := context.Background()
	r := &ObjectStorageAccessKeyResource{}

	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	objType := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)

	makeConfig := func(bucketVal, readOnlyVal tftypes.Value) tfsdk.Config {
		raw := tftypes.NewValue(objType, map[string]tftypes.Value{
			"id":               tftypes.NewValue(tftypes.String, nil),
			"bucket_name":      bucketVal,
			"read_only":        readOnlyVal,
			"expiry":           tftypes.NewValue(tftypes.Number, 2592000),
			"access_key_id":    tftypes.NewValue(tftypes.String, nil),
			"access_key":       tftypes.NewValue(tftypes.String, nil),
			"secret_key":       tftypes.NewValue(tftypes.String, nil),
			"url":              tftypes.NewValue(tftypes.String, nil),
			"create_time":      tftypes.NewValue(tftypes.Number, nil),
			"expiry_timestamp": tftypes.NewValue(tftypes.Number, nil),
		})
		return tfsdk.Config{Raw: raw, Schema: schemaResp.Schema}
	}

	tests := []struct {
		name      string
		bucket    tftypes.Value
		readOnly  tftypes.Value
		wantError bool
	}{
		{
			name:      "project key without read_only",
			bucket:    tftypes.NewValue(tftypes.String, nil),
			readOnly:  tftypes.NewValue(tftypes.Bool, nil),
			wantError: false,
		},
		{
			name:      "project key with read_only false",
			bucket:    tftypes.NewValue(tftypes.String, nil),
			readOnly:  tftypes.NewValue(tftypes.Bool, false),
			wantError: false,
		},
		{
			name:      "project key with read_only true fails",
			bucket:    tftypes.NewValue(tftypes.String, nil),
			readOnly:  tftypes.NewValue(tftypes.Bool, true),
			wantError: true,
		},
		{
			name:      "bucket key with read_only true succeeds",
			bucket:    tftypes.NewValue(tftypes.String, "pktest1312-s2"),
			readOnly:  tftypes.NewValue(tftypes.Bool, true),
			wantError: false,
		},
		{
			name:      "unknown bucket_name with read_only true succeeds",
			bucket:    tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
			readOnly:  tftypes.NewValue(tftypes.Bool, true),
			wantError: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var resp resource.ValidateConfigResponse
			r.ValidateConfig(ctx, resource.ValidateConfigRequest{
				Config: makeConfig(tc.bucket, tc.readOnly),
			}, &resp)
			if resp.Diagnostics.HasError() != tc.wantError {
				t.Fatalf("HasError() = %v, want %v (diags: %v)", resp.Diagnostics.HasError(), tc.wantError, resp.Diagnostics)
			}
		})
	}
}

func TestObjectStorageAccessKeyImportState(t *testing.T) {
	ctx := context.Background()
	r := &ObjectStorageAccessKeyResource{}

	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	emptyState := func() tfsdk.State {
		return tfsdk.State{
			Raw:    tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil),
			Schema: schemaResp.Schema,
		}
	}

	// Project-level import
	respProj := resource.ImportStateResponse{State: emptyState()}
	r.ImportState(ctx, resource.ImportStateRequest{ID: "ak-proj-1"}, &respProj)
	if respProj.Diagnostics.HasError() {
		t.Fatalf("project import failed: %v", respProj.Diagnostics)
	}
	var gotID types.String
	var gotBucket types.String
	respProj.State.GetAttribute(ctx, path.Root("access_key_id"), &gotID)
	respProj.State.GetAttribute(ctx, path.Root("bucket_name"), &gotBucket)
	if gotID.ValueString() != "ak-proj-1" || !gotBucket.IsNull() {
		t.Fatalf("project import got id=%q bucket=%v", gotID.ValueString(), gotBucket)
	}

	// Bucket-level import
	respBucket := resource.ImportStateResponse{State: emptyState()}
	r.ImportState(ctx, resource.ImportStateRequest{ID: "pktest1312-s2/ak-bkt-1"}, &respBucket)
	if respBucket.Diagnostics.HasError() {
		t.Fatalf("bucket import failed: %v", respBucket.Diagnostics)
	}
	respBucket.State.GetAttribute(ctx, path.Root("access_key_id"), &gotID)
	respBucket.State.GetAttribute(ctx, path.Root("bucket_name"), &gotBucket)
	if gotID.ValueString() != "ak-bkt-1" || gotBucket.ValueString() != "pktest1312-s2" {
		t.Fatalf("bucket import got id=%q bucket=%q", gotID.ValueString(), gotBucket.ValueString())
	}

	// Malformed composite import
	respBad := resource.ImportStateResponse{State: emptyState()}
	r.ImportState(ctx, resource.ImportStateRequest{ID: "/ak-only"}, &respBad)
	if !respBad.Diagnostics.HasError() {
		t.Fatalf("expected error for malformed import ID")
	}
}
