//go:build integration

package integration_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gca-research-group/fabric-network-orchestrator/internal/application"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/compose"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/config"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/executor"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/membership"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/network"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/spec"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/validate"
	cb "github.com/hyperledger/fabric-protos-go-apiv2/common"
	"github.com/hyperledger/fabric/common/policydsl"
	"google.golang.org/protobuf/proto"
)

// Explicit opt-in: these tests create containers, download images, and deploy chaincode.
func TestPolicyRuntime(t *testing.T) {
	if os.Getenv("FNO_POLICY_INTEGRATION") != "1" {
		t.Skip("set FNO_POLICY_INTEGRATION=1 with Docker Linux containers available")
	}
	exec := &executor.DefaultExecutor{}
	if _, err := exec.OutputCommand("docker", "info"); err != nil {
		t.Fatal(err)
	}
	for _, scenario := range []string{"legacy", "organisation-application", "organisation-orderer", "profile", "profile-isolation", "endorsement"} {
		t.Run(scenario, func(t *testing.T) {
			cfg, err := config.LoadConfigFromPath("../samples/network-with-policies.yml")
			if err != nil {
				t.Fatal(err)
			}
			cfg.Output, cfg.Network = t.TempDir(), "fno-policy-integration"
			for i := range cfg.Channels {
				cfg.Channels[i].Chaincodes = nil
			}
			for i := range cfg.Organizations {
				cfg.Organizations[i].Policies = spec.OrganizationPolicies{}
			}
			cfg.Profiles[0].Policies = spec.ProfilePolicies{}
			signature := func(rule string) spec.Policy { return spec.Policy{Type: spec.Signature, Rule: rule} }
			implicit := func(rule string) spec.Policy { return spec.Policy{Type: spec.ImplicitMeta, Rule: rule} }
			switch scenario {
			case "organisation-application":
				cfg.Organizations[0].Policies.Application = spec.Policies{"Writers": signature("OR('Org1MSP.admin', 'Org1MSP.client')")}
			case "organisation-orderer":
				cfg.Organizations[0].Policies.Orderer = spec.Policies{"Readers": signature("OR('Org1OrdererMSP.admin', 'Org1OrdererMSP.orderer')")}
			case "profile", "profile-isolation", "endorsement":
				cfg.Profiles[0].Policies.Application = spec.Policies{"Endorsement": implicit("ALL Endorsement"), "LifecycleEndorsement": implicit("ALL Endorsement")}
			}
			if scenario == "profile-isolation" {
				cfg.Profiles = append(cfg.Profiles, spec.Profile{Name: "Flexible", Organizations: []string{"Org1", "Org2"}, Policies: spec.ProfilePolicies{Application: spec.Policies{"Endorsement": implicit("ANY Endorsement")}}})
				cfg.Channels = append(cfg.Channels, spec.Channel{Name: "flexiblechannel", Profile: "Flexible"})
			}
			if scenario == "endorsement" {
				path, err := filepath.Abs("../samples/chaincodes/go/asset-go")
				if err != nil {
					t.Fatal(err)
				}
				cfg.Channels[0].Chaincodes = []spec.Chaincode{{Name: "asset", Path: path, Version: "1.0"}}
			}
			config.ApplyDefaults(cfg)
			if err := validate.Config(*cfg); err != nil {
				t.Fatal(err)
			}
			workflow := application.NewWorkflows(exec)
			t.Cleanup(func() {
				if err := workflow.StopNetwork(cfg); err != nil {
					t.Errorf("cleanup containers: %v", err)
				}
			})
			if err := workflow.Deploy(cfg); err != nil {
				t.Fatal(err)
			}
			for _, channel := range cfg.Channels {
				verifyChannelPolicies(t, cfg, channel, exec)
			}
			if scenario == "endorsement" {
				verifyEndorsementEnforcement(t, cfg, exec)
			}
		})
	}
}

