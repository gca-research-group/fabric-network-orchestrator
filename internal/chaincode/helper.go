package chaincode

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/gca-research-group/fabric-network-orchestrator/internal/compose"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/config"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/membership"
)

func ResolveFilename(chaincode config.Chaincode) string {
	filename := filepath.Base(chaincode.Path)
	return filename
}

func ResolveLabel(chaincode config.Chaincode) string {
	return fmt.Sprintf("%[1]s_%[2]s", chaincode.Name, chaincode.Version)
}

func ResolveChaincodePath(chaincode config.Chaincode) string {
	return fmt.Sprintf("/chaincodes/%[1]s", filepath.Base(chaincode.Path))
}

func ResolveChaincodeTar(chaincode config.Chaincode) string {
	return fmt.Sprintf("%[1]s/%[2]s.tar.gz", ResolveChaincodePath(chaincode), ResolveLabel(chaincode))
}

func ResolveCollectionsConfig(chaincode config.Chaincode) string {
	return fmt.Sprintf("%s/%s", ResolveChaincodePath(chaincode), filepath.Base(chaincode.CollectionsConfig))
}

func (c *Chaincode) QueryPackageID(organization config.Organization, tarfile string) string {

	args := []string{
		"peer", "lifecycle", "chaincode", "calculatepackageid", tarfile,
	}

	packageID, _ := c.ExecInTools(organization, args)

	return strings.TrimSpace(string(packageID))
}

func (c *Chaincode) ChaincodeFileExists(organization config.Organization, tarfile string) bool {
	args := []string{
		"sh", "-c", fmt.Sprintf("[ -f %s ]", tarfile),
	}

	_, err := c.ExecInTools(organization, args)

	return err == nil
}

func (c *Chaincode) IsChaincodeApproved(organization config.Organization, channelID string, chaincode config.Chaincode, version string) (bool, error) {
	approvedSequence, err := c.QueryCurrentApprovedSequence(organization, channelID, chaincode.Name)
	if err != nil {
		return false, err
	}
	// No approved definition exists on first deployment. Fabric lifecycle
	// definitions start at sequence 1; readiness rejects sequence 0 in the CLI.
	if approvedSequence == 0 {
		approvedSequence = 1
	}
	sequence := strconv.Itoa(approvedSequence)

	args := []string{"peer", "lifecycle", "chaincode", "checkcommitreadiness",
		"-C", channelID,
		"-n", chaincode.Name,
		"--version", version,
		"--sequence", sequence,
		"--output", "json",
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

	output, err := c.ExecInTools(organization, args)

	if err != nil {
		if strings.Contains(err.Error(), "but new definition must be sequence") {
			re := regexp.MustCompile(`(\d+)\D*$`)
			matches := re.FindStringSubmatch(err.Error())

			if len(matches) > 1 {
				sequence = matches[1]
				for i, v := range args {
					if v == "--sequence" && i+1 < len(args) {
						args[i+1] = sequence
						break
					}
				}

				output, err = c.ExecInTools(organization, args)

				if err != nil {
					return false, fmt.Errorf("check commit readiness on channel %s: %w", channelID, err)
				}
			}
		}
	}

	if err != nil {
		return false, fmt.Errorf("check commit readiness on channel %s: %w", channelID, err)
	}
	var result map[string]map[string]bool
	if err := json.Unmarshal(output, &result); err != nil {
		return false, fmt.Errorf("decode commit readiness on channel %s: %w", channelID, err)
	}
	return result["approvals"][membership.ApplicationMSPID(organization)], nil
}

func (c *Chaincode) IsChaincodeCommitted(organization config.Organization, channelID string, name string, version string) (bool, error) {
	args := []string{
		"peer", "lifecycle", "chaincode", "querycommitted", "--channelID", channelID, "--name", name, "--output", "json",
	}

	output, _ := c.ExecInTools(organization, args)

	var result struct {
		Sequence  int             `json:"sequence"`
		Version   string          `json:"version"`
		Approvals map[string]bool `json:"approvals"`
	}

	json.Unmarshal(output, &result)

	currentApprovedSequence, err := c.QueryCurrentApprovedSequence(organization, channelID, name)
	if err != nil {
		return false, err
	}

	isApproved := result.Approvals[membership.ApplicationMSPID(organization)]
	isVersionUpToDate := result.Version == version
	isSequenceUpToDate := result.Sequence == currentApprovedSequence

	return isApproved && isVersionUpToDate && isSequenceUpToDate, nil
}

func (c *Chaincode) NextApprovalSequence(organization config.Organization, channelID string, name string) (string, error) {
	sequence, err := c.QueryCurrentApprovedSequence(organization, channelID, name)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(sequence + 1), nil
}

func (c *Chaincode) QueryCurrentCommittedSequence(organization config.Organization, channelID string, name string) int {
	args := []string{
		"peer", "lifecycle", "chaincode", "querycommitted", "--channelID", channelID, "--name", name, "--output", "json",
	}

	output, _ := c.ExecInTools(organization, args)

	var result struct {
		Sequence int `json:"sequence"`
	}

	json.Unmarshal(output, &result)

	return result.Sequence
}

func (c *Chaincode) QueryInstalled(organization config.Organization) string {

	args := []string{
		"peer", "lifecycle", "chaincode", "queryinstalled",
	}

	output, _ := c.ExecInTools(organization, args)

	return strings.TrimSpace(string(output))
}

func (c *Chaincode) IsChaincodeInstalled(organization config.Organization, tarfile string) bool {
	packageID := c.QueryPackageID(organization, tarfile)
	installed := c.QueryInstalled(organization)
	return strings.Contains(installed, packageID)
}

func (c *Chaincode) ExecInTools(organization config.Organization, args []string) ([]byte, error) {
	containerName := compose.ResolveToolsContainerName(organization)

	baseArgs := []string{
		"exec", containerName,
	}

	return c.executor.OutputCommand("docker", append(baseArgs, args...)...)
}

// channelPeerOrganizations selects operational targets from existing profile membership.
func (c *Chaincode) channelPeerOrganizations(channel config.Channel) []config.Organization {
	var result []config.Organization
	for _, profile := range c.config.Profiles {
		if profile.Name != channel.Profile {
			continue
		}
		for _, organization := range membership.ApplicationOrganizations(*c.config, profile) {
			if len(organization.Peers) > 0 {
				result = append(result, organization)
			}
		}
		break
	}
	return result
}
