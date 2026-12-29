package runner

import (
	"errors"
	"fmt"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/experiment/testutil"
	"os"
	"path/filepath"
	"testing"

	"github.com/parquet-go/parquet-go"
	"github.com/parquet-go/parquet-go/format"

	"github.com/gca-research-group/fabric-network-orchestrator/internal/experiment/generator"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/experiment/seed"
	"github.com/gca-research-group/fabric-network-orchestrator/internal/validate"
)

func TestRunChecksEveryScenario(t *testing.T) {
	testutil.ChaincodeDirectories(t)
	outputDirectory := t.TempDir()
	scenarios := []generator.ScenarioRules{
		{Scenario: "000001", Mutations: mutations(validate.RuleOrganizationsRequired)},
		{Scenario: "000002", Mutations: mutations(validate.RuleApplicationCapabilityUnsupported)},
		{Scenario: "000003", Mutations: mutations(validate.RuleChannelNameInvalid)},
	}
	writeManifest(t, outputDirectory, scenarios, seed.YAML)

	var progress []int
	summary, err := RunDirectory(outputDirectory, func(completed int) {
		progress = append(progress, completed)
	})
	if err != nil {
		t.Fatal(err)
	}
	if summary.Total != 3 || summary.Passed != 3 || summary.Partial != 0 || summary.Failed != 0 {
		t.Fatalf("unexpected summary: %+v", summary)
	}
	if len(progress) != 3 || progress[0] != 1 || progress[1] != 2 || progress[2] != 3 {
		t.Fatalf("unexpected progress updates: %v", progress)
	}
	rows, err := parquet.ReadFile[resultRow](filepath.Join(outputDirectory, "results.parquet"))
	if err != nil {
		t.Fatalf("decode results: %v", err)
	}
	if rows[0].Status != StatusPassed || rows[1].Status != StatusPassed || rows[2].Status != StatusPassed {
		t.Fatalf("unexpected result states: %+v", rows)
	}
	assertZstdResults(t, filepath.Join(outputDirectory, "results.parquet"))
}

func TestRunPolicyScenarios(t *testing.T) {
	testutil.ChaincodeDirectories(t)
	rules := []validate.RuleID{
		validate.RulePolicyNameInvalid, validate.RulePolicyTypeInvalid,
		validate.RulePolicyTypeUnsupported,
		validate.RulePolicyRuleInvalid,
		validate.RulePolicyMSPUndefined, validate.RulePolicyMSPOutOfScope,
		validate.RulePolicySubPolicyUndefined, validate.RuleOrganizationOrdererPoliciesInvalid,
	}
	var scenarios []generator.ScenarioRules
	for _, rule := range rules {
		for index := 0; ; index++ {
			mutation := generator.ScenarioMutation{Rule: rule, OperatorIndex: index}
			if _, found := generator.FindMutationOperator(mutation); !found {
				break
			}
			scenarios = append(scenarios, generator.ScenarioRules{Scenario: fmt.Sprintf("%s/%d", rule, index), Mutations: []generator.ScenarioMutation{mutation}})
		}
	}
	scenarios = append(scenarios, generator.ScenarioRules{Scenario: "combined", Mutations: mutations(rules...)})
	directory := t.TempDir()
	writeManifest(t, directory, scenarios, seed.YAML)
	summary, err := RunDirectory(directory, nil)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Total != len(scenarios) || summary.Passed != len(scenarios) {
		rows, readErr := parquet.ReadFile[resultRow](filepath.Join(directory, "results.parquet"))
		t.Fatalf("policy scenarios failed: %+v; results: %+v; read error: %v", summary, rows, readErr)
	}
}

func TestRunEveryMutationVariant(t *testing.T) {
	testutil.ChaincodeDirectories(t)
	directory := t.TempDir()
	generated, err := generator.Generate([]byte(seed.YAML), 1, directory, nil)
	if err != nil {
		t.Fatal(err)
	}
	summary, err := RunDirectory(directory, nil)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Total != generated.Total || summary.Passed != generated.Total {
		rows, readErr := parquet.ReadFile[resultRow](filepath.Join(directory, "results.parquet"))
		t.Fatalf("mutation variants failed: %+v; results: %+v; read error: %v", summary, rows, readErr)
	}
}

func TestCountScenariosIgnoresLegacyJSONManifest(t *testing.T) {
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, "scenarios.json"), []byte(`[{"scenario":"000001","rules":["organizations.required"]}]`), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := CountScenarios(directory); err == nil {
		t.Fatal("expected legacy manifest to be rejected")
	}
}

func TestCountScenariosRejectsEmptyAndIncompatibleParquet(t *testing.T) {
	for name, rows := range map[string]any{
		"empty":        []generator.ScenarioRules{},
		"incompatible": []struct{ Other string }{{Other: "value"}},
	} {
		t.Run(name, func(t *testing.T) {
			directory := t.TempDir()
			path := filepath.Join(directory, "scenarios.parquet")
			var err error
			switch value := rows.(type) {
			case []generator.ScenarioRules:
				writeManifest(t, directory, value, seed.YAML)
			case []struct{ Other string }:
				err = parquet.WriteFile(path, value)
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err := CountScenarios(directory); err == nil {
				t.Fatal("expected manifest to be rejected")
			}
		})
	}
}

func TestCountScenariosRejectsMissingAndInvalidEmbeddedSeed(t *testing.T) {
	for name, seedYAML := range map[string]string{
		"missing": "",
		"invalid": "output: output/example\norganizations: []\n",
	} {
		t.Run(name, func(t *testing.T) {
			directory := t.TempDir()
			writeManifest(t, directory, []generator.ScenarioRules{{Scenario: "000001", Mutations: mutations(validate.RuleOrganizationsRequired)}}, seedYAML)
			if _, err := CountScenarios(directory); err == nil {
				t.Fatal("expected embedded seed to be rejected")
			}
		})
	}
}

func assertZstdResults(t *testing.T, path string) {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		t.Fatal(err)
	}
	document, err := parquet.OpenFile(file, info.Size())
	if err != nil {
		t.Fatal(err)
	}
	for _, group := range document.Metadata().RowGroups {
		for _, column := range group.Columns {
			if column.MetaData.Codec != format.Zstd {
				t.Fatalf("column %v uses %s compression", column.MetaData.PathInSchema, column.MetaData.Codec)
			}
		}
	}
}

func mutations(rules ...validate.RuleID) []generator.ScenarioMutation {
	result := make([]generator.ScenarioMutation, 0, len(rules))
	for _, rule := range rules {
		result = append(result, generator.ScenarioMutation{Rule: rule, OperatorIndex: 0})
	}
	return result
}

func writeManifest(t *testing.T, directory string, scenarios []generator.ScenarioRules, seedYAML string) {
	t.Helper()
	file, err := os.Create(filepath.Join(directory, "scenarios.parquet"))
	if err != nil {
		t.Fatal(err)
	}
	writer := parquet.NewGenericWriter[generator.ScenarioRules](file)
	writer.SetKeyValueMetadata(generator.SeedYAMLMetadataKey, seedYAML)
	_, writeErr := writer.Write(scenarios)
	if err := errors.Join(writeErr, writer.Close(), file.Close()); err != nil {
		t.Fatal(err)
	}
}
