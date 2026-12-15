package chaincode

import (
	"errors"
	"strings"
	"testing"
)

type approvedSequenceExecutor struct {
	lifecycleExecutor
	response   []byte
	queryError error
}

func (e *approvedSequenceExecutor) OutputCommand(name string, args ...string) ([]byte, error) {
	command := strings.Join(args, " ")
	if strings.Contains(command, "queryapproved") {
		e.commands = append(e.commands, command)
		return e.response, e.queryError
	}
	return e.lifecycleExecutor.OutputCommand(name, args...)
}

func TestQueryApprovedSequenceDistinguishesAbsenceAndFailure(t *testing.T) {
	missing := "Error: query failed with status: 500 - failed to invoke backing implementation of 'QueryApprovedChaincodeDefinition': could not fetch approved chaincode definition (name: 'asset', sequence: '0') on channel 'testchannel'"
	connectionFailure := errors.New("connection refused")
	for _, tc := range []struct {
		name, response string
		queryError     error
		sequence       int
		wantError      bool
	}{
		{name: "approved", response: `{"sequence":7}`, sequence: 7},
		{name: "missing", queryError: errors.New(missing)},
		{name: "legacy missing", queryError: errors.New(strings.Replace(missing, "failed to invoke backing implementation of 'QueryApprovedChaincodeDefinition': ", "", 1))},
		{name: "missing at committed sequence", queryError: errors.New(strings.Replace(missing, "sequence: '0'", "sequence: '4'", 1))},
		{name: "connection", queryError: connectionFailure, wantError: true},
		{name: "permission", queryError: errors.New("access denied"), wantError: true},
		{name: "container missing", queryError: errors.New("container not found"), wantError: true},
		{name: "other chaincode", queryError: errors.New(strings.Replace(missing, "'asset'", "'other'", 1)), wantError: true},
		{name: "other channel", queryError: errors.New(strings.Replace(missing, "'testchannel'", "'otherchannel'", 1)), wantError: true},
		{name: "storage failure", queryError: errors.New(missing + ": storage unavailable"), wantError: true},
		{name: "malformed JSON", response: `{`, wantError: true},
		{name: "empty output", wantError: true},
		{name: "missing sequence field", response: `{}`, wantError: true},
		{name: "null sequence", response: `{"sequence":null}`, wantError: true},
		{name: "zero sequence", response: `{"sequence":0}`, wantError: true},
		{name: "negative sequence", response: `{"sequence":-1}`, wantError: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := lifecycleConfig()
			executor := &approvedSequenceExecutor{response: []byte(tc.response), queryError: tc.queryError}
			sequence, err := NewChaincode(cfg, executor).QueryCurrentApprovedSequence(cfg.Organizations[1], "testchannel", "asset")
			if sequence != tc.sequence || (err != nil) != tc.wantError {
				t.Fatalf("sequence=%d, err=%v", sequence, err)
			}
			if tc.wantError {
				if !strings.Contains(err.Error(), "asset") || !strings.Contains(err.Error(), "testchannel") || !strings.Contains(err.Error(), "Org1") {
					t.Fatalf("query error lost context: %v", err)
				}
				if tc.queryError != nil && !errors.Is(err, tc.queryError) {
					t.Fatal("query error was not wrapped")
				}
			}
		})
	}
}

func TestMissingApprovalStartsAtSequenceOne(t *testing.T) {
	cfg := lifecycleConfig()
	organization := cfg.Organizations[1]
	missing := errors.New("Error: query failed with status: 500 - could not fetch approved chaincode definition (name: 'asset', sequence: '0') on channel 'testchannel'")
	executor := &approvedSequenceExecutor{queryError: missing}
	deployment := NewChaincode(cfg, executor)
	sequence, err := deployment.NextApprovalSequence(organization, "testchannel", "asset")
	if err != nil || sequence != "1" {
		t.Fatalf("sequence=%s, err=%v", sequence, err)
	}
	_, err = deployment.IsChaincodeApproved(organization, "testchannel", cfg.Channels[0].Chaincodes[0], "1.0")
	if err != nil {
		t.Fatal(err)
	}
	foundReadiness := false
	for _, command := range executor.commands {
		if strings.Contains(command, "checkcommitreadiness") {
			foundReadiness = true
			if !strings.Contains(command, "--sequence 1 ") {
				t.Fatalf("readiness used invalid sequence: %s", command)
			}
		}
	}
	if !foundReadiness {
		t.Fatal("readiness was not checked")
	}
}

func TestApprovedSequenceFailureStopsLifecycleCallers(t *testing.T) {
	for _, operation := range []string{"readiness", "next approval", "committed", "commit"} {
		t.Run(operation, func(t *testing.T) {
			cfg := lifecycleConfig()
			queryError := errors.New("peer unavailable")
			executor := &approvedSequenceExecutor{queryError: queryError}
			deployment := NewChaincode(cfg, executor)
			organization := cfg.Organizations[1]
			var err error
			switch operation {
			case "readiness":
				_, err = deployment.IsChaincodeApproved(organization, "testchannel", cfg.Channels[0].Chaincodes[0], "1.0")
			case "next approval":
				_, err = deployment.NextApprovalSequence(organization, "testchannel", "asset")
			case "committed":
				_, err = deployment.IsChaincodeCommitted(organization, "testchannel", "asset", "1.0")
			case "commit":
				err = deployment.Commit()
			default:
				t.Fatalf("unknown operation %s", operation)
			}
			if !errors.Is(err, queryError) {
				t.Fatalf("query failure was swallowed: %v", err)
			}
			for _, command := range executor.commands {
				if strings.Contains(command, "checkcommitreadiness") || strings.Contains(command, "approveformyorg") || strings.Contains(command, "chaincode commit ") {
					t.Fatalf("operation continued after failed query: %s", command)
				}
			}
		})
	}
}

func TestCommitStopsWhenNoApprovedDefinitionExists(t *testing.T) {
	executor := &approvedSequenceExecutor{queryError: errors.New("Error: query failed with status: 500 - could not fetch approved chaincode definition (name: 'asset', sequence: '0') on channel 'testchannel'")}
	err := NewChaincode(lifecycleConfig(), executor).Commit()
	if err == nil || !strings.Contains(err.Error(), "no approved definition") {
		t.Fatalf("missing approval did not stop commit: %v", err)
	}
	for _, command := range executor.commands {
		if strings.Contains(command, "chaincode commit ") {
			t.Fatalf("submitted commit without an approval: %s", command)
		}
	}
}

func TestApprovalStopsOnApprovedSequenceQueryFailure(t *testing.T) {
	cfg := lifecycleConfig()
	executor := &lifecycleExecutor{fail: "queryapproved"}
	err := NewChaincode(cfg, executor).Approve()
	if err == nil || !strings.Contains(err.Error(), "Fabric policy evaluation failed") {
		t.Fatalf("query failure was treated as a missing definition: %v", err)
	}
	for _, command := range executor.commands {
		if strings.Contains(command, "checkcommitreadiness") || strings.Contains(command, "approveformyorg") {
			t.Fatalf("deployment continued after query failure: %s", command)
		}
	}
}
