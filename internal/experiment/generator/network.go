package generator

import (
	"github.com/gca-research-group/fabric-network-orchestrator/internal/validate"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/yaml"
)

var networkNameInvalidOperators = []MutationOperator{
	{RuleID: validate.RuleNetworkNameInvalid, Apply: func(n *yaml.Node) { n.GetValue("network").SetScalar("bad network", yaml.StringType) }},
	scalarVariant(validate.RuleNetworkNameInvalid, "invalid initial character", "_network", yaml.StringType, func(n *yaml.Node) *yaml.Node { return n.GetValue("network") }),
	{RuleID: validate.RuleNetworkNameInvalid, Description: "empty network name", Apply: func(n *yaml.Node) { n.GetValue("network").SetScalar("", yaml.StringType) }},
	scalarVariant(validate.RuleNetworkNameInvalid, "whitespace-only value", " ", yaml.StringType, func(n *yaml.Node) *yaml.Node { return n.GetValue("network") }),
}

var outputDirectoryOperators = []MutationOperator{
	{
		RuleID: validate.RuleOutputDirectoryNameInvalid,
		Apply: func(node *yaml.Node) {
			output := node.GetValue("output")
			output.SetScalar("", yaml.StringType)
		},
	},
	{
		RuleID: validate.RuleOutputDirectoryNameInvalid,
		Apply: func(node *yaml.Node) {
			output := node.GetValue("output")
			output.SetScalar(".", yaml.StringType)
		},
	},
	{
		RuleID: validate.RuleOutputDirectoryNameInvalid,
		Apply: func(node *yaml.Node) {
			output := node.GetValue("output")
			output.SetScalar("..", yaml.StringType)
		},
	},
	{
		RuleID: validate.RuleOutputDirectoryNameInvalid,
		Apply: func(node *yaml.Node) {
			output := node.GetValue("output")
			output.SetScalar("foo:bar", yaml.StringType)
		},
	},
	{
		RuleID: validate.RuleOutputDirectoryNameInvalid,
		Apply: func(node *yaml.Node) {
			output := node.GetValue("output")
			output.SetScalar("generated/bad?name", yaml.StringType)
		},
	},
	scalarVariant(validate.RuleOutputDirectoryNameInvalid, "separators without a directory name", "/", yaml.StringType, func(n *yaml.Node) *yaml.Node { return n.GetValue("output") }),
}
