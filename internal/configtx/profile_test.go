package configtx

import (
	"reflect"
	"testing"

	"github.com/gca-research-group/fabric-network-orchestrator/internal/config"
)

func TestProfileOrderersRespectMembership(t *testing.T) {
	for _, consensus := range []string{"etcdraft", "BFT"} {
		for _, capability := range []string{"V2_0", "V3_0"} {
			t.Run(consensus+"/"+capability, func(t *testing.T) {
				cfg := artifactConfig(t)
				other := cfg.Organizations[0]
				other.Name, other.Domain = "Org2", "org2.example.org"
				cfg.Organizations = append([]config.Organization{other}, cfg.Organizations...)
				cfg.Capabilities.Channel = capability
				cfg.Profiles[0].Consensus.Type = consensus
				second := cfg.Profiles[0]
				second.Name, second.Organizations = "Other", []string{"Org2"}
				cfg.Profiles = append(cfg.Profiles, second)
				profiles := object(t, artifactMap(t, cfg)["Profiles"])
				for _, tc := range []struct{ profile, org, domain string }{
					{"Default", "Org1", "org1.example.org"},
					{"Other", "Org2", "org2.example.org"},
				} {
					orderer := object(t, object(t, profiles[tc.profile])["Orderer"])
					var consenters []any
					if consensus == "etcdraft" {
						consenters = object(t, orderer[EtcdRaftKey])[ConsentersKey].([]any)
					} else {
						consenters = orderer["ConsenterMapping"].([]any)
					}
					if len(consenters) != 1 || object(t, consenters[0])["Host"] != "orderer."+tc.domain {
						t.Errorf("%s consenters include orderers outside profile: %v", tc.profile, consenters)
					}
					orgs := orderer["Organizations"].([]any)
					if len(orgs) != 1 || object(t, orgs[0])["ID"] != tc.org+"OrdererMSP" {
						t.Errorf("%s orderer organizations include nonmembers: %v", tc.profile, orgs)
					}
					if capability == "V2_0" && !reflect.DeepEqual(orderer["Addresses"], []any{"orderer." + tc.domain + ":7050"}) {
						t.Errorf("%s addresses include orderers outside profile: %v", tc.profile, orderer["Addresses"])
					}
					if capability == "V3_0" {
						if _, exists := orderer["Addresses"]; exists {
							t.Error("V3_0 profile contains legacy Addresses")
						}
					}
				}
			})
		}
	}
}
