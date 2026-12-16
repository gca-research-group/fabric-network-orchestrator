package validate

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/gca-research-group/fabric-network-orchestrator/internal/membership"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/spec"
)

var policyName = regexp.MustCompile(`^[a-zA-Z0-9.-]+$`)

// PolicyNameValid follows Fabric config map key restrictions.
func PolicyNameValid(name string) bool {
	return len(name) > 0 && len(name) <= 249 && name != "." && name != ".." && policyName.MatchString(name)
}

func PolicyViolation(id RuleID, context, detail string) error {
	return &ValidationError{RuleID: id, Rule: "Invalid Policy Configuration", Detail: context + ": " + detail}
}

// policyScope describes the generated configuration group containing a policy.
// MSP references are limited to this group; ImplicitMeta references its children.
type policyScope struct {
	description   string
	allowedMSPIDs map[string]bool
	childPolicies []spec.Policies
	organization  bool
}

// ValidatePolicies checks effective policies after configuration defaults are applied.
func ValidatePolicies(configuration spec.Config) error {
	networkMSPIDs := collectNetworkMSPIDs(configuration)
	var violations []error
	for _, organization := range configuration.Organizations {
		violations = append(violations, validateOrganizationPolicies(organization, networkMSPIDs)...)
	}
	for _, profile := range configuration.Profiles {
		violations = append(violations, validateProfilePolicies(configuration, profile, networkMSPIDs)...)
	}
	return errors.Join(violations...)
}

func collectNetworkMSPIDs(configuration spec.Config) map[string]bool {
	identifiers := make(map[string]bool)
	for _, organization := range configuration.Organizations {
		identifiers[membership.ApplicationMSPID(organization)] = true
		if len(organization.Orderers) > 0 {
			identifiers[membership.OrdererMSPID(organization)] = true
		}
	}
	return identifiers
}

func validateOrganizationPolicies(organization spec.Organization, networkMSPIDs map[string]bool) []error {
	owner := fmt.Sprintf("organization %q", organization.Name)
	applicationScope := policyScope{
		description:   owner + " application",
		allowedMSPIDs: map[string]bool{membership.ApplicationMSPID(organization): true},
		organization:  true,
	}
	ordererScope := policyScope{
		description:   owner + " orderer",
		allowedMSPIDs: map[string]bool{membership.OrdererMSPID(organization): true},
		organization:  true,
	}
	violations := applicationScope.validatePolicies(organization.Policies.Application, networkMSPIDs)
	if len(organization.Orderers) == 0 && len(organization.Policies.Orderer) > 0 {
		violations = append(violations, PolicyViolation(RuleOrganizationOrdererPoliciesInvalid, ordererScope.description, "policies require an ordering membership"))
		return violations
	}
	return append(violations, ordererScope.validatePolicies(organization.Policies.Orderer, networkMSPIDs)...)
}

func validateProfilePolicies(configuration spec.Config, profile spec.Profile, networkMSPIDs map[string]bool) []error {
	owner := fmt.Sprintf("profile %q", profile.Name)
	applicationScope := policyScope{description: owner + " application", allowedMSPIDs: make(map[string]bool)}
	ordererScope := policyScope{description: owner + " orderer", allowedMSPIDs: make(map[string]bool)}
	channelScope := policyScope{
		description:   owner + " channel",
		allowedMSPIDs: make(map[string]bool),
		// The channel's immediate children are groups, not individual organisations.
		childPolicies: []spec.Policies{profile.Policies.Application, profile.Policies.Orderer},
	}
	for _, organization := range membership.ApplicationOrganizations(configuration, profile) {
		mspID := membership.ApplicationMSPID(organization)
		applicationScope.allowedMSPIDs[mspID] = true
		channelScope.allowedMSPIDs[mspID] = true
		applicationScope.childPolicies = append(applicationScope.childPolicies, organization.Policies.Application)
	}
	for _, organization := range membership.OrdererOrganizations(configuration) {
		mspID := membership.OrdererMSPID(organization)
		ordererScope.allowedMSPIDs[mspID] = true
		channelScope.allowedMSPIDs[mspID] = true
		ordererScope.childPolicies = append(ordererScope.childPolicies, organization.Policies.Orderer)
	}
	var violations []error
	violations = append(violations, applicationScope.validatePolicies(profile.Policies.Application, networkMSPIDs)...)
	violations = append(violations, ordererScope.validatePolicies(profile.Policies.Orderer, networkMSPIDs)...)
	violations = append(violations, channelScope.validatePolicies(profile.Policies.Channel, networkMSPIDs)...)
	return violations
}

func (scope policyScope) validatePolicies(policies spec.Policies, networkMSPIDs map[string]bool) []error {
	names := make([]string, 0, len(policies))
	for name := range policies {
		names = append(names, name)
	}
	sort.Strings(names)

	var violations []error
	for _, name := range names {
		violations = append(violations, scope.validatePolicy(name, policies[name], networkMSPIDs)...)
	}
	return violations
}

func (scope policyScope) validatePolicy(name string, policy spec.Policy, networkMSPIDs map[string]bool) []error {
	location := fmt.Sprintf("%s policy %q", scope.description, name)
	var violations []error
	if !PolicyNameValid(name) {
		violations = append(violations, PolicyViolation(RulePolicyNameInvalid, location, "invalid Fabric policy name"))
	}
	typeError := scope.validatePolicyType(policy.Type, location)
	if typeError != nil {
		violations = append(violations, typeError)
	}
	if strings.TrimSpace(policy.Rule) == "" {
		return append(violations, PolicyViolation(RulePolicyRuleInvalid, location, "rule must be nonblank"))
	}
	// Do not parse a rule until its evaluation mechanism is valid for this scope.
	if typeError != nil {
		return violations
	}

	switch policy.Type {
	case spec.Signature:
		violations = append(violations, scope.validateSignaturePolicy(policy.Rule, location, networkMSPIDs)...)
	case spec.ImplicitMeta:
		if err := scope.validateImplicitMetaPolicy(policy.Rule, location); err != nil {
			violations = append(violations, err)
		}
	}
	return violations
}

func (scope policyScope) validatePolicyType(policyType spec.PolicyType, location string) error {
	switch policyType {
	case "":
		return PolicyViolation(RulePolicyTypeInvalid, location, "type must be Signature or ImplicitMeta")
	case spec.Signature:
		return nil
	case spec.ImplicitMeta:
		if scope.organization {
			return PolicyViolation(RulePolicyTypeUnsupported, location, "organisation policies support only Signature")
		}
		return nil
	default:
		return PolicyViolation(RulePolicyTypeInvalid, location, "unsupported type "+string(policyType))
	}
}
