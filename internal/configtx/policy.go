package configtx

import (
	"sort"

	"github.com/gca-research-group/fabric-network-orchestrator/internal/spec"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/yaml"
)

func policiesNode(policies spec.Policies) *yaml.Node {
	names := make([]string, 0, len(policies))
	for name := range policies {
		names = append(names, name)
	}
	sort.Strings(names)
	var nodes []*yaml.Node
	for _, name := range names {
		policy := policies[name]
		nodes = append(nodes, yaml.ScalarNode(name), yaml.MappingNode(
			yaml.ScalarNode(TypeKey), yaml.ScalarNode(string(policy.Type)),
			yaml.ScalarNode(RuleKey), yaml.ScalarNode(policy.Rule).WithDoubleQuotedStyle(),
		))
	}
	return yaml.MappingNode(nodes...)
}
