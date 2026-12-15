package configtx

import (
	"fmt"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/spec"

	"github.com/gca-research-group/fabric-network-orchestrator/internal/config"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/network"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/yaml"
)

type OrganizationNode struct {
	*yaml.Node
}

func NewApplicationOrganization(name string, domain string, mspID string, ordererAddresses []string, capabilities config.Capabilities) *OrganizationNode {
	nodes := []*yaml.Node{
		yaml.ScalarNode(NameKey),
		yaml.ScalarNode(name),
		yaml.ScalarNode(IDKey),
		yaml.ScalarNode(mspID),
		yaml.ScalarNode(MSPDirKey),
		yaml.ScalarNode(fmt.Sprintf(network.PEER_MSP_DIR, domain)),
	}

	return &OrganizationNode{yaml.MappingNode(nodes...).WithAnchor(name).WithTag("!!map")}
}

func NewOrdererOrganization(name string, domain string, mspID string, ordererAddresses []string) *OrganizationNode {
	ordererEndpoints := []*yaml.Node{}

	for _, address := range ordererAddresses {
		ordererEndpoints = append(ordererEndpoints, yaml.ScalarNode(address))
	}

	node := yaml.MappingNode(
		yaml.ScalarNode(NameKey),
		yaml.ScalarNode(name),
		yaml.ScalarNode(IDKey),
		yaml.ScalarNode(mspID),
		yaml.ScalarNode(MSPDirKey),
		yaml.ScalarNode(fmt.Sprintf(network.ORDERER_MSP_DIR, domain)),
		yaml.ScalarNode("OrdererEndpoints"),
		yaml.SequenceNode(ordererEndpoints...),
	).WithAnchor(name).WithTag("!!map")

	return &OrganizationNode{node}
}

func (on *OrganizationNode) WithAnchorPeer(host string, port int) *OrganizationNode {
	if host == "" {
		return on
	}

	peer := on.GetOrCreateValue(AnchorPeersKey, yaml.SequenceNode())

	entry, _ := yaml.MappingNode(
		yaml.ScalarNode(HostKey),
		yaml.ScalarNode(host),
		yaml.ScalarNode(PortKey),
		yaml.ScalarNode(fmt.Sprint(port)),
	).MarshalYAML()

	peer.Content = append(peer.Content, entry)

	return on
}

func (on *OrganizationNode) WithPolicies(policies spec.Policies) *OrganizationNode {
	on.GetOrCreateValue(PoliciesKey, policiesNode(policies))
	return on
}

func (on OrganizationNode) Build() *yaml.Node {
	return on.Node
}
