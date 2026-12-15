package config

import "github.com/gca-research-group/fabric-network-orchestrator/internal/validate"

func ValidateConfig(configuration Config) error {
	// Resolve defaults on private slices and maps, preserving this read-only API.
	configuration.Profiles = append([]Profile(nil), configuration.Profiles...)
	configuration.Organizations = append([]Organization(nil), configuration.Organizations...)
	setUpPolicyDefaults(&configuration)
	for i := range configuration.Profiles {
		setUpConsensusDefaults(&configuration.Profiles[i].Consensus)
	}
	return validate.Config(configuration)
}
