package config

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/spec"
	"gopkg.in/yaml.v3"
)

func TestPolicyEncodingsAndDefaults(t *testing.T) {
	base := getValidBaseConfig()
	base.Organizations[0].Policies.Application = spec.Policies{"Writers": {Type: spec.Signature, Rule: "OR('Org1MSP.admin')"}}
	base.Profiles[0].Policies.Application = spec.Policies{"JointApproval": {Type: spec.Signature, Rule: "AND('Org1MSP.admin')"}}
	var reference *Config
	for _, encoding := range []struct {
		name    string
		marshal func(any) ([]byte, error)
	}{
		{".yaml", yaml.Marshal}, {".json", json.Marshal}, {".toml", toml.Marshal},
	} {
		data, err := encoding.marshal(base)
		if err != nil {
			t.Fatal(err)
		}
		loaded, err := loadConfig(data, encoding.name)
		if err != nil {
			t.Fatalf("%s: %v", encoding.name, err)
		}
		if reference != nil && (!reflect.DeepEqual(reference.Organizations[0].Policies, loaded.Organizations[0].Policies) || !reflect.DeepEqual(reference.Profiles[0].Policies, loaded.Profiles[0].Policies)) {
			t.Fatalf("%s decoded differently", encoding.name)
		}
		reference = loaded
	}
	org := reference.Organizations[0]
	if org.Policies.Application["Writers"].Rule != "OR('Org1MSP.admin')" || org.Policies.Orderer["Writers"].Rule != "OR('Org1OrdererMSP.member')" {
		t.Fatal("organisation policy scopes leaked")
	}
	if len(org.Policies.Application) != 4 || len(org.Policies.Orderer) != 3 || len(reference.Profiles[0].Policies.Application) != 6 {
		t.Fatal("defaults or custom policy missing")
	}
}

func TestPolicyDefaultIsolationAndEmptyCollections(t *testing.T) {
	cfg := getValidBaseConfig()
	cfg.Profiles = append(cfg.Profiles, cfg.Profiles[0])
	cfg.Profiles[0].Policies.Application = spec.Policies{"Endorsement": {Type: spec.ImplicitMeta, Rule: "ALL Endorsement"}}
	cfg.Profiles[1].Policies.Application = spec.Policies{}
	setUpDefaultValues(&cfg)
	if cfg.Profiles[1].Policies.Application["Endorsement"].Rule != "ANY Endorsement" {
		t.Fatal("profile defaults changed")
	}
	cfg.Profiles[0].Policies.Application["Readers"] = spec.Policy{}
	if cfg.Profiles[1].Policies.Application["Readers"].Rule != "ANY Readers" {
		t.Fatal("shared mutable policy map")
	}
	if cfg.Profiles[0].Policies.Orderer["BlockValidation"].Rule != "ANY Writers" {
		t.Fatal("BlockValidation missing")
	}
}

func TestIncompletePolicyDoesNotInheritType(t *testing.T) {
	cfg := getValidBaseConfig()
	cfg.Profiles[0].Policies.Application = spec.Policies{"Admins": {Rule: "ALL Admins"}}
	data, _ := yaml.Marshal(cfg)
	_, err := LoadConfigFromYAML(data)
	if err == nil || !strings.Contains(err.Error(), "policy.type.required") {
		t.Fatalf("got %v", err)
	}
}

func TestDuplicatePolicyKeys(t *testing.T) {
	for _, test := range []struct{ extension, input string }{
		{".json", `{"profiles":[{"policies":{"application":{"Admins":{"type":"Signature"},"Admins":{"type":"Signature"}}}}]}`},
		{".yaml", "profiles:\n- policies:\n    application:\n      Admins: {type: Signature}\n      Admins: {type: Signature}\n"},
		{".toml", "[[profiles]]\n[profiles.policies.application.Admins]\ntype='Signature'\n[profiles.policies.application.Admins]\ntype='Signature'\n"},
	} {
		_, err := loadConfig([]byte(test.input), test.extension)
		if err == nil || !strings.Contains(err.Error(), "parsing config file") {
			t.Fatalf("%s duplicate accepted: %v", test.extension, err)
		}
	}
}
