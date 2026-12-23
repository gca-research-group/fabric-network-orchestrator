package configtx

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/gca-research-group/fabric-network-orchestrator/internal/config"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/constants"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/membership"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/network"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/yaml"
)

type ProfileNode struct {
	*yaml.Node
}

func NewProfile(
	profile config.Profile,
	organizations []config.Organization,
	orderer *OrdererNode,
	applicationDefaults *yaml.Node,
	channelDefaults *yaml.Node,
	applicationOrganizations []*yaml.Node,
	appCapability *yaml.Node,
) *ProfileNode {
	profileOrganizations := selectProfileOrganizations(profile, organizations)
	ordererSettings := profileOrdererSettings(profile, profileOrganizations, orderer)

	node := yaml.MappingNode(yaml.ScalarNode(profile.Name),
		yaml.MappingNode(
			yaml.ScalarNode("<<"),
			yaml.AliasNode(ChannelDefaultsKey, channelDefaults),
			yaml.ScalarNode(PoliciesKey), policiesNode(profile.Policies.Channel),
			yaml.ScalarNode(OrdererKey),
			yaml.MappingNode(
				ordererSettings...,
			),

			yaml.ScalarNode(ApplicationKey),
			yaml.MappingNode(
				yaml.ScalarNode("<<"),
				yaml.AliasNode(ApplicationDefaultsKey, applicationDefaults),
				yaml.ScalarNode(PoliciesKey), policiesNode(profile.Policies.Application),
				yaml.ScalarNode(OrganizationsKey),
				yaml.SequenceNode(applicationOrganizations...),
				yaml.ScalarNode(CapabilitiesKey),
				yaml.MappingNode(
					yaml.ScalarNode("<<"),
					yaml.AliasNode(ApplicationCapabilitiesKey, appCapability),
				),
			),
		),
	)

	return &ProfileNode{node}
}

func selectProfileOrganizations(profile config.Profile, organizations []config.Organization) []config.Organization {
	var selected []config.Organization
	for _, organization := range organizations {
		if slices.Contains(profile.Organizations, organization.Name) {
			selected = append(selected, organization)
		}
	}
	return selected
}

func profileOrdererSettings(profile config.Profile, organizations []config.Organization, orderer *OrdererNode) []*yaml.Node {
	var addresses []*yaml.Node
	ordererNames := make(map[string]bool)
	for _, organization := range organizations {
		ordererNames[organization.Name+"Orderer"] = true
		for _, node := range organization.Orderers {
			addresses = append(addresses, yaml.ScalarNode(fmt.Sprintf("%s.%s:%d", node.Subdomain, organization.Domain, node.Port)))
		}
	}

	var ordererOrganizations []*yaml.Node
	if aliases := orderer.GetValue(OrganizationsKey); aliases != nil {
		for _, alias := range aliases.Content {
			if ordererNames[alias.Value] {
				ordererOrganizations = append(ordererOrganizations, (*yaml.Node)(alias))
			}
		}
	}

	ordererSettings := []*yaml.Node{
		yaml.ScalarNode(PoliciesKey), policiesNode(profile.Policies.Orderer),
		yaml.ScalarNode("<<"),
		yaml.AliasNode(OrdererDefaultsKey, orderer.WithAnchor(OrdererDefaultsKey)),
		yaml.ScalarNode(OrganizationsKey), yaml.SequenceNode(ordererOrganizations...),
	}
	// Addresses is omitted by the shared orderer settings for channel V3_0.
	if orderer.GetValue(AddressesKey) != nil {
		ordererSettings = append(ordererSettings, yaml.ScalarNode(AddressesKey), yaml.SequenceNode(addresses...))
	}

	if strings.EqualFold(profile.Consensus.Type, etcdraftKey) {
		ordererSettings = append(ordererSettings, yaml.ScalarNode(OrdererTypeKey), yaml.ScalarNode(etcdraftKey))
		ordererSettings = append(ordererSettings, BuildRaft(organizations)...)
	} else {
		ordererSettings = append(ordererSettings, yaml.ScalarNode(OrdererTypeKey), yaml.ScalarNode(BFTKey))
		ordererSettings = append(ordererSettings, BuildSmartBFT(organizations)...)
	}

	return ordererSettings
}

