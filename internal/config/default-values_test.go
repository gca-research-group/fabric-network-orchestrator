package config

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestDeploymentDefaultsResolvedOnLoad(t *testing.T) {
	for _, tc := range []struct{ capability, version string }{
		{"V2_5", "2.5.15"}, {"V3_0", "3.1.4"},
	} {
		t.Run(tc.capability, func(t *testing.T) {
			cfg := getValidBaseConfig()
			cfg.Capabilities = Capabilities{Channel: tc.capability, Application: tc.capability, Orderer: tc.capability}
			org := &cfg.Organizations[0]
			org.Peers[0].Port, org.Peers[0].Version, org.Peers[0].IsAnchor = 0, "", false
			org.Orderers[0].Port, org.Orderers[0].Version = 0, ""
			org.CertificateAuthority.Version = ""
			data, err := yaml.Marshal(cfg)
			if err != nil {
				t.Fatal(err)
			}
			loaded, err := LoadConfigFromYAML(data)
			if err != nil {
				t.Fatal(err)
			}
			actual := loaded.Organizations[0]
			if actual.Peers[0].Port != 7051 || actual.Orderers[0].Port != 7050 {
				t.Fatalf("ports not resolved: %+v", actual)
			}
			if actual.Peers[0].Version != tc.version || actual.Orderers[0].Version != tc.version {
				t.Fatalf("capability versions changed: %+v", actual)
			}
			if actual.CertificateAuthority.Version != "latest" || !actual.Peers[0].IsAnchor {
				t.Fatal("CA or anchor defaults changed")
			}
		})
	}
}

func TestDeploymentDefaultsPreserveExplicitValues(t *testing.T) {
	cfg := getValidBaseConfig()
	org := &cfg.Organizations[0]
	org.Peers[0].Port, org.Peers[0].Version = 8051, "2.5"
	org.Orderers[0].Port, org.Orderers[0].Version = 8050, "2.5"
	org.CertificateAuthority.Version = "1.5.15"
	cfg.Channels[0].Chaincodes = []Chaincode{{Name: "asset", Path: t.TempDir(), Version: "2.0"}}
	data, err := yaml.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadConfigFromYAML(data)
	if err != nil {
		t.Fatal(err)
	}
	actual := loaded.Organizations[0]
	if actual.Peers[0].Port != 8051 || actual.Orderers[0].Port != 8050 || actual.Peers[0].Version != "2.5" || actual.Orderers[0].Version != "2.5" || actual.CertificateAuthority.Version != "1.5.15" {
		t.Fatal("explicit node settings changed")
	}
	if loaded.Channels[0].Chaincodes[0].Version != "2.0" {
		t.Fatal("explicit chaincode version changed")
	}
}

func TestMissingChaincodeVersionStillRejected(t *testing.T) {
	cfg := getValidBaseConfig()
	cfg.Channels[0].Chaincodes = []Chaincode{{Name: "asset", Path: t.TempDir()}}
	data, err := yaml.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	_, err = LoadConfigFromYAML(data)
	if err == nil || !strings.Contains(err.Error(), "chaincode.version.required") {
		t.Fatalf("missing version no longer rejected: %v", err)
	}
}
