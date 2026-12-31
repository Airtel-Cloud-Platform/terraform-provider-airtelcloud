package client

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/Airtel-Cloud-Platform/terraform-provider-airtelcloud/internal/client/testutil"
	"github.com/Airtel-Cloud-Platform/terraform-provider-airtelcloud/internal/models"
)

func TestCreateSecurityGroup(t *testing.T) {
	mockServer := testutil.NewMockServer()
	defer mockServer.Close()

	baseURL := strings.TrimSuffix(mockServer.URL, "/")
	client, _ := NewClient(baseURL, "test-api-key", "test-api-secret", "south-1", "test-org", "test-project", "")

	tests := []struct {
		name    string
		request *models.CreateSecurityGroupRequest
		wantErr bool
	}{
		{
			name: "successful security group creation",
			request: &models.CreateSecurityGroupRequest{
				SecurityGroupName: "test-sg",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sg, err := client.CreateSecurityGroup(context.Background(), tt.request)

			if (err != nil) != tt.wantErr {
				t.Errorf("CreateSecurityGroup() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if sg == nil {
					t.Error("CreateSecurityGroup() returned nil")
					return
				}
				if sg.ID == 0 {
					t.Error("CreateSecurityGroup() returned zero ID")
				}
				if sg.SecurityGroupName != "test-sg" {
					t.Errorf("CreateSecurityGroup() name = %v, want test-sg", sg.SecurityGroupName)
				}
				if sg.Status != "ACTIVE" {
					t.Errorf("CreateSecurityGroup() status = %v, want ACTIVE", sg.Status)
				}
			}
		})
	}
}

func TestCreateSecurityGroupWithAvailabilityZone(t *testing.T) {
	mockServer := testutil.NewMockServer()
	defer mockServer.Close()

	var receivedAZ string
	mockServer.AddHandler("POST", "/api/v2.1/networks/domain/test-org/project/test-project/networks/security-groups/", func(w http.ResponseWriter, r *http.Request) {
		receivedAZ = r.Header.Get("ce-availability-zone")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)

		sg := models.SecurityGroupDetail{
			ID:                1,
			UUID:              "sg-uuid-az",
			SecurityGroupName: "test-sg-az",
			Status:            "ACTIVE",
			AZName:            "south-1b",
			AZRegion:          "south-1",
		}
		json.NewEncoder(w).Encode(sg)
	})

	baseURL := strings.TrimSuffix(mockServer.URL, "/")
	c, _ := NewClient(baseURL, "test-api-key", "test-api-secret", "south-1", "test-org", "test-project", "")
	azClient := c.WithAvailabilityZone("south-1b")

	sg, err := azClient.CreateSecurityGroup(context.Background(), &models.CreateSecurityGroupRequest{
		SecurityGroupName: "test-sg-az",
	})
	if err != nil {
		t.Fatalf("CreateSecurityGroup() unexpected error: %v", err)
	}

	if receivedAZ != "south-1b" {
		t.Errorf("expected ce-availability-zone header = %q, got %q", "south-1b", receivedAZ)
	}
	if sg.AZName != "south-1b" {
		t.Errorf("CreateSecurityGroup() AZName = %v, want south-1b", sg.AZName)
	}
}

func TestGetSecurityGroup(t *testing.T) {
	mockServer := testutil.NewMockServer()
	defer mockServer.Close()

	baseURL := strings.TrimSuffix(mockServer.URL, "/")
	client, _ := NewClient(baseURL, "test-api-key", "test-api-secret", "south-1", "test-org", "test-project", "")

	tests := []struct {
		name     string
		uuid     string
		wantErr  bool
		wantName string
		wantID   int
	}{
		{
			name:     "successful security group retrieval",
			uuid:     "sg-uuid-1234",
			wantErr:  false,
			wantName: "test-sg",
			wantID:   1,
		},
		{
			name:    "security group not found",
			uuid:    "sg-uuid-999",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.uuid == "sg-uuid-999" {
				mockServer.SetErrorResponse("GET", "/api/v2.1/networks/domain/test-org/project/test-project/networks/security-groups/sg-uuid-999/", 404, "Not found")
			}

			sg, err := client.GetSecurityGroup(context.Background(), tt.uuid)

			if (err != nil) != tt.wantErr {
				t.Errorf("GetSecurityGroup() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if sg == nil {
					t.Error("GetSecurityGroup() returned nil")
					return
				}
				if sg.SecurityGroupName != tt.wantName {
					t.Errorf("GetSecurityGroup() name = %v, want %v", sg.SecurityGroupName, tt.wantName)
				}
				if sg.ID != tt.wantID {
					t.Errorf("GetSecurityGroup() ID = %v, want %v", sg.ID, tt.wantID)
				}
				if len(sg.Rules) == 0 {
					t.Error("GetSecurityGroup() returned no rules")
				}
			}
		})
	}
}

