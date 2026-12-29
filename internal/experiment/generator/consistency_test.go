package generator

import (
	"fmt"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/config"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/experiment/testutil"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/validate"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/yaml"
	yamlv3 "gopkg.in/yaml.v3"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func seedWithAdditionalOrderer(t *testing.T) *yaml.Node {
	t.Helper()
	n := seedNode(t)
	doc := n.Document()
	os := organization(doc, "Org2").GetOrCreateValue("orderers", yaml.SequenceNode())
	clone := orderer(doc, "Org1", "Orderer").Clone()
	clone.GetOrCreateValue("exposePort", yaml.ScalarNode("0")).SetScalar("0", yaml.IntType)
	os.Content = append(os.Content, (*yamlv3.Node)(clone))
	b, _ := n.ToBytes()
	if _, err := config.LoadConfigFromYAML(b); err != nil {
		t.Fatal("invalid test seed", err)
	}
	return n
}
func TestTopologyOperatorsWithMultipleOrderingOrganizations(t *testing.T) {
	testutil.ChaincodeDirectories(t)
	for _, m := range []ScenarioMutation{{Rule: validate.RuleProfileOrderersRequired}, {Rule: validate.RuleOrganizationOrdererPoliciesInvalid}, {Rule: validate.RuleBFTOrderersInsufficient, OperatorIndex: 2}} {
		t.Run(string(m.Rule), func(t *testing.T) {
			n := seedWithAdditionalOrderer(t)
			op, _ := FindMutationOperator(m)
			op.Apply(n.Document())
			assertLoadedRules(t, n, []MutationOperator{op})
		})
	}
}
func TestOperatorsAvoidIndependentSideEffects(t *testing.T) {
	testutil.ChaincodeDirectories(t)
	for _, rule := range []validate.RuleID{validate.RuleOrdererNameDuplicate, validate.RuleOrdererSubdomainDuplicate, validate.RuleOrganizationOrdererPoliciesInvalid} {
		t.Run(string(rule), func(t *testing.T) {
			n := seedNode(t)
			op, _ := FindMutationOperator(ScenarioMutation{Rule: rule})
			if rule == validate.RuleOrdererNameDuplicate || rule == validate.RuleOrdererSubdomainDuplicate {
				orderer(n.Document(), "Org1", "Orderer").GetOrCreateValue("exposePort", yaml.ScalarNode("0")).SetScalar("7050", yaml.IntType)
			}
			op.Apply(n.Document())
			b, _ := n.ToBytes()
			_, err := config.LoadConfigFromYAML(b)
			actual := validate.Errors(err)
			if len(actual) != 1 || actual[0].RuleID != rule {
				t.Fatalf("want only %s, got %v", rule, err)
			}
		})
	}
}

func TestGenerateRejectsUnsupportedSeedBeforeWritingCorpus(t *testing.T) {
	testutil.ChaincodeDirectories(t)
	n := seedNode(t)
	organization(n.Document(), "Org1").GetValue("name").SetScalar("OtherOrg", yaml.StringType)
	refs := profile(n.Document(), "DefaultProfile").GetValue("organizations")
	refs.Content[0].Value = "OtherOrg"
	b, _ := n.ToBytes()
	if _, err := config.LoadConfigFromYAML(b); err != nil {
		t.Fatal("test seed must be valid", err)
	}
	output := filepath.Join(t.TempDir(), "corpus")
	_, err := Generate(b, 1, output, nil)
	if err == nil || !strings.Contains(err.Error(), "seed does not support mutation") {
		t.Fatalf("expected unsupported seed error, got %v", err)
	}
	if _, err := os.Stat(output); !os.IsNotExist(err) {
		t.Fatal("unsupported seed must not write corpus")
	}
}

func TestSeedPreflightWithMultipleOrderingOrganizations(t *testing.T) {
	testutil.ChaincodeDirectories(t)
	if err := checkSeedOperators(seedWithAdditionalOrderer(t)); err != nil {
		t.Fatal(err)
	}
}

func TestRemovedRequiredRulesAreNotReplayable(t *testing.T) {
	for _, rule := range []validate.RuleID{"network.name.required", "organization.domain.required", "channel.name.required", "policy.type.required", "policy.rule.required"} {
		if _, ok := FindMutationOperator(ScenarioMutation{Rule: rule}); ok {
			t.Fatalf("retired rule %s must not resolve", rule)
		}
	}
}

func TestPortCollisionOperatorWithUnsetSeedPorts(t *testing.T) {
	testutil.ChaincodeDirectories(t)
	n := seedNode(t)
	for _, org := range []string{"Org1", "Org2"} {
		peer(n.Document(), org, "Peer0").GetValue("exposePort").SetScalar("0", yaml.IntType)
	}
	op, _ := FindMutationOperator(ScenarioMutation{Rule: validate.RuleExposedPortConflict})
	op.Apply(n.Document())
	assertLoadedRules(t, n, []MutationOperator{op})
}

func TestBFTBoundaryOperatorWithLargerGlobalTopology(t *testing.T) {
	testutil.ChaincodeDirectories(t)
	n := seedWithAdditionalOrderer(t)
	os := organization(n.Document(), "Org1").GetValue("orderers")
	for i := 1; i < 5; i++ {
		clone := (*yaml.Node)(os.Content[0]).Clone()
		clone.GetValue("name").SetScalar(fmt.Sprintf("Orderer%d", i), yaml.StringType)
		clone.GetValue("subdomain").SetScalar(fmt.Sprintf("orderer%d", i), yaml.StringType)
		os.Content = append(os.Content, (*yamlv3.Node)(clone))
	}
	b, _ := n.ToBytes()
	if _, err := config.LoadConfigFromYAML(b); err != nil {
		t.Fatal("test seed must be valid", err)
	}
	op, _ := FindMutationOperator(ScenarioMutation{Rule: validate.RuleBFTOrderersInsufficient, OperatorIndex: 2})
	op.Apply(n.Document())
	assertLoadedRules(t, n, []MutationOperator{op})
	cfg := decodeConfig(t, n)
	count := 0
	for _, org := range cfg.Organizations {
		count += len(org.Orderers)
	}
	if count != 3 {
		t.Fatalf("boundary mutation must leave exactly three global orderers, got %d", count)
	}
}

func TestLanguageOperatorWhenOptionalLanguageIsOmitted(t *testing.T) {
	testutil.ChaincodeDirectories(t)
	seed := strings.Replace(testSeedYAML, "        language:\n          name: golang\n", "", 1)
	n, err := yaml.FromBytes([]byte(seed))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := config.LoadConfigFromYAML([]byte(seed)); err != nil {
		t.Fatal("test seed must be valid", err)
	}
	if chaincode(n.Document(), "defaultchannel", "Asset").GetValue("language") != nil {
		t.Fatal("test seed must omit the language block")
	}
	op, _ := FindMutationOperator(ScenarioMutation{Rule: validate.RuleChaincodeLanguageUnsupported})
	op.Apply(n.Document())
	assertLoadedRules(t, n, []MutationOperator{op})
}
