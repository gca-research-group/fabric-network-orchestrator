package compose

import (
	"fmt"
	"path/filepath"

	"github.com/gca-research-group/fabric-network-orchestrator/internal/config"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/constants"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/membership"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/yaml"
)

type ToolsNode struct {
	*yaml.Node
	name string
}

func NewTools(currentOrganization config.Organization, organizations []config.Organization, chaincodes []config.Chaincode, network string, capabilities config.Capabilities) *ToolsNode {
	name := currentOrganization.Name
	domain := currentOrganization.Domain
	mspID := membership.ApplicationMSPID(currentOrganization)

	volumes := []*yaml.Node{
		yaml.ScalarNode(fmt.Sprintf("./configtx.yml:%s/configtx.yml", constants.DEFAULT_FABRIC_DIRECTORY)),
		yaml.ScalarNode(fmt.Sprintf("./data/channels:%s/channels", constants.DEFAULT_FABRIC_DIRECTORY)),

		yaml.ScalarNode(fmt.Sprintf("./%[1]s/data/certificate-authority/organizations:%[2]s/%[1]s", domain, constants.DEFAULT_FABRIC_DIRECTORY)),
	}

	for _, organization := range organizations {
		if organization.Domain == currentOrganization.Domain {
			continue
		}

		if len(organization.Orderers) > 0 {
			ordererHostDir := fmt.Sprintf("./%[1]s/data/certificate-authority/organizations/ordererOrganizations/%[1]s", organization.Domain)
			ordererContainerDir := fmt.Sprintf("%[1]s/%[2]s/ordererOrganizations/%[2]s", constants.DEFAULT_FABRIC_DIRECTORY, organization.Domain)

			volumes = append(volumes, yaml.ScalarNode(fmt.Sprintf("%s/msp/cacerts:%s/msp/cacerts", ordererHostDir, ordererContainerDir)))
			volumes = append(volumes, yaml.ScalarNode(fmt.Sprintf("%s/msp/tlscacerts:%s/msp/tlscacerts", ordererHostDir, ordererContainerDir)))
			volumes = append(volumes, yaml.ScalarNode(fmt.Sprintf("%s/msp/config.yaml:%s/msp/config.yaml", ordererHostDir, ordererContainerDir)))

			for _, orderer := range organization.Orderers {

				ordererHostDir := fmt.Sprintf("./%[1]s/data/certificate-authority/organizations/ordererOrganizations/%[1]s/orderers/%[2]s.%[1]s", organization.Domain, orderer.Subdomain)
				ordererContainerDir := fmt.Sprintf("%[1]s/%[2]s/ordererOrganizations/%[2]s/orderers/%[3]s.%[2]s", constants.DEFAULT_FABRIC_DIRECTORY, organization.Domain, orderer.Subdomain)

				volumes = append(volumes, yaml.ScalarNode(fmt.Sprintf("%s/msp/cacerts:%s/msp/cacerts", ordererHostDir, ordererContainerDir)))
				volumes = append(volumes, yaml.ScalarNode(fmt.Sprintf("%s/msp/signcerts:%s/msp/signcerts", ordererHostDir, ordererContainerDir)))
				volumes = append(volumes, yaml.ScalarNode(fmt.Sprintf("%s/msp/tlscacerts:%s/msp/tlscacerts", ordererHostDir, ordererContainerDir)))

				volumes = append(volumes, yaml.ScalarNode(fmt.Sprintf("%s/tls/ca.crt:%s/tls/ca.crt", ordererHostDir, ordererContainerDir)))
				volumes = append(volumes, yaml.ScalarNode(fmt.Sprintf("%s/tls/server.crt:%s/tls/server.crt", ordererHostDir, ordererContainerDir)))
			}
		}

		peerHostDir := fmt.Sprintf("./%[1]s/data/certificate-authority/organizations/peerOrganizations/%[1]s", organization.Domain)
		peerContainerDir := fmt.Sprintf("%[1]s/%[2]s/peerOrganizations/%[2]s", constants.DEFAULT_FABRIC_DIRECTORY, organization.Domain)

		volumes = append(volumes, yaml.ScalarNode(fmt.Sprintf("%s/msp/cacerts:%s/msp/cacerts", peerHostDir, peerContainerDir)))
		volumes = append(volumes, yaml.ScalarNode(fmt.Sprintf("%s/msp/config.yaml:%s/msp/config.yaml", peerHostDir, peerContainerDir)))

		for _, peer := range organization.Peers {
			peerHostDir := fmt.Sprintf("./%[1]s/data/certificate-authority/organizations/peerOrganizations/%[1]s/peers/%[2]s.%[1]s", organization.Domain, peer.Subdomain)
			peerContainerDir := fmt.Sprintf("%[1]s/%[2]s/peerOrganizations/%[2]s/peers/%[3]s.%[2]s", constants.DEFAULT_FABRIC_DIRECTORY, organization.Domain, peer.Subdomain)

			volumes = append(volumes, yaml.ScalarNode(fmt.Sprintf("%s/msp/signcerts:%s/msp/signcerts", peerHostDir, peerContainerDir)))

			volumes = append(volumes, yaml.ScalarNode(fmt.Sprintf("%s/tls/ca.crt:%s/tls/ca.crt", peerHostDir, peerContainerDir)))
			volumes = append(volumes, yaml.ScalarNode(fmt.Sprintf("%s/tls/server.crt:%s/tls/server.crt", peerHostDir, peerContainerDir)))
		}
	}

	for _, chaincode := range chaincodes {
		hostDir := ResolveChaincodeHostDir(chaincode)

		volumes = append(volumes, yaml.ScalarNode(fmt.Sprintf("%[1]s:/chaincodes/%[2]s", hostDir, filepath.Base(chaincode.Path))))
	}

	corePeerHostIndex := 0

	for i, peer := range currentOrganization.Peers {
		if peer.IsAnchor {
			corePeerHostIndex = i
		}
	}

	corePeerPort := currentOrganization.Peers[corePeerHostIndex].Port
	corePeerSubdomain := currentOrganization.Peers[corePeerHostIndex].Subdomain

	corePeerHost := fmt.Sprintf("%s.%s:%d", corePeerSubdomain, currentOrganization.Domain, corePeerPort)

	environment := []*yaml.Node{
		yaml.ScalarNode("GOPATH=/opt/gopath"),
		yaml.ScalarNode("CORE_VM_ENDPOINT=unix:///host/var/run/docker.sock"),
		yaml.ScalarNode("FABRIC_LOGGING_SPEC=INFO"),
		yaml.ScalarNode("CORE_PEER_ID=cli"),
		yaml.ScalarNode(fmt.Sprintf("CORE_PEER_ADDRESS=%s", corePeerHost)),
		yaml.ScalarNode(fmt.Sprintf("CORE_PEER_LOCALMSPID=%s", mspID)),
		yaml.ScalarNode("CORE_PEER_TLS_ENABLED=true"),
		yaml.ScalarNode(fmt.Sprintf("CORE_PEER_TLS_CERT_FILE=%[1]s/%[2]s/peerOrganizations/%[2]s/peers/%[3]s.%[2]s/tls/server.crt", constants.DEFAULT_FABRIC_DIRECTORY, domain, corePeerSubdomain)),
		yaml.ScalarNode(fmt.Sprintf("CORE_PEER_TLS_KEY_FILE=%[1]s/%[2]s/peerOrganizations/%[2]s/peers/%[3]s.%[2]s/tls/server.key", constants.DEFAULT_FABRIC_DIRECTORY, domain, corePeerSubdomain)),
		yaml.ScalarNode(fmt.Sprintf("CORE_PEER_TLS_ROOTCERT_FILE=%[1]s/%[2]s/peerOrganizations/%[2]s/peers/%[3]s.%[2]s/tls/ca.crt", constants.DEFAULT_FABRIC_DIRECTORY, domain, corePeerSubdomain)),
		yaml.ScalarNode(fmt.Sprintf("CORE_PEER_MSPCONFIGPATH=%[1]s/%[2]s/peerOrganizations/%[2]s/users/Admin@%[2]s/msp", constants.DEFAULT_FABRIC_DIRECTORY, domain)),
	}

	if capabilities.Channel == "V3_0" {
		environment = append(environment, yaml.ScalarNode("FABRIC_CFG_PATH=/etc/hyperledger/fabric"))
	}

	node := yaml.MappingNode(
		yaml.ScalarNode(ResolveToolsContainerName(currentOrganization)),
		yaml.MappingNode(
			yaml.ScalarNode("container_name"),
			yaml.ScalarNode(ResolveToolsContainerName(currentOrganization)),
			yaml.ScalarNode("image"),
			yaml.ScalarNode(ResolveToolsImage(capabilities)),
			yaml.ScalarNode("tty"),
			yaml.ScalarNode("true"),
			yaml.ScalarNode("stdin_open"),
			yaml.ScalarNode("true"),
			yaml.ScalarNode("environment"),
			yaml.SequenceNode(environment...),
			yaml.ScalarNode("volumes"),
			yaml.SequenceNode(volumes...),
			yaml.ScalarNode("networks"),
			yaml.SequenceNode(yaml.ScalarNode(network)),
		),
	)

	return &ToolsNode{node, name}
}

func (tn *ToolsNode) Build() *yaml.Node {
	return tn.Node
}
