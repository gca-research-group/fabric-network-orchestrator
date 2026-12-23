package generator

import (
	"github.com/gca-research-group/fabric-network-orchestrator/internal/validate"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/yaml"
	"strings"
)

// Separate keys keep policy mutations independent when replayed together.
func policyOperator(rule validate.RuleID, owner func(*yaml.Node) *yaml.Node, scope, name, policyType, expression string) MutationOperator {
	return MutationOperator{RuleID: rule, Apply: func(node *yaml.Node) {
		policies := owner(node).GetOrCreateValue("policies", yaml.MappingNode()).GetOrCreateValue(scope, yaml.MappingNode())
		policy := policies.GetOrCreateValue(name, yaml.MappingNode())
		// An untagged empty key is YAML null and disappears during map decoding.
		for index := 0; index < len(policies.Content); index += 2 {
			if policies.Content[index].Value == name {
				(*yaml.Node)(policies.Content[index]).SetScalar(name, yaml.StringType)
			}
		}
		policy.GetOrCreateValue("type", yaml.ScalarNode("")).SetScalar(policyType, yaml.StringType)
		policy.GetOrCreateValue("rule", yaml.ScalarNode("")).SetScalar(expression, yaml.StringType)
	}}
}

func policyOrganization(node *yaml.Node) *yaml.Node { return organization(node, "Org1") }
func policyProfile(node *yaml.Node) *yaml.Node      { return profile(node, "DefaultProfile") }
func nonOrderingOrganization(node *yaml.Node) *yaml.Node {
	org := organization(node, "Org2")
	org.GetOrCreateValue("orderers", yaml.SequenceNode()).Content = nil
	return org
}

var policyOperators = [][]MutationOperator{
	{policyOperator(validate.RulePolicyNameInvalid, policyOrganization, "application", "Bad/Name", "Signature", "OR('Org1MSP.admin')"),
		policyNameVariant("empty policy name", ""),
		policyNameVariant("reserved dot name", "."),
		policyNameVariant("reserved parent name", ".."),
		policyNameVariant("name exceeds 249 characters", strings.Repeat("a", 250)),
		policyNameVariant("whitespace-only policy name", " "),
	},

	{policyOperator(validate.RulePolicyTypeInvalid, policyOrganization, "application", "InvalidType", "Unknown", "OR('Org1MSP.admin')"),
		namedPolicyVariant(validate.RulePolicyTypeInvalid, "empty policy type", policyOrganization, "application", "MissingType", "", "OR('Org1MSP.admin')"),
		namedPolicyVariant(validate.RulePolicyTypeInvalid, "whitespace-only policy type", policyOrganization, "application", "MissingType", " ", "OR('Org1MSP.admin')"),
	},
	{policyOperator(validate.RulePolicyTypeUnsupported, policyOrganization, "application", "UnsupportedType", "ImplicitMeta", "ANY Readers")},

	{
		policyOperator(validate.RulePolicyRuleInvalid, policyOrganization, "application", "InvalidRule", "Signature", "OR('Org1MSP.admin'"),
		policyOperator(validate.RulePolicyRuleInvalid, policyProfile, "channel", "InvalidRule", "ImplicitMeta", "QUORUM Readers"),
		signatureVariant("unknown signature gate", "XOR('Org1MSP.peer')"),
		signatureVariant("invalid principal role", "OR('Org1MSP.bogus')"),
		signatureVariant("negative threshold", "OutOf(-1, 'Org1MSP.peer')"),
		implicitMetaVariant("missing operand", "ANY"),
		implicitMetaVariant("extra operand", "ANY Readers extra"),
		implicitMetaVariant("repeated separator", "ANY  Readers"),
		implicitMetaVariant("invalid subordinate name", "ANY Bad/Name"),
		namedPolicyVariant(validate.RulePolicyRuleInvalid, "whitespace-only policy rule", policyOrganization, "application", "MissingRule", "Signature", " "),
		namedPolicyVariant(validate.RulePolicyRuleInvalid, "empty policy rule", policyOrganization, "application", "MissingRule", "Signature", ""),
	},
	{policyOperator(validate.RulePolicyMSPUndefined, policyOrganization, "application", "UndefinedMSP", "Signature", "OR('MissingMSP.admin')")},
	{policyOperator(validate.RulePolicyMSPOutOfScope, policyOrganization, "application", "OutsideMSP", "Signature", "OR('Org2MSP.admin')"),
		crossMembershipVariant("application", "OR('Org1OrdererMSP.admin')"),
		crossMembershipVariant("orderer", "OR('Org1MSP.admin')"),
		{RuleID: validate.RulePolicyMSPOutOfScope, Description: "network organization excluded from profile", Apply: func(node *yaml.Node) {
			profile(node, "DefaultProfile").GetValue("organizations").Content[2].Value = "Org1"
			policyOperator(validate.RulePolicyMSPOutOfScope, policyProfile, "application", "OutsideMSP", "Signature", "OR('Org3MSP.admin')").Apply(node)
		}},
	},
	{policyOperator(validate.RulePolicySubPolicyUndefined, policyProfile, "channel", "MissingChild", "ImplicitMeta", "ANY MissingSubPolicy"),
		{RuleID: validate.RulePolicySubPolicyUndefined, Description: "policy exists in grandchild only", Apply: func(node *yaml.Node) {
			policyOperator(validate.RulePolicySubPolicyUndefined, policyOrganization, "application", "GrandchildOnly", "Signature", "OR('Org1MSP.admin')").Apply(node)
			policyOperator(validate.RulePolicySubPolicyUndefined, policyProfile, "channel", "MissingChild", "ImplicitMeta", "ANY GrandchildOnly").Apply(node)
		}},
	},
	{policyOperator(validate.RuleOrganizationOrdererPoliciesInvalid, nonOrderingOrganization, "orderer", "NoOrderingMembership", "Signature", "OR('Org2OrdererMSP.admin')")},
}

func namedPolicyVariant(rule validate.RuleID, description string, owner func(*yaml.Node) *yaml.Node, scope, name, policyType, expression string) MutationOperator {
	operator := policyOperator(rule, owner, scope, name, policyType, expression)
	operator.Description = description
	return operator
}

func signatureVariant(description, expression string) MutationOperator {
	return namedPolicyVariant(validate.RulePolicyRuleInvalid, description, policyOrganization, "application", "InvalidRule", "Signature", expression)
}

func implicitMetaVariant(description, expression string) MutationOperator {
	return namedPolicyVariant(validate.RulePolicyRuleInvalid, description, policyProfile, "channel", "InvalidRule", "ImplicitMeta", expression)
}

func policyNameVariant(description, name string) MutationOperator {
	return namedPolicyVariant(validate.RulePolicyNameInvalid, description, policyOrganization, "application", name, "Signature", "OR('Org1MSP.admin')")
}

func crossMembershipVariant(scope, expression string) MutationOperator {
	operator := namedPolicyVariant(validate.RulePolicyMSPOutOfScope, "MSP belongs to the other membership role", policyOrganization, scope, "OutsideMSP", "Signature", expression)
	operator.IncompatibleRules = []validate.RuleID{validate.RuleOrganizationNameRequired, validate.RuleProfileOrderersRequired, validate.RuleBFTOrderersInsufficient}
	return operator
}
