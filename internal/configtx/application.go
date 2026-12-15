package configtx

import "github.com/gca-research-group/fabric-network-orchestrator/internal/yaml"

type ApplicationNode struct {
	*yaml.Node
}

func NewApplication() *ApplicationNode {
	return &ApplicationNode{yaml.MappingNode()}
}

func (on *ApplicationNode) WithCapabilities(node *yaml.Node) *ApplicationNode {
	on.GetOrCreateValue(CapabilitiesKey,
		yaml.MappingNode(
			yaml.ScalarNode("<<"),
			yaml.AliasNode(ApplicationCapabilitiesKey, node),
		),
	)

	return on
}

func (on *ApplicationNode) WithOrganizations(nodes []*yaml.Node) *ApplicationNode {
	on.GetOrCreateValue(OrganizationsKey, yaml.SequenceNode(nodes...))
	return on
}
