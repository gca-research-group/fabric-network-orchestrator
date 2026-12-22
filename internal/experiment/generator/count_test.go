package generator

import (
	"math/big"
	"math/rand"
	"strings"
	"testing"

	"github.com/gca-research-group/fabric-network-orchestrator/internal/validate"
)

func TestCountsMatchWalker(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	// Random small registries exercise asymmetric policies, operator-specific
	// conflicts, empty groups, twins, and disconnected components.
	for trial := 0; trial < 100; trial++ {
		groups := make([][]MutationOperator, 7)
		policy := IncompatibilityPolicy{}
		for i := range groups {
			rule := validate.RuleID(string(rune('a' + i)))
			for j := 0; j < rng.Intn(4); j++ {
				op := MutationOperator{RuleID: rule, Index: j}
				for k := range groups {
					if rng.Intn(8) == 0 {
						op.IncompatibleRules = append(op.IncompatibleRules, validate.RuleID(string(rune('a'+k))))
					}
				}
				groups[i] = append(groups[i], op)
			}
			for k := range groups {
				if rng.Intn(8) == 0 {
					policy[rule] = append(policy[rule], validate.RuleID(string(rune('a'+k))))
				}
			}
		}
		checkCountsAgainstWalker(t, groups, policy, 10)
	}
	checkCountsAgainstWalker(t, operators, incompatibilities, 3)
}

func checkCountsAgainstWalker(t *testing.T, groups [][]MutationOperator, policy IncompatibilityPolicy, maximum int) {
	t.Helper()
	counts := combinationCounts(groups, policy)
	for k := -1; k <= maximum; k++ {
		want := int64(0)
		if err := WalkCombinations(groups, k, policy, func([]MutationOperator) error { want++; return nil }); err != nil {
			t.Fatal(err)
		}
		got, err := countCombinations(groups, k, policy)
		if err != nil || int64(got) != want {
			t.Fatalf("k=%d: got %d, %v; want %d", k, got, err, want)
		}
		if k >= 0 && k < len(counts) && counts[k].Cmp(big.NewInt(want)) != 0 {
			t.Fatalf("k=%d: polynomial %s, want %d", k, counts[k], want)
		}
	}
}

func TestCountsBeyondMachineInteger(t *testing.T) {
	groups := make([][]MutationOperator, 70)
	for i := range groups {
		groups[i] = []MutationOperator{{RuleID: validate.RuleID(string(rune(1000 + i)))}}
	}
	counts := combinationCounts(groups, nil)
	want := new(big.Int).Binomial(70, 35)
	if counts[35].Cmp(want) != 0 {
		t.Fatalf("got %s, want %s", counts[35], want)
	}
	if _, err := countCombinations(groups, 35, nil); err == nil || !strings.Contains(err.Error(), "exceeds maximum int") {
		t.Fatalf("expected overflow error, got %v", err)
	}
}
