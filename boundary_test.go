package uikit

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

// The kit is shared by every Vleny program, so it must not lean on one of them
// (D-035). A single import of an internal application package would tie the
// kit to that program's domain and make the second program carry the first
// one's data model.
func TestKitHasNoApplicationImports(t *testing.T) {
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
			if strings.Contains(path, "/internal/") {
				t.Errorf("%s imports %s; the kit must not depend on an application package", name, path)
			}
		}
	}
}
