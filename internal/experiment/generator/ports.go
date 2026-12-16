package generator

import (
	"github.com/gca-research-group/fabric-network-orchestrator/internal/validate"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/yaml"
	yamlv3 "gopkg.in/yaml.v3"
)

var certificateAuthorityPortInvalidOperators = []MutationOperator{
	{
		RuleID: validate.RuleCertificateAuthorityPortInvalid,
		Apply: func(node *yaml.Node) {
			organizations := node.GetValue("organizations")

			org := organizations.FindByValue("name", "Org1")
			certificateAuthority := org.GetOrCreateValue("certificateAuthority", yaml.MappingNode())
			exposePort := certificateAuthority.GetOrCreateValue("exposePort", yaml.ScalarNode("0"))
			exposePort.SetScalar("-1", yaml.IntType)
		},
	},
	portVariant(validate.RuleCertificateAuthorityPortInvalid, "above TCP upper bound", "Org1", "ca", "exposePort", "65536"),
}

var exposedPortConflictOperators = []MutationOperator{
	{
		RuleID: validate.RuleExposedPortConflict,
		Apply: func(node *yaml.Node) {
			org1Port := peer(node, "Org1", "Peer0").GetOrCreateValue("exposePort", yaml.ScalarNode("0"))
			peer(node, "Org2", "Peer0").GetOrCreateValue("exposePort", yaml.ScalarNode("0")).SetScalar(org1Port.Value, yaml.IntType)
		},
	},
	collisionVariant("CA to CA across organizations", "Org1", "ca", "Org2", "ca"),
	collisionVariant("CA to peer across organizations", "Org1", "ca", "Org2", "peer"),
	collisionVariant("CA to orderer", "Org2", "ca", "Org1", "orderer"),
	collisionVariant("peer to orderer", "Org2", "peer", "Org1", "orderer"),
	collisionVariant("two orderers", "Org1", "orderer", "Org2", "orderer"),
	collisionVariant("CA to peer within organization", "Org1", "ca", "Org1", "peer"),
}

var ordererInternalPortInvalidOperators = []MutationOperator{
	{RuleID: validate.RuleOrdererInternalPortInvalid, Apply: func(n *yaml.Node) {
		orderer(n, "Org1", "Orderer").GetOrCreateValue("port", yaml.ScalarNode("0")).SetScalar("65536", yaml.IntType)
	}},
	portVariant(validate.RuleOrdererInternalPortInvalid, "negative internal port", "Org1", "orderer", "port", "-1"),
}

var ordererPortInvalidOperators = []MutationOperator{
	{
		RuleID: validate.RuleOrdererPortInvalid,
		Apply: func(node *yaml.Node) {
			orderer(node, "Org1", "Orderer").GetOrCreateValue("exposePort", yaml.ScalarNode("0")).SetScalar("-1", yaml.IntType)
		},
	},
	portVariant(validate.RuleOrdererPortInvalid, "above TCP upper bound", "Org1", "orderer", "exposePort", "65536"),
}

var peerInternalPortInvalidOperators = []MutationOperator{
	{RuleID: validate.RulePeerInternalPortInvalid, Apply: func(n *yaml.Node) {
		peer(n, "Org1", "Peer0").GetOrCreateValue("port", yaml.ScalarNode("0")).SetScalar("65536", yaml.IntType)
	}},
	portVariant(validate.RulePeerInternalPortInvalid, "negative internal port", "Org1", "peer", "port", "-1"),
}

var peerPortInvalidOperators = []MutationOperator{
	{
		RuleID: validate.RulePeerPortInvalid,
		Apply: func(node *yaml.Node) {
			peer(node, "Org1", "Peer0").GetOrCreateValue("exposePort", yaml.ScalarNode("0")).SetScalar("-1", yaml.IntType)
		},
	},
	portVariant(validate.RulePeerPortInvalid, "above TCP upper bound", "Org1", "peer", "exposePort", "65536"),
}

func portTarget(org, service string) func(*yaml.Node) *yaml.Node {
	return func(node *yaml.Node) *yaml.Node {
		switch service {
		case "peer":
			return peer(node, org, "Peer0")
		case "orderer":
			return orderer(node, org, "Orderer")
		default:
			return organization(node, org).GetOrCreateValue("certificateAuthority", yaml.MappingNode())
		}
	}
}

func portVariant(rule validate.RuleID, description, org, service, field, value string) MutationOperator {
	return scalarVariant(rule, description, value, yaml.IntType, func(node *yaml.Node) *yaml.Node {
		return portTarget(org, service)(node).GetOrCreateValue(field, yaml.ScalarNode("0"))
	})
}

func collisionVariant(description, firstOrg, firstService, secondOrg, secondService string) MutationOperator {
	operator := MutationOperator{RuleID: validate.RuleExposedPortConflict, Description: description, Apply: func(node *yaml.Node) {
		if secondService == "orderer" && secondOrg == "Org2" {
			orderers := organization(node, "Org2").GetOrCreateValue("orderers", yaml.SequenceNode())
			if len(orderers.Content) == 0 {
				clone := orderer(node, "Org1", "Orderer").Clone()
				orderers.Content = append(orderers.Content, (*yamlv3.Node)(clone))
			}
		}
		for _, target := range []func(*yaml.Node) *yaml.Node{portTarget(firstOrg, firstService), portTarget(secondOrg, secondService)} {
			target(node).GetOrCreateValue("exposePort", yaml.ScalarNode("0")).SetScalar("17000", yaml.IntType)
		}
	}}
	if secondService == "orderer" && secondOrg == "Org2" {
		operator.IncompatibleRules = append(operator.IncompatibleRules, validate.RuleOrganizationOrdererPoliciesInvalid, validate.RuleBFTOrderersInsufficient)
	}
	for _, service := range []string{firstService, secondService} {
		switch service {
		case "ca":
			operator.IncompatibleRules = append(operator.IncompatibleRules, validate.RuleCertificateAuthorityPortInvalid)
		case "orderer":
			operator.IncompatibleRules = append(operator.IncompatibleRules, validate.RuleOrdererPortInvalid, validate.RuleOrdererTopologyRequired)
		}
	}
	return operator
}
