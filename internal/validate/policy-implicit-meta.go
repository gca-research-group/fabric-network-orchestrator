package validate

import "strings"

func (scope policyScope) validateImplicitMetaPolicy(rule, location string) error {
	parts := strings.Split(rule, " ")
	if len(parts) != 2 || !implicitMetaOperatorValid(parts[0]) || !PolicyNameValid(parts[1]) {
		return PolicyViolation(RulePolicyRuleInvalid, location, "expected ANY, ALL, or MAJORITY followed by a subordinate policy name")
	}
	subPolicyName := parts[1]
	// Partial child presence is valid under Fabric's native evaluation semantics.
	for _, child := range scope.childPolicies {
		if _, exists := child[subPolicyName]; exists {
			return nil
		}
	}
	return PolicyViolation(RulePolicySubPolicyUndefined, location, "subordinate policy "+subPolicyName+" is absent from every child group")
}

func implicitMetaOperatorValid(operator string) bool {
	switch operator {
	case "ANY", "ALL", "MAJORITY":
		return true
	default:
		return false
	}
}
