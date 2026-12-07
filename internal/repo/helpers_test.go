package repo

import (
	"os"
	"path/filepath"
	"testing"
)

// repoRoot returns the module root: the nearest directory above the test's
// working directory that holds go.mod. These checks run from their package
// directory, so every path they open is joined to this root rather than
// relying on the package's own place in the tree.
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("could not find the module root above %s", dir)
		}
		dir = parent
	}
}
