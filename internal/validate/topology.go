package validate

import (
	"errors"
	"fmt"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/spec"
	"slices"
)

func ProfileRequiresOrderersFn(hasOrderer bool, profileName string) error {
	if !hasOrderer {
		detail := "at least one orderer must be configured"
		if profileName != "" {
			detail = fmt.Sprintf("profile %s must include at least one organization with an orderer", profileName)
		}
		return &ValidationError{
			RuleID: RuleProfileOrderersRequired,
			Rule:   "Profile Requires Orderers",
			Detail: detail,
		}
	}

	return nil
}

func ValidateTopologyFn(configuration spec.Config) error {
	var validationErrors []error
	collect := func(err error) {
		if err != nil {
			validationErrors = append(validationErrors, err)
		}
	}

	organizationNames := make(map[string]struct{})
	organizationDomains := make(map[string]struct{})
	exposedPorts := make(map[int]portOwner)
	bootstrapCount := 0
	hasOrderer := false

	for _, organization := range configuration.Organizations {
		collect(DuplicateOrganizationNameFn(organization, organizationNames))
		collect(DuplicateOrganizationDomainFn(organization, organizationDomains))

		organizationNames[organization.Name] = struct{}{}

		if organization.Bootstrap {
			bootstrapCount++
		}

		if len(organization.Orderers) > 0 {
			hasOrderer = true
		}

		collect(ExposedPortConflictFn(organization.CertificateAuthority.ExposePort, portOwner{ownerType: "Certificate Authority", name: organization.Name}, exposedPorts))

		peerNames := make(map[string]struct{})
		peerSubdomains := make(map[string]struct{})
		for _, peer := range organization.Peers {
			collect(DuplicatePeerNameFn(peer, organization.Name, peerNames))
			collect(DuplicatePeerSubdomainFn(peer, organization.Name, peerSubdomains))
			collect(InvalidPeerVersionFn(peer, organization.Name, configuration.Capabilities.Channel, configuration.Capabilities.Application))
			collect(ExposedPortConflictFn(peer.ExposePort, portOwner{ownerType: "peer", name: peer.Name}, exposedPorts))
		}

		ordererNames := make(map[string]struct{})
		ordererSubdomains := make(map[string]struct{})
		for _, orderer := range organization.Orderers {
			collect(DuplicateOrdererNameFn(orderer, organization.Name, ordererNames))
			collect(DuplicateOrdererSubdomainFn(orderer, organization.Name, ordererSubdomains))
			collect(InvalidOrdererVersionFn(orderer, organization.Name, configuration.Capabilities.Channel, configuration.Capabilities.Orderer))
			collect(ExposedPortConflictFn(orderer.ExposePort, portOwner{ownerType: "orderer", name: orderer.Name}, exposedPorts))
		}
	}

	if len(configuration.Profiles) == 0 {
		collect(ProfileRequiresOrderersFn(hasOrderer, ""))
	}
	collect(MultipleBootstrapOrganizationsFn(bootstrapCount))

	for _, profile := range configuration.Profiles {
		ordererCount := 0
		for _, organization := range configuration.Organizations {
			if slices.Contains(profile.Organizations, organization.Name) {
				ordererCount += len(organization.Orderers)
			}
		}
		collect(ProfileRequiresOrderersFn(ordererCount > 0, profile.Name))
		collect(InvalidConsensusTypeFn(profile))
		collect(InvalidBFTFaultToleranceFn(profile))
		collect(InsufficientBFTOrderersFn(profile, ordererCount))
		collect(UndefinedProfileOrganizationFn(profile, organizationNames))
	}

	return errors.Join(validationErrors...)
}
