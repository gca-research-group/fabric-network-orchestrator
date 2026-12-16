package generator

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func documentation(t *testing.T, name string) string {
	t.Helper()
	_, source, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate repository documentation")
	}
	data, err := os.ReadFile(filepath.Join(filepath.Dir(source), "../../..", name))
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}

func TestDocumentationCoversRegisteredRulesAndOperators(t *testing.T) {
	readme := documentation(t, "README.md")
	readmeRows := regexp.MustCompile("(?m)^\\| ([0-9]+) \\| [^|]+ \\| `([^`]+)`").FindAllStringSubmatch(readme, -1)
	rules := allRuleIDs(t)
	if len(readmeRows) != len(rules) {
		t.Fatalf("README has %d rules, registry has %d", len(readmeRows), len(rules))
	}
	indexes := map[string]int{}
	for i, row := range readmeRows {
		index, _ := strconv.Atoi(row[1])
		if index != i+1 {
			t.Fatalf("nonconsecutive README index %d", index)
		}
		if _, ok := indexes[row[2]]; ok {
			t.Fatalf("duplicate README rule %s", row[2])
		}
		indexes[row[2]] = index
	}
	for _, rule := range rules {
		if indexes[string(rule)] == 0 {
			t.Errorf("README missing %s", rule)
		}
	}
	reference := documentation(t, "rules.md")
	headings := regexp.MustCompile("(?m)^### [^\\n]+\\(`([^`]+)`\\)").FindAllStringSubmatch(reference, -1)
	referenceIDs := map[string]bool{}
	for _, h := range headings {
		referenceIDs[h[1]] = true
	}
	if len(headings) != len(rules) {
		t.Fatalf("rules.md has %d rules, want %d", len(headings), len(rules))
	}
	for _, rule := range rules {
		if !referenceIDs[string(rule)] {
			t.Errorf("rules.md missing %s", rule)
		}
	}
	guide := documentation(t, "docs/experiment-runner.md")
	entries := regexp.MustCompile("(?m)^\\| ([0-9]+) \\| `([^`]+)` \\| ([0-9]+) \\| (.+) \\|$").FindAllStringSubmatch(guide, -1)
	documented := map[string]bool{}
	for _, entry := range entries {
		index, _ := strconv.Atoi(entry[1])
		if index != indexes[entry[2]] {
			t.Errorf("guide index differs for %s", entry[2])
		}
		key := entry[2] + "/" + entry[3]
		if documented[key] {
			t.Errorf("duplicate operator %s", key)
		}
		documented[key] = true
	}
	total := 0
	for _, group := range operators {
		for _, op := range group {
			total++
			key := string(op.RuleID) + "/" + strconv.Itoa(op.Index)
			if !documented[key] {
				t.Errorf("guide missing operator %s", key)
			}
		}
	}
	if len(documented) != total {
		t.Errorf("guide has %d operators, registry has %d", len(documented), total)
	}
	totals := regexp.MustCompile("(?m)^\\| ([123])(?: \\(default\\))? \\| ([0-9,]+) \\| ([0-9,]+) \\|$").FindAllStringSubmatch(guide, -1)
	if len(totals) != 3 {
		t.Fatal("guide must document totals for 1-3 mutations")
	}
	for _, row := range totals {
		k, _ := strconv.Atoi(row[1])
		want, err := countCombinations(operators, k, incompatibilities)
		if err != nil {
			t.Fatal(err)
		}
		actual, _ := strconv.Atoi(strings.ReplaceAll(row[2], ",", ""))
		applications, _ := strconv.Atoi(strings.ReplaceAll(row[3], ",", ""))
		if actual != want || applications != want*k {
			t.Errorf("stale scenario totals for %d mutations: %d/%d, want %d/%d", k, actual, applications, want, want*k)
		}
	}
}
