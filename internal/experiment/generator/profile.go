package generator

import (
	"fmt"
	"strconv"

	"github.com/gca-research-group/fabric-network-orchestrator/internal/validate"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/yaml"
	yamlv3 "gopkg.in/yaml.v3"
)

var bftFaultToleranceInvalidOperators = []MutationOperator{{
	RuleID: validate.RuleBFTFaultToleranceInvalid,
	Apply:  func(node *yaml.Node) { setBFTFaultTolerance(node, -1) },
}}

var bftOrderersInsufficientOperators = []MutationOperator{
	{
		RuleID: validate.RuleBFTOrderersInsufficient,
		Apply: func(node *yaml.Node) {
			ordererCount := 0
			for _, org := range node.GetValue("organizations").Content {
				if orderers := (*yaml.Node)(org).GetValue("orderers"); orderers != nil {
					ordererCount += len(orderers.Content)
				}
			}
			// Requesting tolerance n exceeds the capacity of an n-node topology.
			setBFTFaultTolerance(node, ordererCount)
		},
	},
	{RuleID: validate.RuleBFTOrderersInsufficient, Description: "zero orderers even with zero fault tolerance", IncompatibleRules: []validate.RuleID{
		validate.RuleOrdererNameRequired, validate.RuleOrdererNameDuplicate, validate.RuleOrdererSubdomainRequired,
		validate.RuleOrdererSubdomainDuplicate,
		validate.RuleOrdererPortInvalid, validate.RuleOrdererInternalPortInvalid, validate.RuleOrdererVersionInvalid,
		validate.RuleExposedPortConflict,
	}, Apply: func(node *yaml.Node) {
		setBFTFaultTolerance(node, 0)
		for _, org := range node.GetValue("organizations").Content {
			(*yaml.Node)(org).GetOrCreateValue("orderers", yaml.SequenceNode()).Content = nil
		}
	}},
	{RuleID: validate.RuleBFTOrderersInsufficient, Description: "three orderers fall one short for f=1", Apply: func(node *yaml.Node) {
		setBFTFaultTolerance(node, 1)
		for _, org := range node.GetValue("organizations").Content {
			if (*yaml.Node)(org) != organization(node, "Org1") {
				(*yaml.Node)(org).GetOrCreateValue("orderers", yaml.SequenceNode()).Content = nil
			}
		}
		orderers := organization(node, "Org1").GetValue("orderers")
		if len(orderers.Content) > 3 {
			orderers.Content = orderers.Content[:3]
		}
		for len(orderers.Content) < 3 {
			clone := (*yaml.Node)(orderers.Content[0]).Clone()
			clone.GetValue("name").SetScalar(fmt.Sprintf("BoundaryOrderer%d", len(orderers.Content)), yaml.StringType)
			clone.GetValue("subdomain").SetScalar(fmt.Sprintf("boundaryorderer%d", len(orderers.Content)), yaml.StringType)
			clone.GetOrCreateValue("exposePort", yaml.ScalarNode("0")).SetScalar("0", yaml.IntType)
			orderers.Content = append(orderers.Content, (*yamlv3.Node)(clone))
		}
	}},
}

func setBFTFaultTolerance(node *yaml.Node, tolerance int) {
	consensus := profile(node, "DefaultProfile").GetOrCreateValue("consensus", yaml.MappingNode())
	consensus.GetOrCreateValue("type", yaml.ScalarNode("")).SetScalar("BFT", yaml.StringType)
	bft := consensus.GetOrCreateValue("bft", yaml.MappingNode())
	bft.GetOrCreateValue("faultTolerance", yaml.ScalarNode("")).SetScalar(strconv.Itoa(tolerance), yaml.IntType)
}

var consensusTypeInvalidOperators = []MutationOperator{{
	RuleID: validate.RuleConsensusTypeInvalid,
	Apply: func(node *yaml.Node) {
		consensus := profile(node, "DefaultProfile").GetOrCreateValue("consensus", yaml.MappingNode())
		consensus.GetOrCreateValue("type", yaml.ScalarNode("")).SetScalar("raft", yaml.StringType)
	},
}}

var profileNameDuplicateOperators = []MutationOperator{{RuleID: validate.RuleProfileNameDuplicate, Apply: func(n *yaml.Node) {
	profiles := n.GetValue("profiles")
	profiles.Content = append(profiles.Content, profiles.Content[0])
}}}

var profileNameRequiredOperators = []MutationOperator{{RuleID: validate.RuleProfileNameRequired, Apply: func(n *yaml.Node) { profile(n, "DefaultProfile").GetValue("name").SetScalar("", yaml.StringType) }},
	scalarVariant(validate.RuleProfileNameRequired, "whitespace-only value", " ", yaml.StringType, func(n *yaml.Node) *yaml.Node { return profile(n, "DefaultProfile").GetValue("name") }),
}

var profileOrganizationUndefinedOperators = []MutationOperator{{
	RuleID: validate.RuleProfileOrganizationUndefined,
	Apply: func(node *yaml.Node) {
		organizations := profile(node, "DefaultProfile").GetValue("organizations")
		organizations.Content[2].Value = "MissingOrg"
	},
}}

var profileOrganizationsRequiredOperators = []MutationOperator{{
	RuleID: validate.RuleProfileOrganizationsRequired,
	Apply:  func(node *yaml.Node) { profile(node, "DefaultProfile").GetValue("organizations").Content = nil },
}}
