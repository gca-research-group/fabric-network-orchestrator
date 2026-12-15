package config

import (
	"fmt"

	"github.com/gca-research-group/fabric-network-orchestrator/internal/constants"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/membership"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/policy"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/spec"
)

// Preserve the effective legacy defaults: the former MAJORITYKey constant was ANY.
func setUpPolicyDefaults(configuration *Config) {
	implicit := func(operator, name string) spec.Policy {
		return spec.Policy{Type: spec.ImplicitMeta, Rule: operator + " " + name}
	}
	for i := range configuration.Organizations {
		organization := &configuration.Organizations[i]
		defaults := func(mspID string, application bool) spec.Policies {
			policy := func(role string) spec.Policy {
				return spec.Policy{Type: spec.Signature, Rule: fmt.Sprintf("OR('%s.%s')", mspID, role)}
			}
			result := spec.Policies{"Readers": policy("member"), "Writers": policy("member"), "Admins": policy("admin")}
			if application {
				result["Endorsement"] = policy("peer")
			}
			return result
		}
		organization.Policies.Application = policy.Merge(defaults(membership.ApplicationMSPID(*organization), true), organization.Policies.Application)
		if len(organization.Orderers) > 0 {
			organization.Policies.Orderer = policy.Merge(defaults(membership.OrdererMSPID(*organization), false), organization.Policies.Orderer)
		}
	}
	for i := range configuration.Profiles {
		policies := &configuration.Profiles[i].Policies
		base := func() spec.Policies {
			return spec.Policies{"Readers": implicit("ANY", "Readers"), "Writers": implicit("ANY", "Writers"), "Admins": implicit("ANY", "Admins")}
		}
		policies.Channel = policy.Merge(base(), policies.Channel)
		application := base()
		application["Endorsement"] = implicit("ANY", "Endorsement")
		application["LifecycleEndorsement"] = implicit("ANY", "Endorsement")
		policies.Application = policy.Merge(application, policies.Application)
		orderer := base()
		orderer["BlockValidation"] = implicit("ANY", "Writers")
		policies.Orderer = policy.Merge(orderer, policies.Orderer)
	}
}

// ApplyDefaults prepares programmatically constructed configurations using the same
// ownership boundary as file loading. Call before validation or artifact generation.
func ApplyDefaults(configuration *Config) { setUpDefaultValues(configuration) }

func setUpDefaultValues(config *Config) {
	setUpPolicyDefaults(config)
	for i := range config.Channels {
		for j := range config.Channels[i].Chaincodes {
			chaincode := &config.Channels[i].Chaincodes[j]
			if chaincode.Language.Name == "" {
				chaincode.Language.Name = spec.LanguageGo
			}
		}
	}

	for i := range config.Profiles {
		setUpConsensusDefaults(&config.Profiles[i].Consensus)
	}

	channelCapability, _ := CapabilityMap[config.Capabilities.Channel]
	applicationCapability, _ := CapabilityMap[config.Capabilities.Application]
	ordererCapability, _ := CapabilityMap[config.Capabilities.Orderer]

	hasBootstrapOrganization := false

	for i := range config.Organizations {
		organization := &config.Organizations[i]

		if organization.CertificateAuthority.Version == "" {
			organization.CertificateAuthority.Version = "latest"
		}

		for j := range organization.Orderers {

			orderer := &organization.Orderers[j]

			if orderer.Port == 0 {
				orderer.Port = constants.DEFAULT_ORDERER_PORT
			}

			if orderer.Version == "" {
				if channelCapability > ordererCapability {
					orderer.Version = DefaultVersionByCapability[config.Capabilities.Channel]
				} else {
					orderer.Version = DefaultVersionByCapability[config.Capabilities.Orderer]
				}
			}
		}

		if organization.Bootstrap {
			hasBootstrapOrganization = true
		}

		hasAnchorPeer := false

		for i := range organization.Peers {
			peer := &organization.Peers[i]
			if peer.Port == 0 {
				peer.Port = constants.DEFAULT_PEER_PORT
			}

			if peer.IsAnchor {
				hasAnchorPeer = true
			}

			if peer.Version == "" {
				if channelCapability > applicationCapability {
					peer.Version = DefaultVersionByCapability[config.Capabilities.Channel]
				} else {
					peer.Version = DefaultVersionByCapability[config.Capabilities.Application]
				}
			}
		}

		if !hasAnchorPeer && len(organization.Peers) > 0 {
			organization.Peers[0].IsAnchor = true
		}
	}

	if !hasBootstrapOrganization {
		for i, organization := range config.Organizations {
			if len(organization.Orderers) != 0 {
				config.Organizations[i].Bootstrap = true
				break
			}
		}
	}
}

func setUpConsensusDefaults(consensus *spec.Consensus) {
	if consensus.Type == "" {
		consensus.Type = "etcdraft"
	}
	if consensus.Type == "etcdraft" {
		consensus.BFT = nil
	}
	if consensus.Type == "BFT" {
		options := spec.BFTOptions{}
		if consensus.BFT != nil {
			options = *consensus.BFT
		}
		if options.FaultTolerance == nil {
			faultTolerance := 1
			options.FaultTolerance = &faultTolerance
		}
		consensus.BFT = &options
	}
}
