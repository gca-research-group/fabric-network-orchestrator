package validate

import (
	"github.com/gca-research-group/fabric-network-orchestrator/internal/spec"
	"testing"
)

func TestEmptyOrdererNameFn(t *testing.T) {
	assertValidationError(t, EmptyOrdererNameFn(spec.Orderer{}, 2, "Org1"), RuleOrdererNameRequired, "Empty Orderer Name", "name of the orderer index 2 of the organization Org1 is undefined")
	assertNoError(t, EmptyOrdererNameFn(spec.Orderer{Name: "orderer0"}, 0, "Org1"))
}

func TestDuplicateOrdererSubdomainFn(t *testing.T) {
	seen := make(map[string]struct{})
	for _, subdomain := range []string{"", " ", "", "orderer0", "orderer1"} {
		assertNoError(t, DuplicateOrdererSubdomainFn(spec.Orderer{Subdomain: subdomain}, "Org1", seen))
	}
	assertValidationError(t, DuplicateOrdererSubdomainFn(spec.Orderer{Subdomain: "orderer0"}, "Org1", seen), RuleOrdererSubdomainDuplicate, "Duplicate Orderer Subdomain", "duplicate orderer subdomain in organization Org1: orderer0")
}

func TestConfigOrdererSubdomainUniqueness(t *testing.T) {
	for _, test := range []struct {
		name             string
		sameOrganization bool
		want             int
	}{
		{name: "duplicate within organization", sameOrganization: true, want: 1},
		{name: "reuse across organizations", want: 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			configuration := spec.Config{Organizations: []spec.Organization{
				{Name: "Org1", Orderers: []spec.Orderer{{Name: "Orderer0", Subdomain: "orderer"}}},
				{Name: "Org2"},
			}}
			index := 1
			if test.sameOrganization {
				index = 0
			}
			configuration.Organizations[index].Orderers = append(configuration.Organizations[index].Orderers, spec.Orderer{Name: "Orderer1", Subdomain: "orderer"})
			count := 0
			for _, err := range Errors(Config(configuration)) {
				if err.RuleID == RuleOrdererSubdomainDuplicate {
					count++
				}
			}
			if count != test.want {
				t.Fatalf("got %d duplicate subdomain errors, want %d", count, test.want)
			}
		})
	}
}

func TestEmptyOrdererSubdomainFn(t *testing.T) {
	orderer := spec.Orderer{Name: "orderer0"}
	assertValidationError(t, EmptyOrdererSubdomainFn(orderer, "Org1"), RuleOrdererSubdomainRequired, "Empty Orderer Subdomain", "subdomain of the orderer orderer0 of the organization Org1 is undefined")
	orderer.Subdomain = "orderer0"
	assertNoError(t, EmptyOrdererSubdomainFn(orderer, "Org1"))
}

func TestInvalidOrdererVersionFn(t *testing.T) {
	tests := []struct {
		name              string
		version           string
		channelCapability string
		ordererCapability string
		minimum           string
	}{
		{name: "orderer capability is stricter", version: "2.4.0", channelCapability: "V2_0", ordererCapability: "V2_5", minimum: "2.5.0"},
		{name: "channel capability is stricter", version: "2.5.0", channelCapability: "V3_0", ordererCapability: "V2_0", minimum: "3.0.0"},
		{name: "equal capabilities", version: "2.4.0", channelCapability: "V2_5", ordererCapability: "V2_5", minimum: "2.5.0"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assertValidationError(t, InvalidOrdererVersionFn(spec.Orderer{Version: test.version}, "Org1", test.channelCapability, test.ordererCapability), RuleOrdererVersionInvalid, "Invalid Orderer Version", "orderer version of org Org1 invalid: version "+test.version+" is lower than required "+test.minimum)
		})
	}

	for _, version := range []string{"", "2.5.0", "3.0.0"} {
		t.Run("valid "+version, func(t *testing.T) {
			assertNoError(t, InvalidOrdererVersionFn(spec.Orderer{Version: version}, "Org1", "V2_0", "V2_5"))
		})
	}
}
