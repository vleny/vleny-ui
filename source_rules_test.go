package vlenyui

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

// These tests hold the library boundary rules that used to live only in prose:
// English sources, tokens instead of color literals, and a *ui.Context as every
// constructor's first parameter.

func libraryFiles(t *testing.T) []string {
	t.Helper()
	var files []string
	for _, dir := range []string{"ui", "theme", "internal", filepath.Join("ui", "bind"), filepath.Join("ui", "industrial"), filepath.Join("ui", "graph")} {
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			name := entry.Name()
			if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				continue
			}
			files = append(files, filepath.Join(dir, name))
		}
	}
	return files
}

func hasHan(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

func TestLibrarySourcesAreEnglish(t *testing.T) {
	fset := token.NewFileSet()
	for _, path := range libraryFiles(t) {
		file, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		for _, group := range file.Comments {
			for _, comment := range group.List {
				if hasHan(comment.Text) {
					t.Errorf("%s: comment contains Han characters; code comments are English", fset.Position(comment.Pos()))
				}
			}
		}
		ast.Inspect(file, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			value, err := strconv.Unquote(lit.Value)
			if err != nil {
				return true
			}
			if hasHan(value) {
				t.Errorf("%s: string literal contains Han characters; user-visible text comes from the caller", fset.Position(lit.Pos()))
			}
			return true
		})
	}
}

func TestLibrarySourcesUseTokensForColor(t *testing.T) {
	hexLiteral := regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b`)
	fset := token.NewFileSet()
	for _, path := range libraryFiles(t) {
		// theme defines the palette; the rule is that components read it.
		if strings.HasPrefix(path, "theme") || strings.HasPrefix(path, "internal") {
			continue
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		base := filepath.Base(path)
		ast.Inspect(file, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.BasicLit:
				if node.Kind == token.STRING {
					if value, err := strconv.Unquote(node.Value); err == nil && hexLiteral.MatchString(value) {
						t.Errorf("%s: %q is a color literal; use a theme token", fset.Position(node.Pos()), value)
					}
				}
			case *ast.CallExpr:
				sel, ok := node.Fun.(*ast.SelectorExpr)
				if !ok || (sel.Sel.Name != "RGB" && sel.Sel.Name != "RGBA") {
					return true
				}
				if pkg, ok := sel.X.(*ast.Ident); !ok || pkg.Name != "ui" {
					return true
				}
				// The color picker's wheel is physical, not a theme value.
				if base == "colorpicker.go" {
					return true
				}
				allLiteral := len(node.Args) >= 3
				for _, arg := range node.Args {
					if _, ok := arg.(*ast.BasicLit); !ok {
						allLiteral = false
					}
				}
				if allLiteral {
					t.Errorf("%s: ui.%s with literal components is a hard-coded color", fset.Position(node.Pos()), sel.Sel.Name)
				}
			}
			return true
		})
	}
}

func TestConstructorsTakeContextFirst(t *testing.T) {
	fset := token.NewFileSet()
	for _, path := range libraryFiles(t) {
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || !fn.Name.IsExported() || fn.Type.Params == nil {
				continue
			}
			params := fn.Type.Params.List
			contextAt := -1
			for i, field := range params {
				if isContextType(field.Type) {
					contextAt = i
					break
				}
			}
			if contextAt < 0 {
				if returnsElement(fn.Type.Results) {
					t.Errorf("%s: %s returns ui.Element without a *ui.Context", fset.Position(fn.Pos()), fn.Name.Name)
				}
				continue
			}
			if contextAt != 0 {
				t.Errorf("%s: %s takes *ui.Context at position %d, want first", fset.Position(fn.Pos()), fn.Name.Name, contextAt+1)
			}
		}
	}
}

func isContextType(expr ast.Expr) bool {
	star, ok := expr.(*ast.StarExpr)
	if !ok {
		return false
	}
	sel, ok := star.X.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	return ok && pkg.Name == "ui" && sel.Sel.Name == "Context"
}

func returnsElement(results *ast.FieldList) bool {
	if results == nil {
		return false
	}
	for _, field := range results.List {
		sel, ok := field.Type.(*ast.SelectorExpr)
		if !ok {
			continue
		}
		pkg, ok := sel.X.(*ast.Ident)
		if ok && pkg.Name == "ui" && sel.Sel.Name == "Element" {
			return true
		}
	}
	return false
}

// A decision number in a comment must still exist in DECISIONS.md; an entry
// deleted without updating its callers leaves a dangling pointer.
func TestDecisionReferencesResolve(t *testing.T) {
	decisions, err := os.ReadFile(filepath.Join("docs", "DECISIONS.md"))
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?m)^## ([LD]-\d{3})\b`).FindAllStringSubmatch(string(decisions), -1) {
		known[m[1]] = true
	}
	ref := regexp.MustCompile(`\b[LD]-\d{3}\b`)
	fset := token.NewFileSet()
	for _, path := range libraryFiles(t) {
		file, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		for _, group := range file.Comments {
			for _, comment := range group.List {
				for _, m := range ref.FindAllString(comment.Text, -1) {
					if !known[m] {
						t.Errorf("%s: %s has no entry in docs/DECISIONS.md", fset.Position(comment.Pos()), m)
					}
				}
			}
		}
	}
}
