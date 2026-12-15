package validate_test

import (
	"strings"
	"testing"

	"github.com/gca-research-group/fabric-network-orchestrator/internal/config"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/spec"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/validate"
)

func policyConfig() spec.Config {
	cfg := spec.Config{
		Organizations: []spec.Organization{
			{Name: "Org1", Peers: []spec.Peer{{}}, Orderers: []spec.Orderer{{}}},
			{Name: "Org2", Peers: []spec.Peer{{}}},
			{Name: "Outside", Orderers: []spec.Orderer{{}}},
		},
		Profiles: []spec.Profile{{Name: "Default", Organizations: []string{"Org1", "Org2"}}},
	}
	config.ApplyDefaults(&cfg)
	return cfg
}

func TestSignaturePolicyValidation(t *testing.T) {
	for _, tc := range []struct {
		rule string
		want validate.RuleID
	}{
		{"OR('Org1MSP.admin')", ""},
		{"AND('Org1MSP.peer', OR('Org2MSP.peer', 'Org1MSP.client'))", ""},
		{"OutOf(2, 'Org1MSP.peer', 'Org2MSP.peer')", ""},
		{"OR('Org1MSP.member')", ""},
		// Fabric permits zero and n+1 thresholds; validation does not prove satisfiability.
		{"OutOf(0, 'Org1MSP.peer')", ""},
		{"OutOf(2, 'Org1MSP.peer')", ""},
		{"OutOf(-1, 'Org1MSP.peer')", validate.RulePolicyRuleInvalid},
		{"OutOf(3, 'Org1MSP.peer')", validate.RulePolicyRuleInvalid},
		{"XOR('Org1MSP.peer')", validate.RulePolicyRuleInvalid},
		{"OR('Org1MSP.bogus')", validate.RulePolicyRuleInvalid},
		{"OR('Org1MSP.peer'", validate.RulePolicyRuleInvalid},
		{"OR('MissingMSP.peer')", validate.RulePolicyMSPUndefined},
		{"OR('OutsideMSP.peer')", validate.RulePolicyMSPOutOfScope},
		{"OR('Org1OrdererMSP.admin')", validate.RulePolicyMSPOutOfScope},
	} {
		t.Run(tc.rule, func(t *testing.T) {
			cfg := policyConfig()
			cfg.Profiles[0].Policies.Application["Custom"] = spec.Policy{Type: spec.Signature, Rule: tc.rule}
			err := validate.ValidatePolicies(cfg)
			if tc.want == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), string(tc.want)) {
				t.Fatalf("want %s, got %v", tc.want, err)
			}
		})
	}
}

func TestPolicyScopes(t *testing.T) {
	for _, tc := range []struct {
		scope, rule string
		want        validate.RuleID
	}{
		{"org-app", "OR('Org1MSP.peer')", ""},
		{"org-app", "OR('Org2MSP.peer')", validate.RulePolicyMSPOutOfScope},
		{"org-app", "OR('Org1OrdererMSP.admin')", validate.RulePolicyMSPOutOfScope},
		{"org-orderer", "OR('Org1OrdererMSP.orderer')", ""},
		{"org-orderer", "OR('Org1MSP.admin')", validate.RulePolicyMSPOutOfScope},
		{"profile-orderer", "OR('OutsideOrdererMSP.admin')", ""},
		{"profile-orderer", "OR('Org1MSP.admin')", validate.RulePolicyMSPOutOfScope},
		{"channel", "OR('Org1MSP.admin', 'OutsideOrdererMSP.admin')", ""},
		{"channel", "OR('OutsideMSP.admin')", validate.RulePolicyMSPOutOfScope},
	} {
		t.Run(tc.scope+tc.rule, func(t *testing.T) {
			cfg := policyConfig()
			var policies spec.Policies
			switch tc.scope {
			case "org-app":
				policies = cfg.Organizations[0].Policies.Application
			case "org-orderer":
				policies = cfg.Organizations[0].Policies.Orderer
			case "profile-orderer":
				policies = cfg.Profiles[0].Policies.Orderer
			case "channel":
				policies = cfg.Profiles[0].Policies.Channel
			}
			policies["Custom"] = spec.Policy{Type: spec.Signature, Rule: tc.rule}
			err := validate.ValidatePolicies(cfg)
			if tc.want == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), string(tc.want)) {
				t.Fatalf("want %s, got %v", tc.want, err)
			}
		})
	}
}

