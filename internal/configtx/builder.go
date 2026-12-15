package configtx

import (
	"fmt"

	"github.com/gca-research-group/fabric-network-orchestrator/internal/config"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/membership"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/yaml"
)

type Builder struct {
	config *config.Config

	ordererOrgs      []*yaml.Node
	appOrgs          []*yaml.Node
	ordererAliases   []*yaml.Node
	appAliases       map[string]*yaml.Node
	ordererAddresses []string
}

func NewBuilder(config *config.Config) *Builder {
	return &Builder{config: config, appAliases: make(map[string]*yaml.Node)}
}

func (c *Builder) BuildOrganizations() {
	for _, organization := range membership.OrdererOrganizations(*c.config) {
		ordererAddresses := []string{}
		for _, orderer := range organization.Orderers {
			ordererAddresses = append(ordererAddresses, fmt.Sprintf("%s.%s:%d", orderer.Subdomain, organization.Domain, orderer.Port))
		}

		organizationName := fmt.Sprintf("%sOrderer", organization.Name)
		mspID := membership.OrdererMSPID(organization)
		org := NewOrdererOrganization(organizationName, organization.Domain, mspID, ordererAddresses).
			WithPolicies(organization.Policies.Orderer)

		c.ordererOrgs = append(c.ordererOrgs, org.Build())
		c.ordererAliases = append(c.ordererAliases, yaml.AliasNode(organizationName, org.Build()))

		c.ordererAddresses = append(c.ordererAddresses, ordererAddresses...)
	}

	for _, organization := range c.config.Organizations {
		mspID := membership.ApplicationMSPID(organization)

		var anchorPeerHost string
		var anchorPeerPort int

		for _, peer := range organization.Peers {
			if peer.IsAnchor {
				anchorPeerHost = fmt.Sprintf("%s.%s", peer.Subdomain, organization.Domain)
				anchorPeerPort = peer.Port
			}
		}

		org := NewApplicationOrganization(organization.Name, organization.Domain, mspID, c.ordererAddresses, c.config.Capabilities).
			WithAnchorPeer(anchorPeerHost, anchorPeerPort).
			WithPolicies(organization.Policies.Application)

		c.appOrgs = append(c.appOrgs, org.Build())
		c.appAliases[organization.Name] = yaml.AliasNode(organization.Name, org.Build())
	}
}

func (c *Builder) Build() (*yaml.Node, error) {
	c.BuildOrganizations()

	appCapLabel, appCapVal := NewApplicationCapability(c.config.Capabilities.Application)
	ordCapLabel, ordCapVal := NewOrdererCapability(c.config.Capabilities.Orderer)
	chCapLabel, chCapVal := NewChannelCapability(c.config.Capabilities.Channel)

	var appAliases []*yaml.Node

	for _, organization := range c.config.Organizations {
		appAliases = append(appAliases, c.appAliases[organization.Name])
	}

	application := NewApplication().
		WithCapabilities(appCapVal).
		WithOrganizations(appAliases).
		WithAnchor(ApplicationDefaultsKey)

	channel := NewChannel().
		WithCapabilities(chCapVal).
		WithAnchor(ChannelDefaultsKey)

	profiles := []*yaml.Node{}

	orderer := NewOrderer(c.config.Capabilities).
		WithAddresses(c.ordererAddresses, c.config.Capabilities).
		WithCapabilities(ordCapVal).
		WithOrganizations(c.ordererAliases)

	for _, profile := range c.config.Profiles {
		var appAliases []*yaml.Node
		for _, organization := range membership.ApplicationOrganizations(*c.config, profile) {
			appAliases = append(appAliases, c.appAliases[organization.Name])
		}

		currentProfile := NewProfile(profile, c.config.Organizations, orderer, application, channel, appAliases, appCapVal).Build()

		for _, node := range currentProfile.Content {
			profiles = append(profiles, (*yaml.Node)(node))
		}
	}

	nodes := []*yaml.Node{
		yaml.ScalarNode(CapabilitiesKey), yaml.MappingNode(appCapLabel, appCapVal, ordCapLabel, ordCapVal, chCapLabel, chCapVal),
		yaml.ScalarNode(OrganizationsKey), yaml.SequenceNode(append(c.ordererOrgs, c.appOrgs...)...),
		yaml.ScalarNode(OrdererKey), orderer.WithAnchor(OrdererDefaultsKey),
		yaml.ScalarNode(ApplicationKey), application,
		yaml.ScalarNode(ChannelKey), channel,
		yaml.ScalarNode(ProfilesKey), yaml.MappingNode(profiles...),
	}

	return yaml.MappingNode(
		nodes...,
	), nil
}
