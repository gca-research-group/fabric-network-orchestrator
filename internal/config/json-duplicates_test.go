package config

import (
	"strings"
	"testing"
)

func TestJSONPolicyDuplicates(t *testing.T) {
	for _, tc := range []struct{ name, input, location string }{
		{"organisation", `{"organizations":[{"policies":{"application":{"Admins":{},"Admins":{}}}}]}`, "organizations.0.policies.application"},
		{"profile orderer", `{"profiles":[{"policies":{"orderer":{"Admins":{},"Admins":{}}}}]}`, "profiles.0.policies.orderer"},
		{"profile channel", `{"profiles":[{"policies":{"channel":{"Readers":{},"Readers":{}}}}]}`, "profiles.0.policies.channel"},
		{"duplicate scope", `{"policies":{"application":{},"application":{}}}`, "policies"},
		{"duplicate field", `{"policies":{"application":{"Admins":{"type":"Signature","type":"ImplicitMeta"}}}}`, "policies.application.Admins"},
		{"escaped key", `{"policies":{"application":{"Admins":{},"\u0041dmins":{}}}}`, "policies.application"},
		{"later sibling", `{"profiles":[{"policies":{"application":{"Readers":{},"Writers":{}}}},{"policies":{"orderer":{"Admins":{},"Admins":{}}}}]}`, "profiles.1.policies.orderer"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := rejectDuplicateJSONPolicies([]byte(tc.input))
			if err == nil || !strings.Contains(err.Error(), "duplicate policy key") || !strings.Contains(err.Error(), tc.location) {
				t.Fatalf("expected contextual duplicate policy error, got %v", err)
			}
		})
	}
}

func TestJSONPolicyDuplicateCheckPreservesUnrelatedKeys(t *testing.T) {
	for _, input := range []string{
		`{"network":"first","network":"last"}`,
		`{"policies":{"application":{"Admins":{}},"orderer":{"Admins":{}}}}`,
		`{"organizations":[{"policies":{"application":{"Admins":{}}}},{"policies":{"application":{"Admins":{}}}}]}`,
		`{"policies":{"application":{"Admins":{"rule":"OR('Org1MSP.admin')"}}},"other":{"name":1,"name":2}}`,
		`{"policies":{},"values":[null,true,1,"text",{},[]]}`,
	} {
		if err := rejectDuplicateJSONPolicies([]byte(input)); err != nil {
			t.Fatalf("valid JSON rejected: %s: %v", input, err)
		}
	}
}

func TestJSONPolicyDuplicateCheckRejectsMalformedInput(t *testing.T) {
	for _, input := range []string{"", `{`, `{"policies":`, `{"policies":[}`, `{"policies":{}} {}`, `{"policies":{}} trailing`} {
		if err := rejectDuplicateJSONPolicies([]byte(input)); err == nil {
			t.Fatalf("malformed JSON accepted: %q", input)
		}
	}
}