func TestImplicitMetaHierarchy(t *testing.T) {
	cfg := policyConfig()
	cfg.Organizations[0].Policies.Application["Joint"] = spec.Policy{Type: spec.Signature, Rule: "OR('Org1MSP.admin')"}
	cfg.Profiles[0].Policies.Application["Custom"] = spec.Policy{Type: spec.ImplicitMeta, Rule: "ALL Joint"}
	if err := validate.ValidatePolicies(cfg); err != nil {
		t.Fatalf("partial child presence must be accepted: %v", err)
	}
	cfg.Profiles[0].Policies.Channel["Custom"] = spec.Policy{Type: spec.ImplicitMeta, Rule: "ANY Joint"}
	if err := validate.ValidatePolicies(cfg); err == nil || !strings.Contains(err.Error(), string(validate.RulePolicySubPolicyUndefined)) {
		t.Fatalf("channel must inspect immediate children: %v", err)
	}
	cfg.Profiles[0].Policies.Channel["Custom"] = spec.Policy{Type: spec.ImplicitMeta, Rule: "ANY Custom"}
	if err := validate.ValidatePolicies(cfg); err != nil {
		t.Fatal(err)
	}
	for _, rule := range []string{"ANY", "QUORUM Readers", "ANY  Readers", "ANY Readers extra"} {
		cfg.Profiles[0].Policies.Channel["Custom"] = spec.Policy{Type: spec.ImplicitMeta, Rule: rule}
		if err := validate.ValidatePolicies(cfg); err == nil || !strings.Contains(err.Error(), string(validate.RulePolicyRuleInvalid)) {
			t.Fatalf("malformed rule %q: %v", rule, err)
		}
	}
}

func TestIndependentStructuralViolations(t *testing.T) {
	cfg := policyConfig()
	cfg.Organizations[0].Policies.Application["Leaf"] = spec.Policy{Type: spec.ImplicitMeta, Rule: "ANY Readers"}
	cfg.Organizations[1].Policies.Orderer = spec.Policies{"Bad": {Type: spec.Signature, Rule: "OR('Org2MSP.admin')"}}
	cfg.Profiles[0].Policies.Application[""] = spec.Policy{}
	cfg.Profiles[0].Policies.Application["Bad/Name"] = spec.Policy{Type: "Unknown", Rule: " "}
	err := validate.ValidatePolicies(cfg)
	for _, id := range []validate.RuleID{validate.RulePolicyNameInvalid, validate.RulePolicyTypeRequired, validate.RulePolicyTypeInvalid, validate.RulePolicyRuleRequired, validate.RulePolicyTypeUnsupported, validate.RuleOrganizationOrdererPoliciesInvalid} {
		if err == nil || !strings.Contains(err.Error(), string(id)) {
			t.Errorf("missing %s: %v", id, err)
		}
	}
	if len(validate.Errors(err)) < 6 {
		t.Fatal("independent errors were lost")
	}
}

func TestPeerlessApplicationMembershipPreserved(t *testing.T) {
	cfg := policyConfig()
	cfg.Organizations[0].Peers = nil
	if err := validate.ValidatePolicies(cfg); err != nil {
		t.Fatal(err)
	}
}

func TestFabricPolicyNames(t *testing.T) {
	for _, name := range []string{"", ".", "..", "Bad/Name", "Bad_Name", " ", strings.Repeat("a", 250)} {
		if validate.PolicyNameValid(name) {
			t.Errorf("accepted invalid name %q", name)
		}
	}
	for _, name := range []string{"Admins", "Joint-Approval.v2", strings.Repeat("a", 249)} {
		if !validate.PolicyNameValid(name) {
			t.Errorf("rejected valid name %q", name)
		}
	}
}
