package compose

import (
	"fmt"
	"strings"
	"testing"

	"github.com/gca-research-group/fabric-network-orchestrator/internal/config"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/constants"
)

func TestToolsMultiOrdererArtifacts(t *testing.T) {
	organizations := []config.Organization{
		{Name: "Org1", Domain: "org1.example.com", Bootstrap: true, Peers: []config.Peer{{Subdomain: "peer0", Port: 7051}}, Orderers: []config.Orderer{{Subdomain: "orderer"}}},
		{Name: "Org2", Domain: "org2.example.com", Peers: []config.Peer{{Subdomain: "peer0", Port: 7051}}, Orderers: []config.Orderer{{Subdomain: "orderer"}}},
	}
	channelSources := map[string]bool{}
	for _, current := range organizations {
		t.Run(current.Name, func(t *testing.T) {
			service := NewTools(current, organizations, nil, "network", config.Capabilities{}).Build().GetValue(ResolveToolsContainerName(current))
			mounts := map[string]string{}
			for _, volume := range service.GetValue("volumes").Content {
				parts := strings.SplitN(volume.Value, ":", 2)
				mounts[parts[1]] = parts[0]
			}
			channelSource := mounts[constants.DEFAULT_FABRIC_DIRECTORY+"/channels"]
			if channelSource == "" {
				t.Fatal("missing channel block mount")
			}
			channelSources[channelSource] = true
			for _, organization := range organizations {
				if organization.Domain == current.Domain {
					continue
				}
				container := fmt.Sprintf("%s/%s/ordererOrganizations/%s/msp/tlscacerts", constants.DEFAULT_FABRIC_DIRECTORY, organization.Domain, organization.Domain)
				want := fmt.Sprintf("./%s/data/certificate-authority/organizations/ordererOrganizations/%s/msp/tlscacerts", organization.Domain, organization.Domain)
				if mounts[container] != want {
					t.Errorf("foreign orderer MSP TLS roots: got %q, want %q", mounts[container], want)
				}
			}
		})
	}
	if len(channelSources) != 1 {
		t.Errorf("orderer tools cannot read the same generated join block: channel mounts use %v", channelSources)
	}
}
