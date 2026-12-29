package generator

import (
	"github.com/gca-research-group/fabric-network-orchestrator/internal/validate"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/yaml"
)

var chaincodeNameDuplicateOperators = []MutationOperator{{RuleID: validate.RuleChaincodeNameDuplicate, Apply: func(n *yaml.Node) {
	chaincode(n, "defaultchannel", "Product").GetValue("name").SetScalar("Asset", yaml.StringType)
}}}

var chaincodeNameRequiredOperators = []MutationOperator{
	{
		RuleID: validate.RuleChaincodeNameRequired,
		Apply: func(node *yaml.Node) {
			chaincode(node, "defaultchannel", "Asset").GetValue("name").SetScalar("", yaml.StringType)
		},
	},
	scalarVariant(validate.RuleChaincodeNameRequired, "whitespace-only value", " ", yaml.StringType, func(n *yaml.Node) *yaml.Node { return chaincode(n, "defaultchannel", "Asset").GetValue("name") }),
}

var chaincodePathRequiredOperators = []MutationOperator{{
	RuleID: validate.RuleChaincodePathRequired,
	Apply: func(node *yaml.Node) {
		chaincode(node, "defaultchannel", "Asset").GetValue("path").SetScalar("", yaml.StringType)
	},
},
	scalarVariant(validate.RuleChaincodePathRequired, "whitespace-only value", " ", yaml.StringType, func(n *yaml.Node) *yaml.Node { return chaincode(n, "defaultchannel", "Asset").GetValue("path") }),
}

var chaincodePathInvalidOperators = []MutationOperator{{
	RuleID: validate.RuleChaincodePathInvalid,
	Apply: func(node *yaml.Node) {
		chaincode(node, "defaultchannel", "Asset").GetValue("path").SetScalar("invalid\x00path", yaml.StringType)
	},
}}

var chaincodeVersionRequiredOperators = []MutationOperator{{
	RuleID: validate.RuleChaincodeVersionRequired,
	Apply: func(node *yaml.Node) {
		chaincode(node, "defaultchannel", "Asset").GetValue("version").SetScalar("", yaml.StringType)
	},
},
	scalarVariant(validate.RuleChaincodeVersionRequired, "whitespace-only value", " ", yaml.StringType, func(n *yaml.Node) *yaml.Node { return chaincode(n, "defaultchannel", "Asset").GetValue("version") }),
}

var chaincodeLanguageUnsupportedOperators = []MutationOperator{{
	RuleID: validate.RuleChaincodeLanguageUnsupported,
	Apply: func(node *yaml.Node) {
		chaincode(node, "defaultchannel", "Asset").GetOrCreateValue("language", yaml.MappingNode()).GetOrCreateValue("name", yaml.ScalarNode("")).SetScalar("python", yaml.StringType)
	},
}}
