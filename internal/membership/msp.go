// Package membership provides shared membership selection and identity resolution.
package membership

import "github.com/gca-research-group/fabric-network-orchestrator/internal/spec"

func ApplicationMSPID(organization spec.Organization) string {
	return organization.Name + "MSP"
}

func OrdererMSPID(organization spec.Organization) string {
	return organization.Name + "OrdererMSP"
}