func BuildSmartBFT(organizations []config.Organization) []*yaml.Node {
	var nodes []*yaml.Node

	for _, organization := range organizations {
		for _, orderer := range organization.Orderers {
			mspID := membership.OrdererMSPID(organization)
			nodes = append(nodes,
				yaml.MappingNode(
					yaml.ScalarNode(IDKey),
					yaml.ScalarNode(strconv.Itoa(len(nodes)+1)),
					yaml.ScalarNode(MSPIDKey),
					yaml.ScalarNode(mspID),
					yaml.ScalarNode(HostKey),
					yaml.ScalarNode(fmt.Sprintf("%s.%s", orderer.Subdomain, organization.Domain)),
					yaml.ScalarNode(PortKey),
					yaml.ScalarNode(fmt.Sprint(orderer.Port)),
					yaml.ScalarNode(ClientTLSCertKey),
					yaml.ScalarNode(fmt.Sprintf(network.ORDERER_TLS_SERVER_CRT, organization.Domain, orderer.Subdomain)),
					yaml.ScalarNode(ServerTLSCertKey),
					yaml.ScalarNode(fmt.Sprintf(network.ORDERER_TLS_SERVER_CRT, organization.Domain, orderer.Subdomain)),
					yaml.ScalarNode(IdentityKey),
					yaml.ScalarNode(fmt.Sprintf(network.ORDERER_MSP_SIGNCERT, organization.Domain, orderer.Subdomain)),
				),
			)
		}
	}

	return []*yaml.Node{
		yaml.ScalarNode(ConsenterMappingKey),
		yaml.SequenceNode(nodes...),
		yaml.ScalarNode(SmartBFTKey),
		yaml.MappingNode(
			yaml.ScalarNode(RequestBatchMaxCountKey), yaml.ScalarNode("100"),
			yaml.ScalarNode(RequestBatchMaxIntervalKey), yaml.ScalarNode("50ms"),
			yaml.ScalarNode(RequestForwardTimeoutKey), yaml.ScalarNode("2s"),
			yaml.ScalarNode(RequestComplainTimeoutKey), yaml.ScalarNode("20s"),
			yaml.ScalarNode(RequestAutoRemoveTimeoutKey), yaml.ScalarNode("3m0s"),
			yaml.ScalarNode(ViewChangeResendIntervalKey), yaml.ScalarNode("5s"),
			yaml.ScalarNode(ViewChangeTimeoutKey), yaml.ScalarNode("20s"),
			yaml.ScalarNode(LeaderHeartbeatTimeoutKey), yaml.ScalarNode("1m0s"),
			yaml.ScalarNode(CollectTimeoutKey), yaml.ScalarNode("1s"),
			yaml.ScalarNode(RequestBatchMaxBytesKey), yaml.ScalarNode("10485760"),
			yaml.ScalarNode(IncomingMessageBufferSizeKey), yaml.ScalarNode("200"),
			yaml.ScalarNode(RequestPoolSizeKey), yaml.ScalarNode("100000"),
			yaml.ScalarNode(LeaderHeartbeatCountKey), yaml.ScalarNode("10"),
		),
	}
}

func BuildRaft(organizations []config.Organization) []*yaml.Node {

	var nodes []*yaml.Node

	for _, organization := range organizations {
		for _, orderer := range organization.Orderers {
			nodes = append(nodes,
				yaml.MappingNode(
					yaml.ScalarNode(HostKey),
					yaml.ScalarNode(fmt.Sprintf("%s.%s", orderer.Subdomain, organization.Domain)),
					yaml.ScalarNode(PortKey),
					yaml.ScalarNode(fmt.Sprint(orderer.Port)),
					yaml.ScalarNode(ClientTLSCertKey),
					yaml.ScalarNode(fmt.Sprintf(network.ORDERER_TLS_SERVER_CRT, organization.Domain, orderer.Subdomain)),
					yaml.ScalarNode(ServerTLSCertKey),
					yaml.ScalarNode(fmt.Sprintf(network.ORDERER_TLS_SERVER_CRT, organization.Domain, orderer.Subdomain)),
				),
			)
		}
	}

	return []*yaml.Node{
		yaml.ScalarNode(BatchTimeoutKey), yaml.ScalarNode(constants.DEFAULT_BATCH_TIMEOUT),
		yaml.ScalarNode(BatchSizeKey), yaml.MappingNode(
			yaml.ScalarNode(MaxMessageCountKey), yaml.ScalarNode(constants.DEFAULT_BATCH_SIZE_MAX_MESSAGE_COUNT),
			yaml.ScalarNode(AbsoluteMaxBytesKey), yaml.ScalarNode(constants.DEFAULT_BATCH_SIZE_ABSOLUTE_MAX_BYTES),
			yaml.ScalarNode(PreferredMaxBytesKey), yaml.ScalarNode(constants.DEFAULT_BATCH_SIZE_PREFERRED_MAX_BYTES),
		),
		yaml.ScalarNode(EtcdRaftKey), yaml.MappingNode(yaml.ScalarNode(ConsentersKey), yaml.SequenceNode(nodes...)),
	}
}

func (pn *ProfileNode) Build() *yaml.Node {
	return pn.Node
}
