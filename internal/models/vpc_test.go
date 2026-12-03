package models

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestCreateVPCRequestJSON(t *testing.T) {
	req := CreateVPCRequest{
		Name:      "example-vpc",
		CIDRBlock: "10.0.0.0/16",
		Region:    "south",
	}

	body, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	got := string(body)
	for _, want := range []string{
		`"name":"example-vpc"`,
		`"ipv4AddressSpace":"10.0.0.0/16"`,
		`"region":"south"`,
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("body %s does not contain %s", got, want)
		}
	}
	if strings.Contains(got, "cidr_block") {
		t.Fatalf("body still uses cidr_block: %s", got)
	}
}

func TestVPCUnmarshalsNetworkFields(t *testing.T) {
	var vpc VPC
	body := []byte(`{"networkId":"vpc-1","name":"copper-vpc1","ipv4AddressSpace":"10.29.0.0/16","region":"south","state":"Allocated","isDefaultNetwork":true}`)
	if err := json.Unmarshal(body, &vpc); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if vpc.ID != "vpc-1" || vpc.CIDRBlock != "10.29.0.0/16" || !vpc.IsDefault {
		t.Fatalf("vpc = %+v", vpc)
	}
}
