package compose

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/gca-research-group/fabric-network-orchestrator/internal/config"
)

type imageExecutor struct {
	commands []string
	cached   map[string]string
	failAt   int
	err      error
}

func TestExplicitFabricImageTagsPreserved(t *testing.T) {
	for _, version := range []string{"2.5", "2.5.15", "3.1.4"} {
		peerTag := version
		if version == "2.5" {
			peerTag = "2.5.0"
		}
		if got := ResolvePeerImage(config.Peer{Version: version}); got != "hyperledger/fabric-peer:"+peerTag {
			t.Fatalf("peer image %q: %s", version, got)
		}
		if got := ResolveOrdererImage(config.Orderer{Version: version}); got != "hyperledger/fabric-orderer:"+version {
			t.Fatalf("orderer image %q: %s", version, got)
		}
	}
}

func (e *imageExecutor) ExecCommand(name string, args ...string) error {
	_, err := e.OutputCommand(name, args...)
	return err
}

func (e *imageExecutor) OutputCommand(name string, args ...string) ([]byte, error) {
	e.commands = append(e.commands, strings.Join(append([]string{name}, args...), " "))
	if len(e.commands) == e.failAt {
		return nil, e.err
	}
	if len(args) == 5 && args[0] == "image" {
		return []byte(e.cached[strings.TrimPrefix(args[4], "reference=")]), nil
	}
	return nil, nil
}

func TestPullChaincodeCompilerImages(t *testing.T) {
	const image25 = "hyperledger/fabric-ccenv:2.5"
	const image30 = "hyperledger/fabric-ccenv:3.0"
	check25 := "docker image ls --quiet --filter reference=" + image25
	check30 := "docker image ls --quiet --filter reference=" + image30
	cfg := config.Config{Organizations: []config.Organization{
		{Peers: []config.Peer{{Version: "3.0.1"}, {Version: "2.5.15"}}},
		{Peers: []config.Peer{{Version: "2.5.9"}, {Version: "3.0.2"}}},
	}}
	for _, tc := range []struct {
		name   string
		cached map[string]string
		want   []string
	}{
		{"missing", nil, []string{check25, "docker pull " + image25, check30, "docker pull " + image30}},
		{"cached", map[string]string{image25: "abc\n", image30: "def\n"}, []string{check25, check30}},
		{"mixed", map[string]string{image25: "abc\n", image30: " \n"}, []string{check25, check30, "docker pull " + image30}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			exec := &imageExecutor{cached: tc.cached}
			if err := PullChaincodeCompilerImages(cfg, exec); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(exec.commands, tc.want) {
				t.Fatalf("want commands %v, got %v", tc.want, exec.commands)
			}
		})
	}
}

func TestPullChaincodeCompilerImagesForJavaAndNode(t *testing.T) {
	cfg := config.Config{
		Organizations: []config.Organization{{Peers: []config.Peer{{Version: "2.5.15"}, {Version: "3.0.1"}}}},
		Channels: []config.Channel{{Chaincodes: []config.Chaincode{
			{Name: "Java", Language: config.Language{Name: "java"}},
			{Name: "Node", Language: config.Language{Name: "node"}},
		}}},
	}
	e := &imageExecutor{}
	if err := PullChaincodeCompilerImages(cfg, e); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"docker image ls --quiet --filter reference=hyperledger/fabric-ccenv:2.5",
		"docker pull hyperledger/fabric-ccenv:2.5",
		"docker image ls --quiet --filter reference=hyperledger/fabric-ccenv:3.0",
		"docker pull hyperledger/fabric-ccenv:3.0",
		"docker image ls --quiet --filter reference=hyperledger/fabric-javaenv:2.5",
		"docker pull hyperledger/fabric-javaenv:2.5",
		"docker image ls --quiet --filter reference=hyperledger/fabric-nodeenv:2.5",
		"docker pull hyperledger/fabric-nodeenv:2.5",
	}
	if !reflect.DeepEqual(e.commands, want) {
		t.Fatalf("want %v, got %v", want, e.commands)
	}
}

func TestPullChaincodeCompilerImagesWithoutPeers(t *testing.T) {
	for _, cfg := range []config.Config{{}, {Organizations: []config.Organization{{Name: "Org1"}}}} {
		exec := &imageExecutor{}
		if err := PullChaincodeCompilerImages(cfg, exec); err != nil {
			t.Fatal(err)
		}
		if len(exec.commands) != 0 {
			t.Fatalf("unexpected commands: %v", exec.commands)
		}
	}
}

func TestPullChaincodeCompilerImagesStopsOnFailure(t *testing.T) {
	cfg := config.Config{Organizations: []config.Organization{{Peers: []config.Peer{{Version: "2.5.15"}, {Version: "3.0.1"}}}}}
	for _, tc := range []struct {
		name   string
		failAt int
	}{
		{"check", 1},
		{"pull", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cause := errors.New("injected failure")
			exec := &imageExecutor{failAt: tc.failAt, err: cause}
			err := PullChaincodeCompilerImages(cfg, exec)
			if !errors.Is(err, cause) || !strings.Contains(err.Error(), tc.name+" compiler image hyperledger/fabric-ccenv:2.5") || strings.HasSuffix(err.Error(), "\n") {
				t.Fatalf("expected wrapped contextual error, got %v", err)
			}
			if len(exec.commands) != tc.failAt {
				t.Fatalf("continued after failure: %v", exec.commands)
			}
		})
	}
}
