package validate

import (
	"testing"

	"github.com/gca-research-group/fabric-network-orchestrator/internal/spec"
)

func TestProfileRequiresOrderersFn(t *testing.T) {
	assertValidationError(t, ProfileRequiresOrderersFn(false, ""), RuleProfileOrderersRequired, "Profile Requires Orderers", "at least one orderer must be configured")
	assertValidationError(t, ProfileRequiresOrderersFn(false, "Default"), RuleProfileOrderersRequired, "Profile Requires Orderers", "profile Default must include at least one organization with an orderer")
	assertNoError(t, ProfileRequiresOrderersFn(true, "Default"))
}

func TestConfigRequiresOrdererInEachProfile(t *testing.T) {
	for _, consensus := range []string{"etcdraft", "BFT"} {
		t.Run(consensus, func(t *testing.T) {
			f := 0
			configuration := spec.Config{
				Organizations: []spec.Organization{
					{Name: "ApplicationOrg"},
					{Name: "OrderingOrg", Orderers: []spec.Orderer{{}}},
				},
				Profiles: []spec.Profile{
					{Name: "WithoutOrderer", Organizations: []string{"ApplicationOrg"}, Consensus: spec.Consensus{Type: consensus, BFT: &spec.BFTOptions{FaultTolerance: &f}}},
					{Name: "WithOrderer", Organizations: []string{"ApplicationOrg", "OrderingOrg"}, Consensus: spec.Consensus{Type: consensus, BFT: &spec.BFTOptions{FaultTolerance: &f}}},
				},
			}
			var topologyErrors []*ValidationError
			for _, err := range Errors(Config(configuration)) {
				if err.RuleID == RuleProfileOrderersRequired {
					topologyErrors = append(topologyErrors, err)
				}
			}
			if len(topologyErrors) != 1 {
				t.Fatalf("expected one profile topology error, got %v", topologyErrors)
			}
			assertValidationError(t, topologyErrors[0], RuleProfileOrderersRequired, "Profile Requires Orderers", "profile WithoutOrderer must include at least one organization with an orderer")
		})
	}
}
