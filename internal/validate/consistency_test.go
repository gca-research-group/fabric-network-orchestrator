package validate

import (
	"github.com/gca-research-group/fabric-network-orchestrator/internal/spec"
	"testing"
)

func TestInvalidRulesRejectEmptyValues(t *testing.T) {
	for _, value := range []string{"", " ", "\t\n"} {
		for name, err := range map[string]error{
			"network": InvalidNetworkNameFn(spec.Config{Network: value}),
			"domain":  InvalidDomainFn(spec.Organization{Domain: value}),
			"channel": InvalidChannelNameFn(spec.Channel{Name: value}),
		} {
			if err == nil {
				t.Errorf("%s accepts blank %q", name, value)
			}
		}
	}
}

func TestRequiredStringsRejectWhitespace(t *testing.T) {
	for name, err := range map[string]error{
		"organization":      EmptyOrganizationNameFn(spec.Organization{Name: " \t"}, 0),
		"peer name":         EmptyPeerNameFn(spec.Peer{Name: " "}, 0, "Org1"),
		"peer subdomain":    EmptyPeerSubdomainFn(spec.Peer{Subdomain: " "}, "Org1"),
		"orderer name":      EmptyOrdererNameFn(spec.Orderer{Name: " "}, 0, "Org1"),
		"orderer subdomain": EmptyOrdererSubdomainFn(spec.Orderer{Subdomain: " "}, "Org1"),
		"profile":           EmptyProfileNameFn(spec.Profile{Name: " "}, 0),
		"channel profile":   EmptyChannelProfileFn(spec.Channel{Profile: " "}),
		"chaincode name":    EmptyChaincodeNameFn(spec.Chaincode{Name: " "}, 0),
		"chaincode path":    EmptyChaincodePathFn(spec.Chaincode{Path: " "}, 0),
		"chaincode version": EmptyChaincodeVersionFn(spec.Chaincode{Version: " "}, 0),
	} {
		if err == nil {
			t.Errorf("%s accepts whitespace", name)
		}
	}
}

func TestBinaryVersionSyntax(t *testing.T) {
	for _, version := range []string{"999oops", "3.0.0oops", "3.0.0.1", "3..0", "3.-1.0", " 3.0.0", "999999999999999999999999.0.0"} {
		if err := validateBinary(version, "2.5.0"); err == nil {
			t.Errorf("accepted malformed version %q", version)
		}
	}
	for _, version := range []string{"", "3", "3.0", "3.0.0", "2.5.15"} {
		if err := validateBinary(version, "2.5.0"); err != nil {
			t.Errorf("valid version %q: %v", version, err)
		}
	}
}

func TestDuplicateChecksIgnoreBlankNames(t *testing.T) {
	for _, blank := range []string{"", " ", "\t"} {
		seen := map[string]struct{}{blank: {}}
		if err := DuplicateOrganizationNameFn(spec.Organization{Name: blank}, seen); err != nil {
			t.Fatal(err)
		}
		if err := DuplicatePeerNameFn(spec.Peer{Name: blank}, "Org1", seen); err != nil {
			t.Fatal(err)
		}
	}
	if err := UndefinedChannelProfileFn(spec.Channel{Profile: " "}, map[string]struct{}{}); err != nil {
		t.Fatal("blank profile should only fail its required rule", err)
	}
}
