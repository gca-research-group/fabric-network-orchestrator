package configtx

import "github.com/gca-research-group/fabric-network-orchestrator/internal/yaml"

type ChannelNode struct {
	*yaml.Node
}

func NewChannel() *ChannelNode {
	return &ChannelNode{yaml.MappingNode()}
}

func (on *ChannelNode) WithCapabilities(node *yaml.Node) *ChannelNode {
	on.GetOrCreateValue(CapabilitiesKey,
		yaml.MappingNode(
			yaml.ScalarNode("<<"),
			yaml.AliasNode(ChannelCapabilitiesKey, node),
		),
	)

	return on
}
