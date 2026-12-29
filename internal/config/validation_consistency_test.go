package config_test

import (
	"github.com/gca-research-group/fabric-network-orchestrator/internal/config"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/experiment/seed"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/experiment/testutil"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/spec"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/validate"
	"testing"
)

func TestConsolidatedRulesThroughConfigValidation(t *testing.T) {
	testutil.ChaincodeDirectories(t)
	for _, tc := range []struct {
		name   string
		rule   validate.RuleID
		mutate func(*config.Config)
	}{
		{"network", validate.RuleNetworkNameInvalid, func(c *config.Config) { c.Network = "" }},
		{"domain", validate.RuleDomainInvalid, func(c *config.Config) { c.Organizations[0].Domain = " " }},
		{"channel", validate.RuleChannelNameInvalid, func(c *config.Config) { c.Channels[0].Name = "" }},
		{"policy type", validate.RulePolicyTypeInvalid, func(c *config.Config) {
			c.Organizations[0].Policies.Application["Custom"] = spec.Policy{Rule: "OR('Org1MSP.admin')"}
		}},
		{"policy rule", validate.RulePolicyRuleInvalid, func(c *config.Config) {
			c.Organizations[0].Policies.Application["Custom"] = spec.Policy{Type: spec.Signature, Rule: " "}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, err := config.LoadConfigFromYAML([]byte(seed.YAML))
			if err != nil {
				t.Fatal(err)
			}
			tc.mutate(c)
			violations := validate.Errors(config.ValidateConfig(*c))
			if len(violations) != 1 || violations[0].RuleID != tc.rule {
				t.Fatalf("want only %s, got %v", tc.rule, violations)
			}
		})
	}
}
