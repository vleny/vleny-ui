package repo

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// The kit is shared by every Vleny program, so its imports are part of the
// contract: the standard library, MyGo and the kit's own packages, nothing
// else (L-006). An import of an application or domain package would tie the
// kit to one program and make the next program carry that program's data
// model. A new third-party base needs a decision in docs/DECISIONS.md and an
// entry here.
func TestDependenciesStayWithinTheKitBase(t *testing.T) {
	root := repoRoot(t)
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != root && strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
			return nil
		}
		for _, spec := range file.Imports {
			p := strings.Trim(spec.Path.Value, `"`)
			if !allowedImport(p) {
				t.Errorf("%s imports %s; the kit may use only the standard library, MyGo and itself", path, p)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// allowedImport accepts a standard library path (its first element has no dot),
// MyGo, or the kit's own module.
func allowedImport(path string) bool {
	for _, base := range []string{
		"github.com/egoist/mygo",
		"github.com/vleny/vleny-ui",
	} {
		if path == base || strings.HasPrefix(path, base+"/") {
			return true
		}
	}
	first, _, _ := strings.Cut(path, "/")
	return !strings.Contains(first, ".")
}
