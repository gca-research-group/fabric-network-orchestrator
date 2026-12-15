package chaincode

import (
	"fmt"
	"strconv"

	"github.com/gca-research-group/fabric-network-orchestrator/internal/network"
)

func (c *Chaincode) Commit() error {
	ordererAddress, caFile := network.ResolveOrdererTLSConnection(c.config.Organizations)

	for _, channel := range c.config.Channels {
		channelID := network.ResolveChannelID(channel)

		if len(channel.Chaincodes) == 0 {
			continue
		}

		organizations := c.channelPeerOrganizations(channel)

		if len(organizations) == 0 {
			return fmt.Errorf("commit chaincodes on channel %s: no participating peers", channelID)
		}

		organization := organizations[0]

		for _, chaincode := range channel.Chaincodes {
			version := chaincode.Version
			sequence, err := c.QueryCurrentApprovedSequence(organization, channelID, chaincode.Name)

			if err != nil {
				return fmt.Errorf("prepare chaincode commit: %w", err)
			}

			if sequence == 0 {
				return fmt.Errorf("commit chaincode %s on channel %s: no approved definition for organization %s", chaincode.Name, channelID, organization.Name)
			}

			committed, err := c.IsChaincodeCommitted(organization, channelID, chaincode.Name, version)

			if err != nil {
				return err
			}

			if committed {
				continue
			}

			peers := network.ResolvePeersTLSConnection(organizations)

			args := []string{
				"peer", "lifecycle", "chaincode", "commit",
				"--channelID", channelID,
				"--name", chaincode.Name,
				"--version", version,
				"--sequence", strconv.Itoa(sequence),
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

			for _, peer := range peers {
				args = append(args, []string{"--peerAddresses", peer[0], "--tlsRootCertFiles", peer[1]}...)
			}

			_, err = c.ExecInTools(organization, args)

			if err != nil {
				return fmt.Errorf("commit chaincode %s on channel %s in organization %s: %w", chaincode.Name, channelID, organization.Name, err)
			}
		}
	}

	return nil
}
