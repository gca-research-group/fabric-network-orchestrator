package chaincode

import (
	"encoding/json"
	"fmt"
	"regexp"

	"github.com/gca-research-group/fabric-network-orchestrator/internal/config"
)

// QueryCurrentApprovedSequence returns zero only when Fabric explicitly reports
// that this organisation has no approved definition. Other query failures are errors.
func (c *Chaincode) QueryCurrentApprovedSequence(organization config.Organization, channelID, name string) (int, error) {
	args := []string{
		"peer", "lifecycle", "chaincode", "queryapproved", "--channelID", channelID, "--name", name, "--output", "json",
	}
	context := fmt.Sprintf("query approved sequence for chaincode %s on channel %s in organization %s", name, channelID, organization.Name)
	output, err := c.ExecInTools(organization, args)
	if err != nil {
		if approvedDefinitionMissing(err, channelID, name) {
			return 0, nil
		}
		return 0, fmt.Errorf("%s: %w", context, err)
	}
	var result struct {
		Sequence *int `json:"sequence"`
	}
	if err := json.Unmarshal(output, &result); err != nil {
		return 0, fmt.Errorf("%s: decode response: %w", context, err)
	}
	if result.Sequence == nil || *result.Sequence <= 0 {
		return 0, fmt.Errorf("%s: response must contain a positive sequence", context)
	}
	return *result.Sequence, nil
}

func approvedDefinitionMissing(err error, channelID, name string) bool {
	// Match Fabric's complete missing-definition diagnostic for this query.
	// Do not accept generic "not found" errors or messages with an underlying
	// storage failure appended after the definition details.
	queryFailure := `(?m)^Error: query failed with status: 500 - `
	optionalBackingError := `(?:failed to invoke backing implementation of 'QueryApprovedChaincodeDefinition': )?`
	missingDefinition := fmt.Sprintf(`could not fetch approved chaincode definition \(name: '%s', sequence: '[0-9]+'\) on channel '%s'`, regexp.QuoteMeta(name), regexp.QuoteMeta(channelID))
	return regexp.MustCompile(queryFailure + optionalBackingError + missingDefinition + `\r?$`).MatchString(err.Error())
}
