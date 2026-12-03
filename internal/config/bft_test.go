package config

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
	"gopkg.in/yaml.v3"
)

func TestConsensusDefaultsAndRoundTrip(t *testing.T) {
	zero, two := 0, 2
	for _, format := range []struct {
		ext    string
		encode func(any) ([]byte, error)
	}{{".json", json.Marshal}, {".yaml", yaml.Marshal}, {".toml", toml.Marshal}} {
		for _, tt := range []struct {
			name          string
			input         Consensus
			wantType      string
			wantTolerance int
		}{
			{"omitted consensus", Consensus{}, "etcdraft", 0},
			{"missing type ignores BFT", Consensus{BFT: &BFTOptions{FaultTolerance: &two}}, "etcdraft", 0},
			{"Raft ignores BFT", Consensus{Type: "etcdraft", BFT: &BFTOptions{FaultTolerance: &two}}, "etcdraft", 0},
			{"omitted BFT block", Consensus{Type: "BFT"}, "BFT", 1},
			{"omitted tolerance", Consensus{Type: "BFT", BFT: &BFTOptions{}}, "BFT", 1},
			{"explicit zero", Consensus{Type: "BFT", BFT: &BFTOptions{FaultTolerance: &zero}}, "BFT", 0},
			{"explicit two", Consensus{Type: "BFT", BFT: &BFTOptions{FaultTolerance: &two}}, "BFT", 2},
		} {
			t.Run(format.ext+"/"+tt.name, func(t *testing.T) {
				cfg := getValidBaseConfig()
				cfg.Profiles[0].Consensus = tt.input
				// Seven orderers support every requested tolerance in this table.
				cfg.Organizations[0].Orderers = []Orderer{{Name: "o0", Subdomain: "o0"}, {Name: "o1", Subdomain: "o1"}, {Name: "o2", Subdomain: "o2"}, {Name: "o3", Subdomain: "o3"}, {Name: "o4", Subdomain: "o4"}, {Name: "o5", Subdomain: "o5"}, {Name: "o6", Subdomain: "o6"}}
				data, err := format.encode(cfg)
				if err != nil {
					t.Fatal(err)
				}
				loaded, err := loadConfig(data, format.ext)
				if err != nil {
					t.Fatal(err)
				}
				got := loaded.Profiles[0].Consensus
				if got.Type != tt.wantType {
					t.Fatalf("unexpected type: %s", got.Type)
				}
				if got.Type == "BFT" {
					if got.BFT == nil || got.BFT.FaultTolerance == nil || *got.BFT.FaultTolerance != tt.wantTolerance {
						t.Fatalf("unexpected BFT options: %+v", got.BFT)
					}
				} else if got.BFT != nil {
					t.Fatal("Raft retained BFT options")
				}
				data, err = format.encode(loaded)
				if err != nil {
					t.Fatal(err)
				}
				if got.Type == "etcdraft" && strings.Contains(string(data), "faultTolerance") {
					t.Fatal("Raft serialized BFT options")
				}
				again, err := loadConfig(data, format.ext)
				if err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got, again.Profiles[0].Consensus) {
					t.Fatal("consensus changed on round trip")
				}
			})
		}
	}
}

func TestValidateConfigUsesBFTDefaultWithoutMutatingInput(t *testing.T) {
	cfg := getValidBaseConfig()
	cfg.Profiles[0].Consensus = Consensus{Type: "BFT", BFT: &BFTOptions{}}
	err := ValidateConfig(cfg)
	if err == nil || !strings.Contains(err.Error(), "profile.bft.orderers.insufficient") {
		t.Fatalf("expected default tolerance to require four orderers, got %v", err)
	}
	if cfg.Profiles[0].Consensus.BFT.FaultTolerance != nil {
		t.Fatal("validation mutated the input")
	}
}
