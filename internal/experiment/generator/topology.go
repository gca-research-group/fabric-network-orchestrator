package generator

import (
	"github.com/gca-research-group/fabric-network-orchestrator/internal/validate"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/yaml"
)

var profileOrderersRequiredOperators = []MutationOperator{{
	RuleID: validate.RuleProfileOrderersRequired,
	Apply: func(node *yaml.Node) {
		for _, org := range node.GetValue("organizations").Content {
			(*yaml.Node)(org).GetOrCreateValue("orderers", yaml.SequenceNode()).Content = nil
		}
	},
}}
