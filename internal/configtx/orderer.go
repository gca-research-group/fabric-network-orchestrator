package configtx

import (
	"github.com/gca-research-group/fabric-network-orchestrator/internal/config"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/yaml"
)

type OrdererNode struct {
	*yaml.Node
}

func NewOrderer(capabilities config.Capabilities) *OrdererNode {
	return &OrdererNode{yaml.MappingNode()}
}

func (on *OrdererNode) WithAddresses(addresses []string, capabilities config.Capabilities) *OrdererNode {
	if capabilities.Channel == "V3_0" {
		return on
	}

	var nodes []*yaml.Node

	for _, address := range addresses {
		nodes = append(nodes, yaml.ScalarNode(address))
	}

	on.GetOrCreateValue(AddressesKey, yaml.SequenceNode(nodes...))
	return on
}

func (on *OrdererNode) WithCapabilities(node *yaml.Node) *OrdererNode {
	on.GetOrCreateValue(CapabilitiesKey, yaml.MappingNode(yaml.ScalarNode("<<"), yaml.AliasNode(OrdererCapabilitiesKey, node)))
	return on
}

func (on *OrdererNode) WithOrganizations(nodes []*yaml.Node) *OrdererNode {
	on.GetOrCreateValue(OrganizationsKey, yaml.SequenceNode(nodes...))

	return on
}

func (on *OrdererNode) Build() *yaml.Node {
	return on.Node
}
