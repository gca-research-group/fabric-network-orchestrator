package generator

import (
	"github.com/gca-research-group/fabric-network-orchestrator/internal/validate"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/yaml"
	yamlv3 "gopkg.in/yaml.v3"
)

var ordererNameDuplicateOperators = []MutationOperator{{RuleID: validate.RuleOrdererNameDuplicate, Apply: func(n *yaml.Node) {
	orderers := organization(n, "Org1").GetValue("orderers")
	duplicate := (*yaml.Node)(orderers.Content[0]).Clone()
	duplicate.GetValue("subdomain").SetScalar("orderer1", yaml.StringType)
	duplicate.GetOrCreateValue("exposePort", yaml.ScalarNode("0")).SetScalar("0", yaml.IntType)
	orderers.Content = append(orderers.Content, (*yamlv3.Node)(duplicate))
}}}

var ordererSubdomainDuplicateOperators = []MutationOperator{{RuleID: validate.RuleOrdererSubdomainDuplicate, Apply: func(n *yaml.Node) {
	orderers := organization(n, "Org1").GetValue("orderers")
	duplicate := (*yaml.Node)(orderers.Content[0]).Clone()
	duplicate.GetValue("name").SetScalar("Orderer1", yaml.StringType)
	duplicate.GetOrCreateValue("exposePort", yaml.ScalarNode("0")).SetScalar("0", yaml.IntType)
	orderers.Content = append(orderers.Content, (*yamlv3.Node)(duplicate))
}}}

var ordererNameRequiredOperators = []MutationOperator{{
	RuleID: validate.RuleOrdererNameRequired,
	Apply: func(node *yaml.Node) {
		orderer(node, "Org1", "Orderer").GetValue("name").SetScalar("", yaml.StringType)
	},
},
	scalarVariant(validate.RuleOrdererNameRequired, "whitespace-only value", " ", yaml.StringType, func(n *yaml.Node) *yaml.Node { return orderer(n, "Org1", "Orderer").GetValue("name") }),
}

var ordererSubdomainRequiredOperators = []MutationOperator{{
	RuleID: validate.RuleOrdererSubdomainRequired,
	Apply: func(node *yaml.Node) {
		orderer(node, "Org1", "Orderer").GetValue("subdomain").SetScalar("", yaml.StringType)
	},
},
	scalarVariant(validate.RuleOrdererSubdomainRequired, "whitespace-only value", " ", yaml.StringType, func(n *yaml.Node) *yaml.Node { return orderer(n, "Org1", "Orderer").GetValue("subdomain") }),
}

var ordererVersionInvalidOperators = []MutationOperator{{
	RuleID: validate.RuleOrdererVersionInvalid,
	Apply: func(node *yaml.Node) {
		orderer(node, "Org1", "Orderer").GetOrCreateValue("version", yaml.ScalarNode("")).SetScalar("1.4.0", yaml.StringType)
	},
},
	scalarVariant(validate.RuleOrdererVersionInvalid, "malformed numeric component", "999oops", yaml.StringType, func(n *yaml.Node) *yaml.Node {
		return orderer(n, "Org1", "Orderer").GetOrCreateValue("version", yaml.ScalarNode(""))
	}),
	scalarVariant(validate.RuleOrdererVersionInvalid, "too many version components", "3.0.0.1", yaml.StringType, func(n *yaml.Node) *yaml.Node {
		return orderer(n, "Org1", "Orderer").GetOrCreateValue("version", yaml.ScalarNode(""))
	}),
}
