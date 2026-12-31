package models

import (
	"encoding/json"
	"testing"
)

func TestSecurityGroupDetailUnmarshalRules(t *testing.T) {
	t.Parallel()

	t.Run("live API security_group_rule_security_group key", func(t *testing.T) {
		raw := `{
			"id": 11398,
			"uuid": "72c80a2c-6eb6-4347-874f-f1147665caa2",
			"security_group_name": "app-sg",
			"status": "Active",
			"security_group_rule_security_group": [
				{
					"id": 145358,
					"uuid": "97f0a96c-d67c-4199-ba88-8631a1a0522e",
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
		}`

		var sg SecurityGroupDetail
		if err := json.Unmarshal([]byte(raw), &sg); err != nil {
			t.Fatalf("json.Unmarshal error = %v", err)
		}
		if len(sg.Rules) != 1 {
			t.Fatalf("len(Rules) = %d, want 1", len(sg.Rules))
		}
		if sg.Rules[0].UUID != "97f0a96c-d67c-4199-ba88-8631a1a0522e" || sg.Rules[0].PortRangeMin != "443" {
			t.Fatalf("unexpected rule: %+v", sg.Rules[0])
		}
	})

	t.Run("legacy security_group_rules fallback", func(t *testing.T) {
		raw := `{
			"id": 1,
			"uuid": "sg-uuid-1",
			"security_group_name": "legacy-sg",
			"security_group_rules": [
				{"id": 10, "uuid": "rule-uuid-1", "direction": "egress", "protocol": "tcp"}
			]
		}`

		var sg SecurityGroupDetail
		if err := json.Unmarshal([]byte(raw), &sg); err != nil {
			t.Fatalf("json.Unmarshal error = %v", err)
		}
		if len(sg.Rules) != 1 || sg.Rules[0].UUID != "rule-uuid-1" {
			t.Fatalf("unexpected fallback rules: %+v", sg.Rules)
		}
	})
}
