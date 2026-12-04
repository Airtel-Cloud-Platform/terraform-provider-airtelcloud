package provider

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/Airtel-Cloud-Platform/terraform-provider-airtelcloud/internal/models"
)

func TestBuildCreateSubnetRequestRegionalVIP(t *testing.T) {
	req := buildCreateSubnetRequest(SubnetResourceModel{
		Name:             types.StringValue("temporal-server"),
		Description:      types.StringValue("Subnet for temporal worker"),
		IPv4AddressSpace: types.StringValue("10.29.71.0/24"),
		SubnetSubRole:    types.StringValue(subnetSubRoleRegionalVIP),
		AvailabilityZone: types.StringNull(),
	}, []string{"tft"}, "south")

	body, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	got := string(body)
	for _, want := range []string{
		`"subnetSubRole":"Regional_vip"`,
		`"subnetRole":"Tenant"`,
		`"deploymentType":"Dynamic"`,
		`"isOnboarded":true`,
		`"region":"south"`,
		`"ipv4AddressSpace":"10.29.71.0/24"`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("body %s missing %s", got, want)
		}
	}
	if strings.Contains(got, `"az"`) {
		t.Fatalf("regional VIP request must omit az: %s", got)
	}
}

func TestBuildCreateSubnetRequestZonalAndPrivate(t *testing.T) {
	zonal := buildCreateSubnetRequest(SubnetResourceModel{
		Name:             types.StringValue("app-vip"),
		IPv4AddressSpace: types.StringValue("10.29.20.0/24"),
		SubnetSubRole:    types.StringValue(subnetSubRoleZonalVIP),
		AvailabilityZone: types.StringValue("S2"),
	}, nil, "south")
	if zonal.SubnetSubRole != "Vip" || zonal.AvailabilityZone != "S2" || zonal.Region != "" || zonal.IsOnboarded != nil {
		t.Fatalf("zonal = %+v", zonal)
	}

	priv := buildCreateSubnetRequest(SubnetResourceModel{
		Name:             types.StringValue("app-priv"),
		IPv4AddressSpace: types.StringValue("10.29.21.0/24"),
		SubnetSubRole:    types.StringValue(subnetSubRolePrivate),
		AvailabilityZone: types.StringValue("S1"),
	}, nil, "south")
	if priv.SubnetSubRole != "Private" || priv.AvailabilityZone != "S1" {
		t.Fatalf("private = %+v", priv)
	}
}

func TestMapSubnetToModelRoles(t *testing.T) {
	ctx := context.Background()

	var regData SubnetResourceModel
	var diags diag.Diagnostics
	mapSubnetToModel(ctx, &models.Subnet{
		SubnetID:         "sub-reg",
		Name:             "reg",
		IPv4AddressSpace: "10.29.71.0/24",
		SubnetSubRole:    "Regional_vip",
		Region:           "south",
		State:            "Allocated",
	}, &regData, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diags: %v", diags)
	}
	if regData.SubnetSubRole.ValueString() != subnetSubRoleRegionalVIP {
		t.Fatalf("regional role = %q", regData.SubnetSubRole.ValueString())
	}
	if !regData.AvailabilityZone.IsNull() {
		t.Fatalf("regional az should be null, got %v", regData.AvailabilityZone)
	}

	var zonalData SubnetResourceModel
	mapSubnetToModel(ctx, &models.Subnet{
		SubnetID:         "sub-zonal",
		Name:             "zonal",
		AvailabilityZone: "S2",
		IPv4AddressSpace: "10.29.72.0/24",
		SubnetSubRole:    "Vip",
		Region:           "south",
		State:            "Allocated",
	}, &zonalData, &diags)
	if zonalData.SubnetSubRole.ValueString() != subnetSubRoleZonalVIP {
		t.Fatalf("zonal role = %q", zonalData.SubnetSubRole.ValueString())
	}
	if zonalData.AvailabilityZone.ValueString() != "S2" {
		t.Fatalf("zonal az = %q", zonalData.AvailabilityZone.ValueString())
	}
}
