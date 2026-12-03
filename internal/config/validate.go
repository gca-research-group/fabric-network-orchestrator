package config

import "github.com/gca-research-group/fabric-network-orchestrator/internal/validate"

func ValidateConfig(configuration Config) error {
	// Default consensus on a private copy, preserving this read-only API.
	configuration.Profiles = append([]Profile(nil), configuration.Profiles...)
	for i := range configuration.Profiles {
		setUpConsensusDefaults(&configuration.Profiles[i].Consensus)
	}
	return validate.Config(configuration)
}