func verifyChannelPolicies(t *testing.T, cfg *config.Config, channel spec.Channel, exec *executor.DefaultExecutor) {
	t.Helper()
	container := compose.ResolveToolsContainerName(cfg.Organizations[0])
	address, ca := network.ResolveOrdererTLSConnection(cfg.Organizations)
	_, err := exec.OutputCommand("docker", "exec", container, "peer", "channel", "fetch", "config", "/tmp/policy.block", "--channelID", channel.Name, "--orderer", address, "--tls", "--cafile", ca)
	if err != nil {
		t.Fatal(err)
	}
	data, err := exec.OutputCommand("docker", "exec", container, "cat", "/tmp/policy.block")
	if err != nil {
		t.Fatal(err)
	}
	block, envelope, payload, configuration := &cb.Block{}, &cb.Envelope{}, &cb.Payload{}, &cb.ConfigEnvelope{}
	for _, step := range []struct {
		data    func() []byte
		message proto.Message
	}{
		{func() []byte { return data }, block},
		{func() []byte { return block.Data.Data[0] }, envelope},
		{func() []byte { return envelope.Payload }, payload},
		{func() []byte { return payload.Data }, configuration},
	} {
		if err := proto.Unmarshal(step.data(), step.message); err != nil {
			t.Fatal(err)
		}
	}
	root := configuration.Config.ChannelGroup
	var profile spec.Profile
	for _, candidate := range cfg.Profiles {
		if candidate.Name == channel.Profile {
			profile = candidate
		}
	}
	assertRuntimePolicies(t, root, profile.Policies.Channel)
	assertRuntimePolicies(t, root.Groups["Application"], profile.Policies.Application)
	assertRuntimePolicies(t, root.Groups["Orderer"], profile.Policies.Orderer)
	for _, org := range membership.ApplicationOrganizations(*cfg, profile) {
		assertRuntimePolicies(t, root.Groups["Application"].Groups[org.Name], org.Policies.Application)
	}
	for _, org := range membership.OrdererOrganizations(*cfg) {
		assertRuntimePolicies(t, root.Groups["Orderer"].Groups[org.Name+"Orderer"], org.Policies.Orderer)
	}
}

func assertRuntimePolicies(t *testing.T, group *cb.ConfigGroup, policies spec.Policies) {
	t.Helper()
	if group == nil {
		t.Fatal("expected channel configuration group missing")
	}
	for name, expected := range policies {
		actual := group.Policies[name]
		if actual == nil {
			t.Fatalf("policy %s missing from live channel", name)
		}
		if expected.Type == spec.Signature {
			want, err := policydsl.FromString(expected.Rule)
			if err != nil {
				t.Fatal(err)
			}
			got := &cb.SignaturePolicyEnvelope{}
			if actual.Policy.Type != int32(cb.Policy_SIGNATURE) || proto.Unmarshal(actual.Policy.Value, got) != nil || !proto.Equal(want, got) {
				t.Fatalf("live Signature policy %s differs", name)
			}
		} else {
			got := &cb.ImplicitMetaPolicy{}
			if actual.Policy.Type != int32(cb.Policy_IMPLICIT_META) || proto.Unmarshal(actual.Policy.Value, got) != nil || got.Rule.String()+" "+got.SubPolicy != expected.Rule {
				t.Fatalf("live ImplicitMeta policy %s differs", name)
			}
		}
	}
}

func verifyEndorsementEnforcement(t *testing.T, cfg *config.Config, exec *executor.DefaultExecutor) {
	t.Helper()
	address, ca := network.ResolveOrdererTLSConnection(cfg.Organizations)
	peers := network.ResolvePeersTLSConnection(cfg.Organizations)
	container := compose.ResolveToolsContainerName(cfg.Organizations[0])
	for _, count := range []int{2, 1} {
		id := fmt.Sprintf("policy-%d-%d", time.Now().UnixNano(), count)
		args := []string{"exec", container, "peer", "chaincode", "invoke", "-C", cfg.Channels[0].Name, "-n", "asset", "-c", fmt.Sprintf(`{"Args":["CreateAsset","%s","owner","1"]}`, id), "--orderer", address, "--tls", "--cafile", ca, "--waitForEvent", "--waitForEventTimeout", "60s"}
		for _, peer := range peers[:count] {
			args = append(args, "--peerAddresses", peer[0], "--tlsRootCertFiles", peer[1])
		}
		_, err := exec.OutputCommand("docker", args...)
		if count == 2 && err != nil {
			t.Fatalf("two-org endorsement failed: %v", err)
		}
		if count == 1 && (err == nil || !strings.Contains(err.Error(), "ENDORSEMENT_POLICY_FAILURE")) {
			t.Fatalf("expected endorsement rejection, got %v", err)
		}
		query := []string{"exec", container, "peer", "chaincode", "query", "-C", cfg.Channels[0].Name, "-n", "asset", "-c", fmt.Sprintf(`{"Args":["ReadAsset","%s"]}`, id)}
		_, queryErr := exec.OutputCommand("docker", query...)
		if (count == 2 && queryErr != nil) || (count == 1 && queryErr == nil) {
			t.Fatalf("ledger state contradicts endorsement result: %v", queryErr)
		}
	}
}
