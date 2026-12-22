package cli

import (
	"os"
	"strings"
	"testing"
)

func TestCountWithoutSeedOrFiles(t *testing.T) {
	t.Chdir(t.TempDir())
	var output strings.Builder
	if err := run([]string{"count"}, &output); err != nil {
		t.Fatal(err)
	}
	for _, row := range []string{"0\t0\n", "1\t126\n", "2\t7465\n", "3\t279524\n", "52\t0\n"} {
		if !strings.Contains(output.String(), row) {
			t.Fatalf("missing %q in %s", row, output.String())
		}
	}
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("count wrote files: %v", entries)
	}
	if err := run([]string{"count", "extra"}, &strings.Builder{}); err == nil {
		t.Fatal("expected argument error")
	}
}
