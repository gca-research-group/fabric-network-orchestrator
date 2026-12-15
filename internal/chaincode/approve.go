package chaincode

import (
	"fmt"

	"github.com/gca-research-group/fabric-network-orchestrator/internal/network"
)

func (c *Chaincode) Approve() error {
	ordererAddress, caFile := network.ResolveOrdererTLSConnection(c.config.Organizations)
	for _, channel := range c.config.Channels {
		organizations := c.channelPeerOrganizations(channel)
		if len(channel.Chaincodes) > 0 && len(organizations) == 0 {
			return fmt.Errorf("approve chaincodes on channel %s: no participating peers", channel.Name)
		}
		for _, organization := range organizations {
			channelID := network.ResolveChannelID(channel)

			for _, chaincode := range channel.Chaincodes {
				name := chaincode.Name
				version := chaincode.Version
				sequence, err := c.NextApprovalSequence(organization, channelID, name)
				if err != nil {
					return fmt.Errorf("prepare chaincode approval: %w", err)
				}
				tarfile := ResolveChaincodeTar(chaincode)

				approved, err := c.IsChaincodeApproved(organization, channelID, chaincode, version)
				if err != nil {
					return fmt.Errorf("chaincode %s organization %s: %w", name, organization.Name, err)
				}
				if approved {
					continue
				}

				packageID := c.QueryPackageID(organization, tarfile)

				args := []string{
					"peer", "lifecycle", "chaincode", "approveformyorg",
					"--channelID", channelID,
					"--name", name,
					"--version", version,
					"--sequence", sequence,
					"--package-id", packageID,
					"--orderer", ordererAddress,
					"--tls", "--cafile", caFile,
				}

				if chaincode.SignaturePolicy != "" {
					args = append(args, "--signature-policy", chaincode.SignaturePolicy)
				}

				if chaincode.ChannelConfigPolicy != "" {
					args = append(args, "--channel-config-policy", chaincode.ChannelConfigPolicy)
				}

				if chaincode.CollectionsConfig != "" {
					args = append(args, "--collections-config", ResolveCollectionsConfig(chaincode))
				}

				_, err = c.ExecInTools(organization, args)

				if err != nil {
					return fmt.Errorf("approve chaincode %s on channel %s in organization %s: %w", chaincode.Name, channelID, organization.Name, err)
				}
			}
		}
	}

	return nil
}
