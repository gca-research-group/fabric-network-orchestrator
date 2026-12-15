package membership

import "github.com/gca-research-group/fabric-network-orchestrator/internal/spec"

// ApplicationOrganizations mirrors configtx's profile membership, including peerless groups.
func ApplicationOrganizations(configuration spec.Config, profile spec.Profile) []spec.Organization {
	var result []spec.Organization
	for _, name := range profile.Organizations {
		for _, organization := range configuration.Organizations {
			if organization.Name == name {
				result = append(result, organization)
				break
			}
		}
	}
	return result
}

func OrdererOrganizations(configuration spec.Config) []spec.Organization {
	var result []spec.Organization
	for _, organization := range configuration.Organizations {
		if len(organization.Orderers) > 0 {
			result = append(result, organization)
		}
	}
	return result
}
