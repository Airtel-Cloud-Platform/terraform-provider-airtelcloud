package client

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Airtel-Cloud-Platform/terraform-provider-airtelcloud/internal/client/testutil"
	"github.com/Airtel-Cloud-Platform/terraform-provider-airtelcloud/internal/models"
)

func TestListVPCs(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(ms *testutil.MockServer)
		wantCount int
		wantErr   bool
	}{
		{
			name:      "successful list",
			wantCount: 2,
		},
		{
			name: "empty list",
			setup: func(ms *testutil.MockServer) {
				ms.AddHandler("GET", "/api/network-manager/v1/domain/test-org/project/test-project/networks", func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					json.NewEncoder(w).Encode(models.VPCListResponse{Count: 0, Items: []models.VPC{}})
				})
			},
			wantCount: 0,
		},
		{
			name: "server error",
			setup: func(ms *testutil.MockServer) {
				ms.SetErrorResponse("GET", "/api/network-manager/v1/domain/test-org/project/test-project/networks", 500, "Internal server error")
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockServer := testutil.NewMockServer()
			defer mockServer.Close()

			if tt.setup != nil {
				tt.setup(mockServer)
			}

			baseURL := strings.TrimSuffix(mockServer.URL, "/")
			client, _ := NewClient(baseURL, "test-api-key", "test-api-secret", "south-1", "test-org", "test-project", "")

			response, err := client.ListVPCs(context.Background())

			if (err != nil) != tt.wantErr {
				t.Errorf("ListVPCs() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if response.Count != tt.wantCount {
					t.Errorf("ListVPCs() Count = %d, want %d", response.Count, tt.wantCount)
				}
				if len(response.Items) != tt.wantCount {
					t.Errorf("ListVPCs() len(Items) = %d, want %d", len(response.Items), tt.wantCount)
				}
				if tt.wantCount == 2 {
					if response.Items[0].ID != "vpc-1" {
						t.Errorf("ListVPCs() first ID = %v, want vpc-1", response.Items[0].ID)
					}
					if response.Items[0].Name != "vpc-default" {
						t.Errorf("ListVPCs() first Name = %v, want vpc-default", response.Items[0].Name)
					}
					if response.Items[1].CIDRBlock != "172.16.0.0/16" {
						t.Errorf("ListVPCs() second CIDRBlock = %v, want 172.16.0.0/16", response.Items[1].CIDRBlock)
					}
				}
			}
		})
	}
}

func TestCreatedVPCFromResponse(t *testing.T) {
	vpc, op := createdVPCFromResponse([]byte(`{"networkId":"vpc-new","name":"tft","ipv4AddressSpace":"10.40.0.0/16","state":"Initializing"}`))
	if op != "" || vpc == nil || vpc.ID != "vpc-new" || vpc.CIDRBlock != "10.40.0.0/16" {
		t.Fatalf("direct network object: vpc=%+v op=%q", vpc, op)
	}

	vpc, op = createdVPCFromResponse([]byte(`{"vpc":{"networkId":"vpc-wrap"},"operation_id":"op-1"}`))
	if op != "op-1" || vpc == nil || vpc.ID != "vpc-wrap" {
		t.Fatalf("wrapper: vpc=%+v op=%q", vpc, op)
	}

	vpc, op = createdVPCFromResponse(nil)
	if vpc != nil || op != "" {
		t.Fatalf("empty: vpc=%+v op=%q", vpc, op)
	}
}

func TestCreateVPCAcceptsNetworkObject(t *testing.T) {
	mockServer := testutil.NewMockServer()
	defer mockServer.Close()

	const (
		createPath = "/api/network-manager/v1/domain/test-org/project/test-project/network"
		getPath    = "/api/network-manager/v1/domain/test-org/project/test-project/network/vpc-new"
	)
	var sent models.CreateVPCRequest
	mockServer.AddHandler(http.MethodPost, createPath, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&sent); err != nil {
			t.Errorf("decode request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"networkId":"vpc-new","name":"tft-vpc-n1","ipv4AddressSpace":"10.40.0.0/16","region":"north","state":"Initializing"}`))
	})
	mockServer.AddHandler(http.MethodGet, getPath, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"networkId":"vpc-new","name":"tft-vpc-n1","ipv4AddressSpace":"10.40.0.0/16","region":"north","state":"Allocated"}`))
	})

	baseURL := strings.TrimSuffix(mockServer.URL, "/")
	c, err := NewClient(baseURL, "test-api-key", "test-api-secret", "north", "test-org", "test-project", "")
	if err != nil {
		t.Fatalf("client: %v", err)
	}

	vpc, err := c.CreateVPCWithTimeout(context.Background(), &models.CreateVPCRequest{
		Name:      "tft-vpc-n1",
		CIDRBlock: "10.40.0.0/16",
	}, time.Minute)
	if err != nil {
		t.Fatalf("CreateVPCWithTimeout: %v", err)
	}
	if vpc.ID != "vpc-new" || vpc.State != "Allocated" || vpc.CIDRBlock != "10.40.0.0/16" {
		t.Fatalf("vpc = %+v", vpc)
	}
	if sent.Region != "north" || sent.CIDRBlock != "10.40.0.0/16" {
		t.Fatalf("sent region=%q cidr=%q", sent.Region, sent.CIDRBlock)
	}
}

func TestCreateVPCReportsFailedState(t *testing.T) {
	mockServer := testutil.NewMockServer()
	defer mockServer.Close()

	const (
		createPath = "/api/network-manager/v1/domain/test-org/project/test-project/network"
		getPath    = "/api/network-manager/v1/domain/test-org/project/test-project/network/vpc-new"
	)
	mockServer.AddHandler(http.MethodPost, createPath, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"networkId":"vpc-new","name":"tft-vpc-n1","ipv4AddressSpace":"10.40.0.0/16","region":"north","state":"Initializing"}`))
	})
	mockServer.AddHandler(http.MethodGet, getPath, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"networkId":"vpc-new","name":"tft-vpc-n1","state":"Failed","errorMessage":"No VNI found for given region: north and provider: arista","isDefaultNetwork":false}`))
	})

	baseURL := strings.TrimSuffix(mockServer.URL, "/")
	c, err := NewClient(baseURL, "test-api-key", "test-api-secret", "north", "test-org", "test-project", "")
	if err != nil {
		t.Fatalf("client: %v", err)
	}

	_, err = c.CreateVPCWithTimeout(context.Background(), &models.CreateVPCRequest{
		Name:      "tft-vpc-n1",
		CIDRBlock: "10.40.0.0/16",
		Region:    "north",
	}, time.Minute)
	if err == nil || !strings.Contains(err.Error(), "No VNI found for given region: north") {
		t.Fatalf("error = %v", err)
	}
}
