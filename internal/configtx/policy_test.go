package configtx

import (
	"os"
	"reflect"
	"testing"

	"github.com/gca-research-group/fabric-network-orchestrator/internal/config"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/spec"
	"gopkg.in/yaml.v3"
)

func artifactConfig(t *testing.T) *config.Config {
	t.Helper()
	cfg, err := config.LoadConfigFromYAML([]byte(`output: output/test
network: test
capabilities: {channel: V2_0, orderer: V2_0, application: V2_0}
organizations:
- name: Org1
  domain: org1.example.org
  orderers: [{name: Orderer, subdomain: orderer}]
  peers: [{name: Peer0, subdomain: peer0}]
profiles:
- name: Default
  organizations: [Org1]
channels:
- {name: defaultchannel, profile: Default}
`))
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func artifactMap(t *testing.T, cfg *config.Config) map[string]any {
	t.Helper()
	node, err := NewBuilder(cfg).Build()
	if err != nil {
		t.Fatal(err)
	}
	data, err := node.ToBytes()
	if err != nil {
		t.Fatal(err)
	}
	var result map[string]any
	if err := yaml.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func object(t *testing.T, value any) map[string]any {
	t.Helper()
	result, ok := value.(map[string]any)
	if !ok {
		t.Fatalf("expected map, got %T", value)
	}
	return result
}

func TestPoliciesGeneratedInAllScopesAndIsolated(t *testing.T) {
	cfg := artifactConfig(t)
	cfg.Profiles = append(cfg.Profiles, spec.Profile{Name: "Other", Organizations: []string{"Org1"}, Consensus: cfg.Profiles[0].Consensus})
	config.ApplyDefaults(cfg)
	cfg.Organizations[0].Policies.Application["Writers"] = spec.Policy{Type: spec.Signature, Rule: "OR('Org1MSP.admin')"}
	cfg.Organizations[0].Policies.Orderer["Admins"] = spec.Policy{Type: spec.Signature, Rule: "OR('Org1OrdererMSP.member')"}
	cfg.Profiles[0].Policies.Channel["Admins"] = spec.Policy{Type: spec.ImplicitMeta, Rule: "ALL Admins"}
	cfg.Profiles[0].Policies.Orderer["Admins"] = spec.Policy{Type: spec.ImplicitMeta, Rule: "ALL Admins"}
	rule := "AND('Org1MSP.admin', OR('Org1MSP.peer', 'Org1MSP.client'))"
	cfg.Profiles[0].Policies.Application["JointApproval"] = spec.Policy{Type: spec.Signature, Rule: rule}
	cfg.Profiles[0].Policies.Application["Endorsement"] = spec.Policy{Type: spec.ImplicitMeta, Rule: "ALL Endorsement"}
	cfg.Channels = append(cfg.Channels, spec.Channel{Name: "secondchannel", Profile: "Default"})
	result := artifactMap(t, cfg)
	profiles := object(t, result["Profiles"])
	first, other := object(t, profiles["Default"]), object(t, profiles["Other"])
	policies := func(group map[string]any) map[string]any { return object(t, group["Policies"]) }
	ruleOf := func(group map[string]any, name string) any { return object(t, policies(group)[name])["Rule"] }
	if ruleOf(first, "Admins") != "ALL Admins" || ruleOf(other, "Admins") != "ANY Admins" {
		t.Fatal("channel policy leaked")
	}
	app, otherApp := object(t, first["Application"]), object(t, other["Application"])
	if ruleOf(app, "JointApproval") != rule || ruleOf(app, "Endorsement") != "ALL Endorsement" || ruleOf(otherApp, "Endorsement") != "ANY Endorsement" {
		t.Fatal("application policy lost or leaked")
	}
	if _, ok := policies(otherApp)["JointApproval"]; ok {
		t.Fatal("custom policy leaked")
	}
	orderer := object(t, first["Orderer"])
	if ruleOf(orderer, "Admins") != "ALL Admins" || ruleOf(orderer, "BlockValidation") != "ANY Writers" {
		t.Fatal("ordering defaults lost")
	}
	orgs := result["Organizations"].([]any)
	orderingOrg, appOrg := object(t, orgs[0]), object(t, orgs[1])
	if orderingOrg["ID"] != "Org1OrdererMSP" || appOrg["ID"] != "Org1MSP" {
		t.Fatal("MSP identifiers changed")
	}
	if ruleOf(appOrg, "Writers") != "OR('Org1MSP.admin')" || ruleOf(orderingOrg, "Writers") != "OR('Org1OrdererMSP.member')" || ruleOf(orderingOrg, "Admins") != "OR('Org1OrdererMSP.member')" {
		t.Fatal("organisation policies mixed")
	}
	before := cfg.Profiles[1].Policies.Application["Endorsement"]
	artifactMap(t, cfg)
	if cfg.Profiles[1].Policies.Application["Endorsement"] != before {
		t.Fatal("rendering mutated configuration")
	}
}

func TestLegacyEffectiveConfigurationPreserved(t *testing.T) {
	cfg := artifactConfig(t)
	legacy, err := os.ReadFile("../application/testdata/artifacts/configtx-legacy.yml")
	if err != nil {
		t.Fatal(err)
	}
	var old map[string]any
	if err := yaml.Unmarshal(legacy, &old); err != nil {
		t.Fatal(err)
	}
	current := artifactMap(t, cfg)
	// Ignore incidental node settings supplied by the legacy fixture; compare all
	// effective policies in both organisation roles and the profile hierarchy.
	for i, oldOrg := range old["Organizations"].([]any) {
		previous, next := object(t, oldOrg), object(t, current["Organizations"].([]any)[i])
		if !reflect.DeepEqual(previous["Policies"], next["Policies"]) || previous["ID"] != next["ID"] {
			t.Fatal("legacy organisation identity/policies changed")
		}
	}
	previous := object(t, object(t, old["Profiles"])["Default"])
	next := object(t, object(t, current["Profiles"])["Default"])
	if !reflect.DeepEqual(previous["Policies"], next["Policies"]) {
		t.Fatal("legacy channel policies changed")
	}
	for _, group := range []string{"Application", "Orderer"} {
		if !reflect.DeepEqual(object(t, previous[group])["Policies"], object(t, next[group])["Policies"]) {
			t.Fatalf("legacy %s policies changed", group)
		}
	}
}

func TestConfiguredAnchorPortUsedWithoutRendererDefaults(t *testing.T) {
	for _, port := range []int{7051, 8051} {
		cfg := artifactConfig(t)
		if cfg.Organizations[0].Peers[0].Port != 7051 {
			t.Fatal("loader did not supply the omitted peer port")
		}
		cfg.Organizations[0].Peers[0].Port = port
		result := artifactMap(t, cfg)
		appOrg := object(t, result["Organizations"].([]any)[1])
		anchor := object(t, appOrg["AnchorPeers"].([]any)[0])
		if anchor["Port"] != port || anchor["Host"] != "peer0.org1.example.org" {
			t.Fatalf("anchor does not use configured port %d: %v", port, anchor)
		}
	}
}
