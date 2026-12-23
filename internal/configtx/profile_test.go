package configtx

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/gca-research-group/fabric-network-orchestrator/internal/config"
)

func TestBFTConsenterIDsAreUniqueAcrossOrganizations(t *testing.T) {
	for _, counts := range [][]int{{1, 1, 1, 1}, {2, 0, 2}} {
		t.Run(fmt.Sprint(counts), func(t *testing.T) {
			cfg := artifactConfig(t)
			template := cfg.Organizations[0]
			cfg.Organizations = nil
			cfg.Profiles[0].Organizations = nil
			cfg.Profiles[0].Consensus.Type = "BFT"
			for i, count := range counts {
				org := template
				org.Name = fmt.Sprintf("Org%d", i+1)
				org.Domain = fmt.Sprintf("org%d.example.org", i+1)
				org.Orderers = nil
				for j := 0; j < count; j++ {
					orderer := template.Orderers[0]
					orderer.Name = fmt.Sprintf("Orderer%d", j)
					orderer.Subdomain = fmt.Sprintf("orderer%d", j)
					org.Orderers = append(org.Orderers, orderer)
				}
				cfg.Organizations = append(cfg.Organizations, org)
				cfg.Profiles[0].Organizations = append(cfg.Profiles[0].Organizations, org.Name)
			}
			profiles := object(t, artifactMap(t, cfg)["Profiles"])
			orderer := object(t, object(t, profiles["Default"])["Orderer"])
			consenters := orderer[ConsenterMappingKey].([]any)
			var ids []any
			for _, consenter := range consenters {
				ids = append(ids, object(t, consenter)[IDKey])
			}
			if !reflect.DeepEqual(ids, []any{1, 2, 3, 4}) {
				t.Fatalf("expected unique channel-wide IDs [1 2 3 4], got %v", ids)
			}
		})
	}
}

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
