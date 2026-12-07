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
// English sources, colors built through style constructors instead of struct
// literals, and no *ui.Context on an exported function. MyGo 1.0 attaches a
// constructor to the implicit parent element, so a component reads the window
// through ui.Current() and never asks its caller for a context.

func libraryFiles(t *testing.T) []string {
	t.Helper()
	var files []string
	for _, dir := range []string{"ui", "theme", "internal", filepath.Join("ui", "graph")} {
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
			case *ast.CompositeLit:
				// A style.Color struct literal leaves its flag unset, so the
				// style attribute ignores it: the color silently disappears.
				// Colors come from style.RGB/RGBA/Hex instead.
				if isColorType(node.Type) && len(node.Elts) > 0 {
					t.Errorf("%s: style.Color{...} is not a color value; use style.RGB/RGBA/Hex", fset.Position(node.Pos()))
				}
			case *ast.CallExpr:
				sel, ok := node.Fun.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				switch sel.Sel.Name {
				case "RGB", "RGBA", "Hex":
				default:
					return true
				}
				if pkg, ok := sel.X.(*ast.Ident); !ok || (pkg.Name != "s" && pkg.Name != "style") {
					return true
				}
				// The color picker's wheel is physical, not a theme value.
				if base == "colorpicker.go" {
					return true
				}
				allLiteral := len(node.Args) >= 1
				for _, arg := range node.Args {
					if _, ok := arg.(*ast.BasicLit); !ok {
						allLiteral = false
					}
				}
				if allLiteral {
					t.Errorf("%s: style.%s with literal components is a hard-coded color", fset.Position(node.Pos()), sel.Sel.Name)
				}
			}
			return true
		})
	}
}

// isColorType reports whether expr names style.Color (or its local alias
// s.Color).
func isColorType(expr ast.Expr) bool {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Color" {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	return ok && (pkg.Name == "s" || pkg.Name == "style")
}

// TestConstructorsDoNotTakeContext guards the MyGo 1.0 view model: a
// constructor attaches to the implicit parent element and reads the window
// through ui.Current(), so no exported function may take a *ui.Context. The
// old rule required it as the first parameter; keeping any signature on the
// old model would mirror a constructor outside the parent stack and panic.
func TestConstructorsDoNotTakeContext(t *testing.T) {
	fset := token.NewFileSet()
	for _, path := range libraryFiles(t) {
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || !fn.Name.IsExported() {
				continue
			}
			if isContextType(fn.Type.Params) {
				t.Errorf("%s: %s takes *ui.Context; a constructor attaches to the current parent, use ui.Current() inside", fset.Position(fn.Pos()), fn.Name.Name)
			}
		}
	}
}

func isContextType(params *ast.FieldList) bool {
	if params == nil {
		return false
	}
	for _, field := range params.List {
		if isContextField(field.Type) {
			return true
		}
	}
	return false
}

func isContextField(expr ast.Expr) bool {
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

// returnsElement reports whether a function's results include ui.Element or a
// MyGo element type such as *ui.TextInputElement or *ui.ListElement[T, K].
func returnsElement(results *ast.FieldList) bool {
	if results == nil {
		return false
	}
	for _, field := range results.List {
		if isElementType(field.Type) {
			return true
		}
	}
	return false
}

func isElementType(expr ast.Expr) bool {
	for {
		switch e := expr.(type) {
		case *ast.StarExpr:
			expr = e.X
			continue
		case *ast.IndexExpr:
			expr = e.X
			continue
		case *ast.IndexListExpr:
			expr = e.X
			continue
		}
		break
	}
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	if !ok || pkg.Name != "ui" {
		return false
	}
	return sel.Sel.Name == "Element" || strings.HasSuffix(sel.Sel.Name, "Element")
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
