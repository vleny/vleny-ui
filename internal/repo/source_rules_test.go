package repo

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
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

const (
	mygoStyleImport = "github.com/egoist/mygo/style"
	mygoUIImport    = "github.com/egoist/mygo/ui"
)

// libraryFiles walks every library Go package in the repository, not just the
// top of a fixed set of folders: a package added below ui/ or internal/ is
// still part of the boundary. The apps under cmd/ and the site sources are
// not library code and are left out. Paths are absolute, joined to the module
// root, because the checks run from internal/repo.
func libraryFiles(t *testing.T) []string {
	t.Helper()
	root := repoRoot(t)
	var files []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			name := d.Name()
			if strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") {
				files = append(files, p)
			}
			return nil
		}
		if p == root {
			return nil
		}
		// Hidden directories hold tooling, not sources; the app, site and
		// generated trees are outside the library rules.
		if strings.HasPrefix(d.Name(), ".") {
			return filepath.SkipDir
		}
		switch d.Name() {
		case "cmd", "website", "testdata", "node_modules", "dist", "preview":
			return filepath.SkipDir
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// packageImports maps each import's local name, including an alias, to its
// import path. Rules must identify a package by where it comes from, not by
// the conventional identifier a file happens to use for it.
func packageImports(file *ast.File) map[string]string {
	imports := map[string]string{}
	for _, imp := range file.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		name := path.Base(p)
		if imp.Name != nil {
			name = imp.Name.Name
		}
		imports[name] = p
	}
	return imports
}

// importsPackage reports whether the file imports importPath under name.
func importsPackage(imports map[string]string, name, importPath string) bool {
	return imports[name] == importPath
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
	root := repoRoot(t)
	fset := token.NewFileSet()
	for _, path := range libraryFiles(t) {
		// theme defines the palette; the rule is that components read it.
		relative, err := filepath.Rel(root, path)
		if err != nil {
			t.Fatal(err)
		}
		relative = filepath.ToSlash(relative)
		if strings.HasPrefix(relative, "theme/") || strings.HasPrefix(relative, "internal/") {
			continue
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		imports := packageImports(file)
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
				if isColorType(node.Type, imports) && len(node.Elts) > 0 {
					t.Errorf("%s: style.Color{...} is not a color value; use style.RGB/RGBA/Hex", fset.Position(node.Pos()))
				}
			case *ast.CallExpr:
				name, ok := styleColorCall(node.Fun, imports)
				if !ok {
					return true
				}
				switch name {
				case "RGB", "RGBA", "Hex":
				default:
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
					t.Errorf("%s: style.%s with literal components is a hard-coded color", fset.Position(node.Pos()), name)
				}
			}
			return true
		})
	}
}

// styleColorCall names the constructor when fun is a style.RGB, style.RGBA or
// style.Hex call, whether the package is imported under its own name, an
// alias, or dotted into the file.
func styleColorCall(fun ast.Expr, imports map[string]string) (string, bool) {
	switch f := fun.(type) {
	case *ast.SelectorExpr:
		pkg, ok := f.X.(*ast.Ident)
		if !ok || !importsPackage(imports, pkg.Name, mygoStyleImport) {
			return "", false
		}
		return f.Sel.Name, true
	case *ast.Ident:
		if importsPackage(imports, ".", mygoStyleImport) {
			return f.Name, true
		}
	}
	return "", false
}

// isColorType reports whether expr names style.Color, through the package's
// own name, an alias, or a dot import.
func isColorType(expr ast.Expr, imports map[string]string) bool {
	switch e := expr.(type) {
	case *ast.SelectorExpr:
		pkg, ok := e.X.(*ast.Ident)
		return ok && e.Sel.Name == "Color" && importsPackage(imports, pkg.Name, mygoStyleImport)
	case *ast.Ident:
		return e.Name == "Color" && importsPackage(imports, ".", mygoStyleImport)
	}
	return false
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
		imports := packageImports(file)
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || !fn.Name.IsExported() {
				continue
			}
			if isContextType(fn.Type.Params, imports) {
				t.Errorf("%s: %s takes *ui.Context; a constructor attaches to the current parent, use ui.Current() inside", fset.Position(fn.Pos()), fn.Name.Name)
			}
		}
	}
}

func isContextType(params *ast.FieldList, imports map[string]string) bool {
	if params == nil {
		return false
	}
	for _, field := range params.List {
		if isContextField(field.Type, imports) {
			return true
		}
	}
	return false
}

func isContextField(expr ast.Expr, imports map[string]string) bool {
	star, ok := expr.(*ast.StarExpr)
	if !ok {
		return false
	}
	switch e := star.X.(type) {
	case *ast.SelectorExpr:
		pkg, ok := e.X.(*ast.Ident)
		return ok && e.Sel.Name == "Context" && importsPackage(imports, pkg.Name, mygoUIImport)
	case *ast.Ident:
		// A dot import of MyGo's ui package leaves Context unqualified.
		return e.Name == "Context" && importsPackage(imports, ".", mygoUIImport)
	}
	return false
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
	root := repoRoot(t)
	decisions, err := os.ReadFile(filepath.Join(root, "docs", "DECISIONS.md"))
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
