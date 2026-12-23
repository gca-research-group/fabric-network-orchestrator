package validate

import (
	"testing"

	"github.com/gca-research-group/fabric-network-orchestrator/internal/spec"
)

func TestConfigBFTOrdererCapacity(t *testing.T) {
	for _, tt := range []struct {
		name        string
		f, orderers int
		want        RuleID
	}{
		{"zero needs an orderer", 0, 0, RuleBFTOrderersInsufficient},
		{"zero accepts one", 0, 1, ""},
		{"one rejects three", 1, 3, RuleBFTOrderersInsufficient},
		{"one accepts four", 1, 4, ""},
		{"one accepts five", 1, 5, ""},
		{"two rejects six", 2, 6, RuleBFTOrderersInsufficient},
		{"two accepts seven", 2, 7, ""},
		{"negative", -1, 4, RuleBFTFaultToleranceInvalid},
		{"overflow safe", int(^uint(0) >> 1), 4, RuleBFTOrderersInsufficient},
	} {
		t.Run(tt.name, func(t *testing.T) {
			c := spec.Config{Organizations: []spec.Organization{{Name: "ApplicationOrg"}, {Name: "OrderingOrg", Orderers: make([]spec.Orderer, tt.orderers)}, {Name: "OutsideOrg", Orderers: make([]spec.Orderer, 10)}}, Profiles: []spec.Profile{{Name: "BFTProfile", Organizations: []string{"ApplicationOrg", "OrderingOrg"}, Consensus: spec.Consensus{Type: "BFT", BFT: &spec.BFTOptions{FaultTolerance: &tt.f}}}}}
			var got RuleID
			for _, err := range Errors(Config(c)) {
				if err.RuleID == RuleBFTFaultToleranceInvalid || err.RuleID == RuleBFTOrderersInsufficient {
					got = err.RuleID
				}
			}
			if got != tt.want {
				t.Fatalf("want BFT rule %q, got %q", tt.want, got)
			}
		})
	}
}

func TestBFTValidationRejectsUnresolvedOptions(t *testing.T) {
	for _, options := range []*spec.BFTOptions{nil, {}} {
		profile := spec.Profile{Name: "BFT", Consensus: spec.Consensus{Type: "BFT", BFT: options}}
		assertValidationError(t, InvalidBFTFaultToleranceFn(profile), RuleBFTFaultToleranceInvalid, "Invalid BFT Fault Tolerance", "BFT fault tolerance for profile BFT must be set to a nonnegative integer after defaulting")
	}
}
