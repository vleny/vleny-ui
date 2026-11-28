package uikit

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

// The kit is shared by every Vleny program, so its imports are part of the
// contract: the standard library plus MyGo and Lobe MyGo, nothing else. An
// import of an application or domain package would tie the kit to one program
// and make the next program carry that program's data model (L-006). A new
// third-party base needs a decision in docs/DECISIONS.md and an entry here.
func TestDependenciesStayWithinTheKitBase(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, name, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, spec := range file.Imports {
			path := strings.Trim(spec.Path.Value, `"`)
			if !allowedImport(path) {
				t.Errorf("%s imports %s; the kit may use only the standard library, MyGo and Lobe MyGo", name, path)
			}
		}
	}
}

// allowedImport accepts a standard library path (its first element has no dot)
// or one of the two interface bases.
func allowedImport(path string) bool {
	for _, base := range []string{
		"github.com/egoist/mygo",
		"github.com/lobehub/lobe-mygo",
	} {
		if path == base || strings.HasPrefix(path, base+"/") {
			return true
		}
	}
	first, _, _ := strings.Cut(path, "/")
	return !strings.Contains(first, ".")
}
