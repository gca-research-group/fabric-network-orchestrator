// Package policy provides shared operations on policy definitions.
package policy

import "github.com/gca-research-group/fabric-network-orchestrator/internal/spec"

// Merge returns an independent collection; overrides replace whole definitions.
func Merge(defaults, overrides spec.Policies) spec.Policies {
	result := make(spec.Policies, len(defaults)+len(overrides))
	for name, policy := range defaults {
		result[name] = policy
	}
	for name, policy := range overrides {
		result[name] = policy
	}
	return result
}
