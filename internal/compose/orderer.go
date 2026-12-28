package compose

import (
	"fmt"

	"github.com/gca-research-group/fabric-network-orchestrator/internal/config"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/membership"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/yaml"
)

type OrdererNode struct {
	*yaml.Node
	orderer config.Orderer
	domain  string
}

func NewOrderer(orderer config.Orderer, currentOrganization config.Organization, organizations []config.Organization, capabilities config.Capabilities) *OrdererNode {
	domain := currentOrganization.Domain
	ordererDomain := ResolveOrdererDomain(orderer.Subdomain, domain)

	cas := "/var/hyperledger/orderer/tls/ca.crt"

	environment := []*yaml.Node{
		yaml.ScalarNode("ORDERER_GENERAL_LOGLEVEL=INFO"),
		yaml.ScalarNode("ORDERER_GENERAL_LISTENADDRESS=0.0.0.0"),
		yaml.ScalarNode(fmt.Sprintf("ORDERER_GENERAL_LISTENPORT=%d", orderer.Port)),
		yaml.ScalarNode("ORDERER_GENERAL_BOOTSTRAPMETHOD=none"),
		yaml.ScalarNode(fmt.Sprintf("ORDERER_GENERAL_LOCALMSPID=%s", membership.OrdererMSPID(currentOrganization))),
		yaml.ScalarNode("ORDERER_GENERAL_LOCALMSPDIR=/var/hyperledger/orderer/msp"),
		yaml.ScalarNode("ORDERER_GENERAL_TLS_ENABLED=true"),
		yaml.ScalarNode("ORDERER_GENERAL_TLS_PRIVATEKEY=/var/hyperledger/orderer/tls/server.key"),
		yaml.ScalarNode("ORDERER_GENERAL_TLS_CERTIFICATE=/var/hyperledger/orderer/tls/server.crt"),
		yaml.ScalarNode(fmt.Sprintf("ORDERER_GENERAL_TLS_ROOTCAS=[%s]", cas)),
		yaml.ScalarNode("ORDERER_ADMIN_LISTENADDRESS=0.0.0.0:7053"),
		yaml.ScalarNode("ORDERER_ADMIN_TLS_ENABLED=true"),
		yaml.ScalarNode("ORDERER_ADMIN_TLS_PRIVATEKEY=/var/hyperledger/orderer/tls/server.key"),
		yaml.ScalarNode("ORDERER_ADMIN_TLS_CERTIFICATE=/var/hyperledger/orderer/tls/server.crt"),
		yaml.ScalarNode(fmt.Sprintf("ORDERER_ADMIN_TLS_CLIENTROOTCAS=[%s]", cas)),
		yaml.ScalarNode("ORDERER_CHANNELPARTICIPATION_ENABLED=true"),
	}

	node := yaml.MappingNode(
		yaml.ScalarNode(ordererDomain),
		yaml.MappingNode(
			yaml.ScalarNode("image"),
			yaml.ScalarNode(ResolveOrdererImage(orderer)),
			yaml.ScalarNode("container_name"),
			yaml.ScalarNode(ordererDomain),
			yaml.ScalarNode("working_dir"),
			yaml.ScalarNode("/var/hyperledger/orderer"),
			yaml.ScalarNode("environment"),
			yaml.SequenceNode(environment...),
		),
	)

	return &OrdererNode{node, orderer, domain}
}

func (o *OrdererNode) WithNetworks(nodes []*yaml.Node) *OrdererNode {
	node := o.GetValue(ResolveOrdererDomain(o.orderer.Subdomain, o.domain))
	node.GetOrCreateValue("networks", yaml.SequenceNode(nodes...))
	return o
}

func (o *OrdererNode) WithVolumes() *OrdererNode {
	domain := o.domain
	ordererDomain := ResolveOrdererDomain(o.orderer.Subdomain, domain)

	ordererHostDir := fmt.Sprintf("./%[1]s/data/certificate-authority/organizations/ordererOrganizations/%[1]s/orderers/%[2]s", o.domain, ordererDomain)
	ordererContainerDir := "/var/hyperledger/orderer"

	volumes := []*yaml.Node{
		yaml.ScalarNode(fmt.Sprintf("%s/msp:%s/msp", ordererHostDir, ordererContainerDir)),
		yaml.ScalarNode(fmt.Sprintf("%s/tls:%s/tls", ordererHostDir, ordererContainerDir)),
		yaml.ScalarNode(fmt.Sprintf("./%s/data/orderers/%s/orderer:/var/hyperledger/production/orderer", domain, o.orderer.Subdomain)),
	}

	node := o.GetValue(ordererDomain)
	node.GetOrCreateValue("volumes", yaml.SequenceNode(volumes...))

	return o
}

func (o *OrdererNode) ExposePort() *OrdererNode {
	if o.orderer.ExposePort == 0 {
		return o
	}

	ordererDomain := ResolveOrdererDomain(o.orderer.Subdomain, o.domain)

	node := o.GetValue(ordererDomain)
	node.GetOrCreateValue("ports", yaml.SequenceNode(yaml.ScalarNode(fmt.Sprintf("%d:%d", o.orderer.ExposePort, o.orderer.Port))))

	return o
}

func (o *OrdererNode) Build() *yaml.Node {
	return o.Node
}
