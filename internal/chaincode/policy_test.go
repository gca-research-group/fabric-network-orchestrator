package chaincode

import (
	"errors"
	"strings"
	"testing"

	"github.com/gca-research-group/fabric-network-orchestrator/internal/config"
)

type lifecycleExecutor struct {
	commands []string
	fail     string
}

func (e *lifecycleExecutor) ExecCommand(string, ...string) error { return nil }
func (e *lifecycleExecutor) OutputCommand(name string, args ...string) ([]byte, error) {
	command := strings.Join(append([]string{name}, args...), " ")
	e.commands = append(e.commands, command)
	if e.fail != "" && strings.Contains(command, e.fail) {
		return nil, errors.New("Fabric policy evaluation failed")
	}
	switch {
	case strings.Contains(command, "checkcommitreadiness"):
		return []byte(`{"approvals":{"Org1MSP":false,"Org2MSP":false}}`), nil
	case strings.Contains(command, "queryapproved"):
		return []byte(`{"sequence":1}`), nil
	case strings.Contains(command, "querycommitted"):
		return []byte(`{"sequence":0}`), nil
	default:
		return []byte("package-id"), nil
	}
}

func lifecycleConfig() *config.Config {
	return &config.Config{
		Organizations: []config.Organization{
			{Name: "Outside", Domain: "outside.example.com", Orderers: []config.Orderer{{Subdomain: "orderer", Port: 7050}}},
			{Name: "Org1", Domain: "org1.example.com", Peers: []config.Peer{{Subdomain: "peer0", Port: 7051}}},
			{Name: "Org2", Domain: "org2.example.com", Peers: []config.Peer{{Subdomain: "peer0", Port: 7051}}},
		},
		Profiles: []config.Profile{{Name: "Default", Organizations: []string{"Org1", "Org2"}}},
		Channels: []config.Channel{{Name: "testchannel", Profile: "Default", Chaincodes: []config.Chaincode{{Name: "asset", Path: "asset", Version: "1.0"}}}},
	}
}

func TestLifecyclePreservesPolicyFlagsAndChannelTargets(t *testing.T) {
	for _, mode := range []string{"default", "signature", "channel"} {
		t.Run(mode, func(t *testing.T) {
			cfg := lifecycleConfig()
			chaincode := &cfg.Channels[0].Chaincodes[0]
			if mode == "signature" {
				chaincode.SignaturePolicy = "AND('Org1MSP.peer', 'Org2MSP.peer')"
			}
			if mode == "channel" {
				chaincode.ChannelConfigPolicy = "/Channel/Application/JointApproval"
			}
			executor := &lifecycleExecutor{}
			deployment := NewChaincode(cfg, executor)
			if err := deployment.Approve(); err != nil {
				t.Fatal(err)
			}
			if err := deployment.Commit(); err != nil {
				t.Fatal(err)
			}
			approvals, commits := 0, 0
			for _, command := range executor.commands {
				if strings.Contains(command, "tools.outside") {
					t.Fatalf("used nonparticipating submitter: %s", command)
				}
				if !strings.Contains(command, "approveformyorg") && !strings.Contains(command, "chaincode commit ") && !strings.Contains(command, "checkcommitreadiness") {
					continue
				}
				if strings.Contains(command, "approveformyorg") {
					approvals++
				}
				if strings.Contains(command, "chaincode commit ") {
					commits++
					if !strings.Contains(command, "peer0.org1.example.com") || !strings.Contains(command, "peer0.org2.example.com") {
						t.Fatal("missing participating endorsement targets")
					}
				}
				switch mode {
				case "default":
					if strings.Contains(command, "--signature-policy") || strings.Contains(command, "--channel-config-policy") {
						t.Fatal("overrode Fabric policy defaults")
					}
				case "signature":
					if !strings.Contains(command, "--signature-policy "+chaincode.SignaturePolicy) {
						t.Fatal("explicit signature policy lost")
					}
				case "channel":
					if !strings.Contains(command, "--channel-config-policy /Channel/Application/JointApproval") {
						t.Fatal("named policy reference lost")
					}
				}
			}
			if approvals != 2 || commits != 1 {
				t.Fatalf("approvals=%d commits=%d", approvals, commits)
			}
		})
	}
}

func TestLifecycleReportsPolicyFailures(t *testing.T) {
	for _, operation := range []string{"checkcommitreadiness", "approveformyorg", "chaincode commit "} {
		cfg := lifecycleConfig()
		deployment := NewChaincode(cfg, &lifecycleExecutor{fail: operation})
		var err error
		if operation == "chaincode commit " {
			err = deployment.Commit()
		} else {
			err = deployment.Approve()
		}
		if err == nil || !strings.Contains(err.Error(), "Fabric policy evaluation failed") || !strings.Contains(err.Error(), "testchannel") || !strings.Contains(err.Error(), "asset") {
			t.Fatalf("%s: %v", operation, err)
		}
	}
}