func TestDeleteSecurityGroup(t *testing.T) {
	mockServer := testutil.NewMockServer()
	defer mockServer.Close()

	baseURL := strings.TrimSuffix(mockServer.URL, "/")
	client, _ := NewClient(baseURL, "test-api-key", "test-api-secret", "south-1", "test-org", "test-project", "")

	tests := []struct {
		name    string
		uuid    string
		wantErr bool
	}{
		{
			name:    "successful security group deletion",
			uuid:    "sg-uuid-1234",
			wantErr: false,
		},
		{
			name:    "delete nonexistent security group",
			uuid:    "sg-uuid-999",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.uuid == "sg-uuid-999" {
				mockServer.SetErrorResponse("DELETE", "/api/v2.1/networks/domain/test-org/project/test-project/networks/security-groups/sg-uuid-999/", 404, "Not found")
			}

			err := client.DeleteSecurityGroup(context.Background(), tt.uuid)

			if (err != nil) != tt.wantErr {
				t.Errorf("DeleteSecurityGroup() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestListSecurityGroupsDetailed(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(ms *testutil.MockServer)
		wantCount int
		wantErr   bool
	}{
		{
			name:      "successful list all",
			wantCount: 2,
		},
		{
			name: "empty list",
			setup: func(ms *testutil.MockServer) {
				ms.AddHandler("GET", "/api/v2.1/networks/domain/test-org/project/test-project/networks/security-groups/", func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					json.NewEncoder(w).Encode([]models.SecurityGroupDetail{})
				})
			},
			wantCount: 0,
		},
		{
			name: "server error",
			setup: func(ms *testutil.MockServer) {
				ms.SetErrorResponse("GET", "/api/v2.1/networks/domain/test-org/project/test-project/networks/security-groups/", 500, "Internal server error")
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

			sgs, err := client.ListSecurityGroupsDetailed(context.Background())

			if (err != nil) != tt.wantErr {
				t.Errorf("ListSecurityGroupsDetailed() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if len(sgs) != tt.wantCount {
					t.Errorf("ListSecurityGroupsDetailed() count = %d, want %d", len(sgs), tt.wantCount)
				}
				if tt.wantCount == 2 {
					if sgs[0].SecurityGroupName != "test-sg" {
						t.Errorf("ListSecurityGroupsDetailed() first name = %v, want test-sg", sgs[0].SecurityGroupName)
					}
					if sgs[1].ID != 2 {
						t.Errorf("ListSecurityGroupsDetailed() second ID = %v, want 2", sgs[1].ID)
					}
				}
			}
		})
	}
}

func TestCreateSecurityGroupRule(t *testing.T) {
	mockServer := testutil.NewMockServer()
	defer mockServer.Close()

	baseURL := strings.TrimSuffix(mockServer.URL, "/")
	client, _ := NewClient(baseURL, "test-api-key", "test-api-secret", "south-1", "test-org", "test-project", "")

	tests := []struct {
		name    string
		sgUUID  string
		request *models.CreateSecurityGroupRuleRequest
		wantErr bool
	}{
		{
			name:   "successful rule creation",
			sgUUID: "sg-uuid-1234",
			request: &models.CreateSecurityGroupRuleRequest{
				Direction:      "ingress",
				Protocol:       "tcp",
				PortRangeMin:   "22",
				PortRangeMax:   "22",
				RemoteIPPrefix: "0.0.0.0/0",
				Ethertype:      "IPv4",
				Description:    "Allow SSH",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule, err := client.CreateSecurityGroupRule(context.Background(), tt.sgUUID, tt.request)

			if (err != nil) != tt.wantErr {
				t.Errorf("CreateSecurityGroupRule() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if rule == nil {
					t.Error("CreateSecurityGroupRule() returned nil")
					return
				}
				if rule.ID == 0 {
					t.Error("CreateSecurityGroupRule() returned zero ID")
				}
				if rule.Direction != "ingress" {
					t.Errorf("CreateSecurityGroupRule() direction = %v, want ingress", rule.Direction)
				}
				if rule.Protocol != "tcp" {
					t.Errorf("CreateSecurityGroupRule() protocol = %v, want tcp", rule.Protocol)
				}
			}
		})
	}
}

func TestGetSecurityGroupRule(t *testing.T) {
	mockServer := testutil.NewMockServer()
	defer mockServer.Close()

	baseURL := strings.TrimSuffix(mockServer.URL, "/")
	client, _ := NewClient(baseURL, "test-api-key", "test-api-secret", "south-1", "test-org", "test-project", "")

	tests := []struct {
		name     string
		sgUUID   string
		ruleUUID string
		wantErr  bool
		wantID   int
	}{
		{
			name:     "successful rule retrieval",
			sgUUID:   "sg-uuid-1234",
			ruleUUID: "rule-uuid-1",
			wantErr:  false,
			wantID:   10,
		},
		{
			name:     "rule not found",
			sgUUID:   "sg-uuid-1234",
			ruleUUID: "rule-uuid-999",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule, err := client.GetSecurityGroupRule(context.Background(), tt.sgUUID, tt.ruleUUID)

			if (err != nil) != tt.wantErr {
				t.Errorf("GetSecurityGroupRule() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if rule == nil {
					t.Error("GetSecurityGroupRule() returned nil")
					return
				}
				if rule.ID != tt.wantID {
					t.Errorf("GetSecurityGroupRule() ID = %v, want %v", rule.ID, tt.wantID)
				}
				if rule.Direction != "ingress" {
					t.Errorf("GetSecurityGroupRule() direction = %v, want ingress", rule.Direction)
				}
			}
		})
	}
}

func TestDeleteSecurityGroupRule(t *testing.T) {
	mockServer := testutil.NewMockServer()
	defer mockServer.Close()

	baseURL := strings.TrimSuffix(mockServer.URL, "/")
	client, _ := NewClient(baseURL, "test-api-key", "test-api-secret", "south-1", "test-org", "test-project", "")

	tests := []struct {
		name     string
		sgUUID   string
		ruleUUID string
		wantErr  bool
	}{
		{
			name:     "successful rule deletion",
			sgUUID:   "sg-uuid-1234",
			ruleUUID: "rule-uuid-1",
			wantErr:  false,
		},
		{
			name:     "delete nonexistent rule",
			sgUUID:   "sg-uuid-1234",
			ruleUUID: "rule-uuid-999",
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.ruleUUID == "rule-uuid-999" {
				mockServer.SetErrorResponse("DELETE", "/api/v2.1/networks/domain/test-org/project/test-project/networks/security-groups/sg-uuid-1234/security-group-rules/rule-uuid-999/", 404, "Not found")
			}

			err := client.DeleteSecurityGroupRule(context.Background(), tt.sgUUID, tt.ruleUUID)

			if (err != nil) != tt.wantErr {
				t.Errorf("DeleteSecurityGroupRule() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestListSecurityGroupRules(t *testing.T) {
	tests := []struct {
		name      string
		sgUUID    string
		setup     func(ms *testutil.MockServer)
		wantCount int
		wantErr   bool
	}{
		{
			name:      "successful list all rules",
			sgUUID:    "sg-uuid-1234",
			wantCount: 2,
		},
		{
			name:   "empty list",
			sgUUID: "sg-uuid-1234",
			setup: func(ms *testutil.MockServer) {
				ms.AddHandler("GET", "/api/v2.1/networks/domain/test-org/project/test-project/networks/security-groups/sg-uuid-1234/", func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					json.NewEncoder(w).Encode(models.SecurityGroupDetail{ID: 1, UUID: "sg-uuid-1234", Rules: []models.SecurityGroupRuleDetail{}})
				})
			},
			wantCount: 0,
		},
		{
			name:   "server error",
			sgUUID: "sg-uuid-1234",
			setup: func(ms *testutil.MockServer) {
				ms.SetErrorResponse("GET", "/api/v2.1/networks/domain/test-org/project/test-project/networks/security-groups/sg-uuid-1234/", 500, "Internal server error")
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

			rules, err := client.ListSecurityGroupRules(context.Background(), tt.sgUUID)

			if (err != nil) != tt.wantErr {
				t.Errorf("ListSecurityGroupRules() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if len(rules) != tt.wantCount {
					t.Errorf("ListSecurityGroupRules() count = %d, want %d", len(rules), tt.wantCount)
				}
				if tt.wantCount == 2 {
					if rules[0].Direction != "ingress" {
						t.Errorf("ListSecurityGroupRules() first direction = %v, want ingress", rules[0].Direction)
					}
					if rules[1].Direction != "egress" {
						t.Errorf("ListSecurityGroupRules() second direction = %v, want egress", rules[1].Direction)
					}
				}
			}
		})
	}
}

func TestGetSecurityGroupRuleLiveAPIKey(t *testing.T) {
	mockServer := testutil.NewMockServer()
	defer mockServer.Close()

	mockServer.AddHandler("GET", "/api/v2.1/networks/domain/test-org/project/test-project/networks/security-groups/sg-uuid-live/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id": 99,
			"uuid": "sg-uuid-live",
			"security_group_name": "live-sg",
			"status": "Active",
			"security_group_rule_security_group": [
				{
					"id": 500,
					"uuid": "rule-uuid-live",
					"direction": "ingress",
					"protocol": "tcp",
					"port_range_min": "443",
					"port_range_max": "443",
					"remote_ip_prefix": "10.0.0.0/8",
					"ethertype": "IPv4",
					"status": "Active"
				}
			]
		}`))
	})

	baseURL := strings.TrimSuffix(mockServer.URL, "/")
	c, _ := NewClient(baseURL, "test-api-key", "test-api-secret", "south-1", "test-org", "test-project", "")

	rule, err := c.GetSecurityGroupRule(context.Background(), "sg-uuid-live", "rule-uuid-live")
	if err != nil {
		t.Fatalf("GetSecurityGroupRule() error = %v", err)
	}
	if rule.ID != 500 || rule.UUID != "rule-uuid-live" {
		t.Fatalf("unexpected rule: %+v", rule)
	}
}

func TestCreateSecurityGroupRuleMatchesAttributes(t *testing.T) {
	mockServer := testutil.NewMockServer()
	defer mockServer.Close()

	mockServer.AddHandler("POST", "/api/v2.1/networks/domain/test-org/project/test-project/networks/security-groups/sg-uuid-1234/bulk-security-group-rules/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]models.SecurityGroupRuleDetail{
			{ID: 100, UUID: "rule-ssh", Direction: "ingress", Protocol: "tcp", PortRangeMin: "22", PortRangeMax: "22", RemoteIPPrefix: "10.0.0.0/8", Ethertype: "IPv4", Status: "Active"},
			{ID: 101, UUID: "rule-https", Direction: "ingress", Protocol: "tcp", PortRangeMin: "443", PortRangeMax: "443", RemoteIPPrefix: "0.0.0.0/0", Ethertype: "IPv4", Status: "Active"},
		})
	})

	baseURL := strings.TrimSuffix(mockServer.URL, "/")
	c, _ := NewClient(baseURL, "test-api-key", "test-api-secret", "south-1", "test-org", "test-project", "")

	rule, err := c.CreateSecurityGroupRule(context.Background(), "sg-uuid-1234", &models.CreateSecurityGroupRuleRequest{
		Direction:      "ingress",
		Protocol:       "tcp",
		PortRangeMin:   "22",
		PortRangeMax:   "22",
		RemoteIPPrefix: "10.0.0.0/8",
		Ethertype:      "IPv4",
	})
	if err != nil {
		t.Fatalf("CreateSecurityGroupRule() error = %v", err)
	}
	if rule.UUID != "rule-ssh" || rule.ID != 100 {
		t.Fatalf("got rule ID=%d UUID=%q, want ID=100 UUID=rule-ssh", rule.ID, rule.UUID)
	}
}
