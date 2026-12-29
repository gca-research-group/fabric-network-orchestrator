// Package testutil provides filesystem fixtures for experiment tests.
package testutil

import (
	"os"
	"path/filepath"
	"testing"
)

// ChaincodeDirectories creates the relative source directories referenced by
// the bundled experiment seed in the test's current working directory.
func ChaincodeDirectories(t *testing.T) {
	t.Helper()
	for _, name := range []string{"asset-go", "product", "private-agreement"} {
		path, err := filepath.Abs(filepath.Join("samples", "chaincodes", "go", name))
		if err != nil {
			t.Fatal(err)
		}
		var created []string
		for current := path; ; current = filepath.Dir(current) {
			if _, err := os.Stat(current); err == nil {
				break
			} else if !os.IsNotExist(err) {
				t.Fatal(err)
			}
			created = append(created, current)
		}
		if err := os.MkdirAll(path, 0755); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			for _, directory := range created {
				if err := os.Remove(directory); err != nil {
					t.Errorf("remove fixture directory: %v", err)
				}
			}
		})
	}
}
