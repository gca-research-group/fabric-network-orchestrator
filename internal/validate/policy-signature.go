package validate

import (
	"github.com/hyperledger/fabric-protos-go-apiv2/msp"
	"github.com/hyperledger/fabric/common/policydsl"
	"google.golang.org/protobuf/proto"
)

func (scope policyScope) validateSignaturePolicy(rule, location string, networkMSPIDs map[string]bool) []error {
	envelope, err := policydsl.FromString(rule)
	if err != nil {
		return []error{PolicyViolation(RulePolicyRuleInvalid, location, err.Error())}
	}

	var violations []error
	checkedMSPIDs := make(map[string]bool)
	for _, principal := range envelope.Identities {
		role := &msp.MSPRole{}
		if err := proto.Unmarshal(principal.Principal, role); err != nil {
			violations = append(violations, PolicyViolation(RulePolicyRuleInvalid, location, err.Error()))
			continue
		}
		mspID := role.MspIdentifier
		// A principal can appear in several nested gates; report its scope error once.
		if checkedMSPIDs[mspID] {
			continue
		}
		checkedMSPIDs[mspID] = true
		if err := scope.validateMSPReference(mspID, location, networkMSPIDs); err != nil {
			violations = append(violations, err)
		}
	}
	return violations
}

func (scope policyScope) validateMSPReference(mspID, location string, networkMSPIDs map[string]bool) error {
	if !networkMSPIDs[mspID] {
		return PolicyViolation(RulePolicyMSPUndefined, location, "undefined MSP identifier "+mspID)
	}
	if !scope.allowedMSPIDs[mspID] {
		return PolicyViolation(RulePolicyMSPOutOfScope, location, "MSP identifier "+mspID+" is outside this FNO policy scope")
	}
	return nil
}
