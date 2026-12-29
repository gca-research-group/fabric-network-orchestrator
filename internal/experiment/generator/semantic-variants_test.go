package generator

import (
	"github.com/gca-research-group/fabric-network-orchestrator/internal/experiment/testutil"
	"testing"

	"github.com/gca-research-group/fabric-network-orchestrator/internal/config"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/spec"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/validate"
)

// These positions are persisted in scenario manifests; moving declarations must not change them.
func TestMutationOperatorIndicesRemainStable(t *testing.T) {
	expected := map[validate.RuleID][]string{
		validate.RuleNetworkNameInvalid:              {"", "invalid initial character", "empty network name", "whitespace-only value"},
		validate.RuleDomainInvalid:                   {"", "single label", "label starts with hyphen", "label ends with hyphen", "empty label", "label exceeds 63 characters", "empty domain", "whitespace-only value"},
		validate.RuleCertificateAuthorityPortInvalid: {"", "above TCP upper bound"},
		validate.RulePeerPortInvalid:                 {"", "above TCP upper bound"},
		validate.RuleOrdererPortInvalid:              {"", "above TCP upper bound"},
		validate.RulePeerInternalPortInvalid:         {"", "negative internal port"},
		validate.RuleOrdererInternalPortInvalid:      {"", "negative internal port"},
		validate.RuleOutputDirectoryNameInvalid:      {"", "", "", "", "", "separators without a directory name"},
		validate.RuleExposedPortConflict:             {"", "CA to CA across organizations", "CA to peer across organizations", "CA to orderer", "peer to orderer", "two orderers", "CA to peer within organization"},
		validate.RulePolicyNameInvalid:               {"", "empty policy name", "reserved dot name", "reserved parent name", "name exceeds 249 characters", "whitespace-only policy name"},
		validate.RulePolicyRuleInvalid:               {"", "", "unknown signature gate", "invalid principal role", "negative threshold", "missing operand", "extra operand", "repeated separator", "invalid subordinate name", "whitespace-only policy rule", "empty policy rule"},
		validate.RulePolicyMSPOutOfScope:             {"", "MSP belongs to the other membership role", "MSP belongs to the other membership role", "network organization excluded from profile"},
		validate.RulePolicySubPolicyUndefined:        {"", "policy exists in grandchild only"},
		validate.RuleBFTOrderersInsufficient:         {"", "zero orderers even with zero fault tolerance", "three orderers fall one short for f=1"},
	}
	for rule, descriptions := range expected {
		for index, description := range descriptions {
			operator, found := FindMutationOperator(ScenarioMutation{Rule: rule, OperatorIndex: index})
			if !found || operator.Index != index || operator.Description != description {
				t.Fatalf("operator %s/%d changed: expected %q, got %q (found=%t)", rule, index, description, operator.Description, found)
			}
		}
		if _, found := FindMutationOperator(ScenarioMutation{Rule: rule, OperatorIndex: len(descriptions)}); found {
			t.Fatalf("unexpected additional operator for %s", rule)
		}
	}
}

func TestVariantIncompatibilitiesAreSymmetricAndSelective(t *testing.T) {
	zeroOrderers := bftOrderersInsufficientOperators[1]
	ordererVersion := ordererVersionInvalidOperators[0]
	regularBFT := bftOrderersInsufficientOperators[0]
	for _, reversed := range []bool{false, true} {
		first, second := zeroOrderers, ordererVersion
		if reversed {
			first, second = second, first
		}
		if !conflictsWithCurrent(first, []MutationOperator{second}, incompatibilities) {
			t.Fatal("zero-orderer variant must exclude erased orderer violations in either order")
		}
	}
	if conflictsWithCurrent(regularBFT, []MutationOperator{ordererVersion}, incompatibilities) {
		t.Fatal("ordinary insufficient-BFT mutation should still combine with orderer version mutation")
	}
	groups := [][]MutationOperator{{regularBFT, zeroOrderers}, {ordererVersion}}
	count, err := countCombinations(groups, 2, incompatibilities)
	if err != nil || count != 1 {
		t.Fatalf("expected only compatible variant combination, got %d: %v", count, err)
	}
}

func TestBFTBoundaryVariantAcceptsFourthOrderer(t *testing.T) {
	testutil.ChaincodeDirectories(t)
	node := seedNode(t)
	bftOrderersInsufficientOperators[2].Apply(node.Document())
	assertLoadedRules(t, node, []MutationOperator{{RuleID: validate.RuleBFTOrderersInsufficient}})
	configuration := decodeConfig(t, node)
	config.ApplyDefaults(&configuration)
	org := &configuration.Organizations[0]
	additional := org.Orderers[0]
	additional.Name, additional.Subdomain, additional.ExposePort = "FourthOrderer", "fourthorderer", 0
	org.Orderers = append(org.Orderers, additional)
	if err := validate.Config(configuration); err != nil {
		t.Fatalf("four orderers must satisfy f=1: %v", err)
	}
}

func TestGrandchildVariantAcceptsImmediateChildPolicy(t *testing.T) {
	testutil.ChaincodeDirectories(t)
	node := seedNode(t)
	operator, found := FindMutationOperator(ScenarioMutation{Rule: validate.RulePolicySubPolicyUndefined, OperatorIndex: 1})
	if !found {
		t.Fatal("missing grandchild policy mutation")
	}
	operator.Apply(node.Document())
	assertLoadedRules(t, node, []MutationOperator{{RuleID: validate.RulePolicySubPolicyUndefined}})
	configuration := decodeConfig(t, node)
	config.ApplyDefaults(&configuration)
	configuration.Profiles[0].Policies.Application["GrandchildOnly"] = spec.Policy{Type: spec.Signature, Rule: "OR('Org1MSP.admin')"}
	if err := validate.Config(configuration); err != nil {
		t.Fatalf("policy in immediate child must resolve the channel reference: %v", err)
	}
}
