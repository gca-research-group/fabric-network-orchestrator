package validate

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gca-research-group/fabric-network-orchestrator/internal/spec"
)

func TestInvalidChaincodePathFn(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file")
	if err := os.WriteFile(file, []byte("chaincode"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, path string
		invalid    bool
	}{
		{"empty", "", false},
		{"blank", "  ", false},
		{"directory", dir, false},
		{"relative directory", ".", false},
		{"missing", filepath.Join(dir, "missing"), true},
		{"file", file, true},
		{"invalid path", "invalid\x00path", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := InvalidChaincodePathFn(spec.Chaincode{Name: "asset", Path: tc.path})
			if !tc.invalid {
				assertNoError(t, err)
				return
			}
			violations := Errors(err)
			if len(violations) != 1 || violations[0].RuleID != RuleChaincodePathInvalid {
				t.Fatalf("expected invalid path rule, got %v", err)
			}
		})
	}
}

func TestConfigChaincodePathRules(t *testing.T) {
	for _, tc := range []struct {
		path string
		want RuleID
	}{
		{"", RuleChaincodePathRequired},
		{"  ", RuleChaincodePathRequired},
		{filepath.Join(t.TempDir(), "missing"), RuleChaincodePathInvalid},
		{t.TempDir(), ""},
	} {
		cfg := spec.Config{Channels: []spec.Channel{{Chaincodes: []spec.Chaincode{{Name: "asset", Path: tc.path, Version: "1.0"}}}}}
		var found []RuleID
		for _, violation := range Errors(Config(cfg)) {
			if violation.RuleID == RuleChaincodePathRequired || violation.RuleID == RuleChaincodePathInvalid {
				found = append(found, violation.RuleID)
			}
		}
		if tc.want == "" && len(found) == 0 {
			continue
		}
		if len(found) != 1 || found[0] != tc.want {
			t.Errorf("path %q: expected %s, got %v", tc.path, tc.want, found)
		}
	}
}

func TestInvalidChaincodePathInaccessible(t *testing.T) {
	dir := t.TempDir()
	child := filepath.Join(dir, "chaincode")
	if err := os.Mkdir(child, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0000); err != nil {
		t.Skipf("cannot restrict directory access: %v", err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(dir, 0700); err != nil {
			t.Errorf("restore directory access: %v", err)
		}
	})
	if _, err := os.Stat(child); !os.IsPermission(err) {
		t.Skip("environment does not enforce directory permissions")
	}
	violations := Errors(InvalidChaincodePathFn(spec.Chaincode{Name: "asset", Path: child}))
	if len(violations) != 1 || violations[0].RuleID != RuleChaincodePathInvalid {
		t.Fatalf("expected invalid path rule, got %v", violations)
	}
}

func TestUnsupportedChaincodeLanguageFn(t *testing.T) {
	for _, language := range []string{"", spec.LanguageGo, spec.LanguageJava, spec.LanguageNode} {
		assertNoError(t, UnsupportedChaincodeLanguageFn(spec.Chaincode{Language: spec.Language{Name: language}}))
	}
	assertValidationError(t, UnsupportedChaincodeLanguageFn(spec.Chaincode{Name: "Asset", Language: spec.Language{Name: "python"}}), RuleChaincodeLanguageUnsupported, "Unsupported Chaincode Language", "chaincode Asset has unsupported language \"python\" (supported: golang, java, node)")
}

func TestEmptyChaincodeNameFn(t *testing.T) {
	assertValidationError(t, EmptyChaincodeNameFn(spec.Chaincode{}, 4), RuleChaincodeNameRequired, "Empty Chaincode Name", "name of the chaincode 4 is empty")
	assertNoError(t, EmptyChaincodeNameFn(spec.Chaincode{Name: "asset"}, 0))
}

func TestEmptyChaincodePathFn(t *testing.T) {
	assertValidationError(t, EmptyChaincodePathFn(spec.Chaincode{}, 4), RuleChaincodePathRequired, "Empty Chaincode Path", "path of the chaincode 4 is empty")
	assertNoError(t, EmptyChaincodePathFn(spec.Chaincode{Path: "chaincode/asset"}, 0))
}

func TestEmptyChaincodeVersionFn(t *testing.T) {
	assertValidationError(t, EmptyChaincodeVersionFn(spec.Chaincode{}, 4), RuleChaincodeVersionRequired, "Empty Chaincode Version", "version of the chaincode 4 is empty")
	assertNoError(t, EmptyChaincodeVersionFn(spec.Chaincode{Version: "1.0"}, 0))
}
