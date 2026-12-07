package repo

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"

	"github.com/vleny/vleny-ui/theme"
	vlenyui "github.com/vleny/vleny-ui/ui"
)

// The site's frontmatter names the Go symbols a page covers. These tests are
// the executable form of the rule that an API change lands with its docs: a
// rename, an unexported symbol or a moved page fails here instead of drifting
// quietly until someone reads the site.

type docPage struct {
	path    string
	family  string
	title   string
	summary string
	entries []string
	order   int
	source  string
	api     string
}

func sitePages(t *testing.T) []docPage {
	t.Helper()
	root := filepath.Join(repoRoot(t), "website", "src", "content", "docs")
	var pages []docPage
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".md") {
			return nil
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		p, ok := parsePage(path, string(body))
		if !ok {
			t.Errorf("%s: no frontmatter", path)
			return nil
		}
		pages = append(pages, p)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) == 0 {
		t.Fatalf("%s: no pages found", root)
	}
	return pages
}

func parsePage(path, body string) (docPage, bool) {
	const fence = "---"
	if !strings.HasPrefix(body, fence) {
		return docPage{}, false
	}
	rest := body[len(fence):]
	end := strings.Index(rest, "\n"+fence)
	if end < 0 {
		return docPage{}, false
	}
	fm := rest[:end]
	p := docPage{
		path:   path,
		family: filepath.Base(filepath.Dir(path)),
	}
	inEntries := false
	for _, line := range strings.Split(fm, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "- ") {
			if inEntries {
				p.entries = append(p.entries, strings.Trim(strings.TrimSpace(trimmed[2:]), `"`))
			}
			continue
		}
		inEntries = false
		key, value, ok := strings.Cut(trimmed, ":")
		if !ok {
			continue
		}
		value = strings.Trim(strings.TrimSpace(value), `"`)
		switch key {
		case "title":
			p.title = value
		case "summary":
			p.summary = value
		case "entries":
			inEntries = true
		case "order":
			p.order, _ = strconv.Atoi(value)
		case "source":
			p.source = value
		case "api":
			p.api = value
		}
	}
	return p, true
}

type goSymbols struct {
	top     map[string]bool
	methods map[string]bool
}

// loadGoSymbols reads the exported API per package directory, because a page's
// entry names a symbol in the package its source link points at: two packages
// can export the same short name. Directory keys stay relative to the module
// root; only the reads are joined to it.
func loadGoSymbols(t *testing.T) map[string]goSymbols {
	t.Helper()
	root := repoRoot(t)
	out := map[string]goSymbols{}
	dirs := []string{"ui", "theme", filepath.Join("ui", "graph")}
	fset := token.NewFileSet()
	for _, dir := range dirs {
		s := goSymbols{top: map[string]bool{}, methods: map[string]bool{}}
		entries, err := os.ReadDir(filepath.Join(root, dir))
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			name := entry.Name()
			if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				continue
			}
			file, err := parser.ParseFile(fset, filepath.Join(root, dir, name), nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			for _, decl := range file.Decls {
				switch d := decl.(type) {
				case *ast.FuncDecl:
					if !d.Name.IsExported() {
						continue
					}
					if d.Recv != nil {
						s.methods[d.Name.Name] = true
					} else {
						s.top[d.Name.Name] = true
					}
				case *ast.GenDecl:
					for _, spec := range d.Specs {
						switch sp := spec.(type) {
						case *ast.TypeSpec:
							if sp.Name.IsExported() {
								s.top[sp.Name.Name] = true
							}
						case *ast.ValueSpec:
							for _, n := range sp.Names {
								if n.IsExported() {
									s.top[n.Name] = true
								}
							}
						}
					}
				}
			}
		}
		out[dir] = s
	}
	return out
}

// resolve finds the package a page's entry belongs to: its own source package
// first, then any package that exports that name.
func resolve(symbols map[string]goSymbols, pageDir, name string) (string, bool) {
	if s, ok := symbols[pageDir]; ok && s.has(name) {
		return pageDir, true
	}
	for _, dir := range []string{"ui", "theme", filepath.Join("ui", "graph")} {
		if symbols[dir].has(name) {
			return dir, true
		}
	}
	return "", false
}

func (s goSymbols) has(name string) bool {
	return s.top[name] || s.methods[name]
}

// resolveForEntry prefers the package an entry itself names ("theme.Of"), then
// the page's source package, then any package that exports the name. Two
// packages can export the same short name; the entry prefix keeps them apart.
func resolveForEntry(symbols map[string]goSymbols, page docPage, entry, name string) (string, bool) {
	if i := strings.Index(entry, "."); i >= 0 {
		prefix := strings.TrimSpace(entry[:i])
		if prefix == "theme" || prefix == "graph" {
			dir := prefix
			if prefix == "theme" {
				dir = "theme"
			} else {
				dir = filepath.Join("ui", prefix)
			}
			if s, ok := symbols[dir]; ok && s.has(name) {
				return dir, true
			}
		}
	}
	return resolve(symbols, pageDir(page), name)
}

// pageDir is the package directory a page's source link names, in the form the
// symbol loader uses.
func pageDir(page docPage) string {
	const blob = "/blob/main/"
	i := strings.Index(page.source, blob)
	if i < 0 {
		return ""
	}
	return filepath.ToSlash(filepath.Dir(page.source[i+len(blob):]))
}

// documentedNames splits an entry such as "Source / Sink / Binding" or
// "theme.Mix" into its Go identifiers.
func documentedNames(entry string) []string {
	var names []string
	for _, part := range strings.Split(entry, "/") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if i := strings.LastIndex(part, "."); i >= 0 {
			part = part[i+1:]
		}
		names = append(names, part)
	}
	return names
}

func TestDocsNameRealSymbols(t *testing.T) {
	symbols := loadGoSymbols(t)
	pages := sitePages(t)
	seen := map[string]string{}
	for _, page := range pages {
		for _, entry := range page.entries {
			for _, name := range documentedNames(entry) {
				dir, ok := resolveForEntry(symbols, page, entry, name)
				if !ok {
					t.Errorf("%s: entry %q does not name an exported Go symbol", page.path, entry)
					continue
				}
				key := dir + "." + name
				if prev, ok := seen[key]; ok {
					t.Errorf("%s documents %s, already documented by %s", page.path, key, prev)
				} else {
					seen[key] = page.path
				}
			}
		}
	}
}

// Every exported constructor is a page entry. A new control without docs, or a
// page whose entry was dropped during an edit, fails here. A constructor is any
// exported top-level function returning a MyGo element; MyGo 1.0 constructors
// take no *ui.Context, so the return type is what identifies one now.
func TestEveryConstructorIsDocumented(t *testing.T) {
	pages := sitePages(t)
	documented := map[string]bool{}
	for _, page := range pages {
		for _, entry := range page.entries {
			for _, name := range documentedNames(entry) {
				documented[name] = true
			}
		}
	}
	root := repoRoot(t)
	fset := token.NewFileSet()
	for _, dir := range []string{"ui"} {
		entries, err := os.ReadDir(filepath.Join(root, dir))
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			name := entry.Name()
			if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				continue
			}
			file, err := parser.ParseFile(fset, filepath.Join(root, dir, name), nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Recv != nil || !fn.Name.IsExported() {
					continue
				}
				if !returnsElement(fn.Type.Results) {
					continue
				}
				if !documented[fn.Name.Name] {
					t.Errorf("%s: constructor %s has no docs entry (add it to a page in website/src/content/docs)", filepath.Join(dir, name), fn.Name.Name)
				}
			}
		}
	}
}

func TestDocsFrontmatterAndFamilies(t *testing.T) {
	root := repoRoot(t)
	pages := sitePages(t)
	familyFile, err := os.ReadFile(filepath.Join(root, "website", "src", "data", "families.ts"))
	if err != nil {
		t.Fatal(err)
	}
	slugs := map[string]bool{}
	for _, m := range regexp.MustCompile(`slug: "([^"]+)"`).FindAllStringSubmatch(string(familyFile), -1) {
		slugs[m[1]] = true
	}
	if len(slugs) == 0 {
		t.Fatal("families.ts names no family")
	}
	orders := map[string]map[int]string{}
	titles := map[string]bool{}
	for _, page := range pages {
		if page.title == "" || page.summary == "" || len(page.entries) == 0 {
			t.Errorf("%s: title, summary and entries are required", page.path)
		}
		if !slugs[page.family] {
			t.Errorf("%s: family %q is missing from families.ts", page.path, page.family)
		}
		if titles[page.title] {
			t.Errorf("%s: duplicate page title %q", page.path, page.title)
		}
		titles[page.title] = true
		if orders[page.family] == nil {
			orders[page.family] = map[int]string{}
		}
		if prev, ok := orders[page.family][page.order]; ok {
			t.Errorf("%s and %s share order %d in family %q", prev, page.path, page.order, page.family)
		}
		orders[page.family][page.order] = page.path

		if page.source != "" {
			const blob = "/blob/main/"
			if i := strings.Index(page.source, blob); i >= 0 {
				path := page.source[i+len(blob):]
				if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(path))); err != nil {
					t.Errorf("%s: source %q does not exist", page.path, path)
				}
			}
		}
		if page.api != "" {
			if i := strings.Index(page.api, "#"); i >= 0 {
				anchor := page.api[i+1:]
				covered := false
				for _, entry := range page.entries {
					for _, name := range documentedNames(entry) {
						if name == anchor {
							covered = true
						}
					}
				}
				if !covered {
					t.Errorf("%s: api anchor %q is not in entries", page.path, anchor)
				}
			}
		}
		checkSectionOrder(t, page)
	}
	for family, byOrder := range orders {
		for i := range len(byOrder) {
			if _, ok := byOrder[i]; !ok {
				t.Errorf("family %q: order %d is not used", family, i)
			}
		}
	}
	for slug := range slugs {
		if _, err := os.Stat(filepath.Join(root, "website", "src", "content", "families", slug+".md")); err != nil {
			t.Errorf("families.ts names %q but content/families/%s.md is missing", slug, slug)
		}
	}

	picks := regexp.MustCompile(`entry: "([^"]+)"`).FindAllStringSubmatch(string(familyFile), -1)
	documented := map[string]bool{}
	for _, page := range pages {
		for _, entry := range page.entries {
			for _, name := range documentedNames(entry) {
				documented[name] = true
			}
		}
	}
	for _, p := range picks {
		raw := p[1]
		ok := titles[raw]
		for _, name := range documentedNames(raw) {
			if titles[name] || documented[name] {
				ok = true
			}
		}
		if !ok {
			t.Errorf("families.ts pick %q is neither a page title nor a documented symbol", raw)
		}
	}
}

func checkSectionOrder(t *testing.T, page docPage) {
	t.Helper()
	body, err := os.ReadFile(page.path)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"## 用法", "## 签名", "## 参数", "## 行为与约束"}
	last := -1
	for _, line := range strings.Split(string(body), "\n") {
		line = strings.TrimSuffix(line, "\r")
		for i, heading := range want {
			if line == heading {
				if i < last {
					t.Errorf("%s: %q is out of order", page.path, heading)
				}
				last = i
			}
		}
	}
}

func TestSiteTokensMirrorTheKit(t *testing.T) {
	root := repoRoot(t)
	body, err := os.ReadFile(filepath.Join(root, "website", "src", "styles", "tokens.css"))
	if err != nil {
		t.Fatal(err)
	}
	tokens := parseCSSVariables(string(body))

	// Radii and the type scale mirror theme/tokens.go and ui/tokens.go.
	tk := theme.Light()
	numbers := []struct {
		css  string
		want float32
	}{
		{"--radius-xs", tk.RadiusXS}, {"--radius-sm", tk.RadiusSM}, {"--radius-md", tk.RadiusMD},
		{"--radius-lg", tk.RadiusLG}, {"--radius-xl", tk.RadiusXL},
		{"--text-meta", vlenyui.MetaSize}, {"--text-body", vlenyui.BodySize}, {"--text-title", vlenyui.TitleSize},
		{"--text-page", vlenyui.PageTitleSize}, {"--text-display", vlenyui.MetricSize},
	}
	for _, n := range numbers {
		raw, ok := tokens[n.css]
		if !ok {
			t.Errorf("tokens.css: %s is missing", n.css)
			continue
		}
		got, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(raw), "px"), 32)
		if err != nil {
			t.Errorf("tokens.css: %s = %q: %v", n.css, raw, err)
			continue
		}
		if float32(got) != n.want {
			t.Errorf("tokens.css: %s = %v, want %v", n.css, got, n.want)
		}
	}
	durations := []struct {
		css  string
		want float32
	}{
		{"--dur-faster", float32(vlenyui.MotionFaster.Milliseconds())},
		{"--dur-fast", float32(vlenyui.MotionFast.Milliseconds())},
		{"--dur-normal", float32(vlenyui.MotionNormal.Milliseconds())},
	}
	for _, d := range durations {
		raw := strings.TrimSpace(tokens[d.css])
		got, err := strconv.ParseFloat(strings.TrimSuffix(raw, "ms"), 32)
		if err != nil || float32(got) != d.want {
			t.Errorf("tokens.css: %s = %q, want %vms", d.css, raw, d.want)
		}
	}

	light, dark := theme.Light(), theme.Dark()
	colors := []struct {
		css         string
		light, dark style.Color
	}{
		{"--canvas", light.Canvas, dark.Canvas},
		{"--surface", light.Surface, dark.Surface},
		{"--surface-raised", light.SurfaceRaised, dark.SurfaceRaised},
		{"--surface-overlay", light.SurfaceOverlay, dark.SurfaceOverlay},
		{"--surface-input", light.SurfaceInput, dark.SurfaceInput},
		{"--control-fill", light.ControlFill, dark.ControlFill},
		{"--control-fill-hover", light.ControlFillHover, dark.ControlFillHover},
		{"--control-fill-pressed", light.ControlFillPressed, dark.ControlFillPressed},
		{"--control-stroke", light.ControlStroke, dark.ControlStroke},
		{"--control-stroke-strong", light.ControlStrokeStrong, dark.ControlStrokeStrong},
		{"--fill", light.FillStrong, dark.FillStrong},
		{"--fill-secondary", light.Fill, dark.Fill},
		{"--fill-tertiary", light.FillSubtle, dark.FillSubtle},
		{"--border", light.Border, dark.Border},
		{"--border-hairline", light.BorderHairline, dark.BorderHairline},
		{"--border-strong", light.BorderStrong, dark.BorderStrong},
		{"--border-disabled", light.BorderDisabled, dark.BorderDisabled},
		{"--text", light.TextPrimary, dark.TextPrimary},
		{"--text-secondary", light.TextSecondary, dark.TextSecondary},
		{"--text-tertiary", light.TextTertiary, dark.TextTertiary},
		{"--text-description", light.TextDescription, dark.TextDescription},
		{"--text-label", light.TextLabel, dark.TextLabel},
		{"--text-disabled", light.TextDisabled, dark.TextDisabled},
		{"--text-placeholder", light.TextPlaceholder, dark.TextPlaceholder},
		{"--icon", light.Icon, dark.Icon},
		{"--icon-hover", light.IconHover, dark.IconHover},
		{"--accent", light.Accent, dark.Accent},
		{"--accent-hover", light.AccentHover, dark.AccentHover},
		{"--accent-active", light.AccentActive, dark.AccentActive},
		{"--accent-fg", light.AccentForeground, dark.AccentForeground},
		{"--accent-subtle", light.AccentSubtle, dark.AccentSubtle},
		{"--accent-border", light.AccentBorder, dark.AccentBorder},
		{"--primary", light.Primary, dark.Primary},
		{"--primary-hover", light.PrimaryHover, dark.PrimaryHover},
		{"--primary-active", light.PrimaryActive, dark.PrimaryActive},
		{"--primary-fg", light.PrimaryForeground, dark.PrimaryForeground},
		{"--success", light.Success, dark.Success},
		{"--success-bg", light.SuccessSubtle, dark.SuccessSubtle},
		{"--success-border", light.SuccessBorder, dark.SuccessBorder},
		{"--error", light.Error, dark.Error},
		{"--error-bg", light.ErrorSubtle, dark.ErrorSubtle},
		{"--error-border", light.ErrorBorder, dark.ErrorBorder},
		{"--error-fill", light.ErrorFill, dark.ErrorFill},
		{"--error-on-fill", light.ErrorOnFill, dark.ErrorOnFill},
		{"--warning", light.Warning, dark.Warning},
		{"--warning-bg", light.WarningSubtle, dark.WarningSubtle},
		{"--warning-border", light.WarningBorder, dark.WarningBorder},
		{"--info", light.Info, dark.Info},
		{"--info-bg", light.InfoSubtle, dark.InfoSubtle},
		{"--info-border", light.InfoBorder, dark.InfoBorder},
	}
	for _, c := range colors {
		raw, ok := tokens[c.css]
		if !ok {
			t.Errorf("tokens.css: %s is missing", c.css)
			continue
		}
		gotLight, gotDark, err := parseCSSColorPair(raw)
		if err != nil {
			t.Errorf("tokens.css: %s = %q: %v", c.css, raw, err)
			continue
		}
		if gotLight != c.light || gotDark != c.dark {
			t.Errorf("tokens.css: %s = %v / %v, want %v / %v", c.css, gotLight, gotDark, c.light, c.dark)
		}
	}
}

func parseCSSVariables(css string) map[string]string {
	out := map[string]string{}
	re := regexp.MustCompile(`(?m)^\s*(--[a-z0-9-]+):\s*([^;]+);`)
	for _, m := range re.FindAllStringSubmatch(css, -1) {
		out[m[1]] = strings.TrimSpace(m[2])
	}
	return out
}

// parseCSSColorPair reads either a plain color or light-dark(light, dark).
func parseCSSColorPair(raw string) (style.Color, style.Color, error) {
	raw = strings.TrimSpace(raw)
	if !strings.HasPrefix(raw, "light-dark(") {
		c, err := parseCSSColor(raw)
		return c, c, err
	}
	inner := strings.TrimSuffix(strings.TrimPrefix(raw, "light-dark("), ")")
	parts := splitTopLevel(inner)
	if len(parts) != 2 {
		return style.Color{}, style.Color{}, fmt.Errorf("light-dark needs two colors")
	}
	light, err := parseCSSColor(parts[0])
	if err != nil {
		return style.Color{}, style.Color{}, err
	}
	dark, err := parseCSSColor(parts[1])
	return light, dark, err
}

func splitTopLevel(s string) []string {
	var parts []string
	depth, start := 0, 0
	for i, r := range s {
		switch r {
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 0 {
				parts = append(parts, strings.TrimSpace(s[start:i]))
				start = i + 1
			}
		}
	}
	parts = append(parts, strings.TrimSpace(s[start:]))
	return parts
}

func parseCSSColor(s string) (style.Color, error) {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "#") {
		hex := strings.TrimPrefix(s, "#")
		if len(hex) != 6 {
			return style.Color{}, fmt.Errorf("unsupported hex %q", s)
		}
		v, err := strconv.ParseUint(hex, 16, 32)
		if err != nil {
			return style.Color{}, err
		}
		return style.RGB(uint8(v>>16), uint8(v>>8), uint8(v)), nil
	}
	if strings.HasPrefix(s, "rgba(") {
		inner := strings.TrimSuffix(strings.TrimPrefix(s, "rgba("), ")")
		parts := strings.Split(inner, ",")
		if len(parts) != 4 {
			return style.Color{}, fmt.Errorf("rgba needs four values")
		}
		var values [3]uint8
		for i := range 3 {
			v, err := strconv.Atoi(strings.TrimSpace(parts[i]))
			if err != nil {
				return style.Color{}, err
			}
			values[i] = uint8(v)
		}
		alpha, err := strconv.ParseFloat(strings.TrimSpace(parts[3]), 32)
		if err != nil {
			return style.Color{}, err
		}
		return style.RGBA(values[0], values[1], values[2], float32(alpha)), nil
	}
	return style.Color{}, fmt.Errorf("unsupported color %q", s)
}

// findOnly takes exactly one path from a glob. A pattern matching nothing or
// several files is a bug in this test, not a repo state to report politely.
func findOnly(t *testing.T, glob string) string {
	t.Helper()
	matches, err := filepath.Glob(glob)
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 1 {
		t.Fatalf("%s matches %d files, want exactly one", glob, len(matches))
	}
	return matches[0]
}

// requireVersionRefs fails when path has no reference matching pattern, or
// when any reference captures something other than want. It is how the
// toolchain test catches one prose or workflow file drifting from go.mod.
func requireVersionRefs(t *testing.T, path, pattern, want, what string) {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	matches := regexp.MustCompile(pattern).FindAllStringSubmatch(string(body), -1)
	if len(matches) == 0 {
		t.Errorf("%s: no %s reference matching %q", path, what, pattern)
		return
	}
	for _, m := range matches {
		if m[1] != want {
			t.Errorf("%s: %s = %s, want %s", path, what, m[1], want)
		}
	}
}

// The CLI, CI, the justfile and the public descriptions all pin the same
// toolchain; a bump in one without the others is a silent mismatch.
func TestToolchainVersionsAgree(t *testing.T) {
	root := repoRoot(t)
	gomod, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	goVersion := regexp.MustCompile(`(?m)^go (\S+)$`).FindStringSubmatch(string(gomod))
	if goVersion == nil {
		t.Fatal("go.mod has no go directive")
	}
	if want := "1.27.3"; goVersion[1] != want {
		t.Errorf("go.mod: go %s, want %s", goVersion[1], want)
	}
	mygo := regexp.MustCompile(`(?m)^require github\.com/egoist/mygo (\S+)$`).FindStringSubmatch(string(gomod))
	if mygo == nil {
		t.Fatal("go.mod has no MyGo requirement")
	}
	goWant, mygoWant := goVersion[1], mygo[1]

	justfile, err := os.ReadFile(filepath.Join(root, "justfile"))
	if err != nil {
		t.Fatal(err)
	}
	just := regexp.MustCompile(`(?m)^mygo_version := "(\S+)"`).FindStringSubmatch(string(justfile))
	if just == nil || just[1] != mygoWant {
		t.Errorf("justfile mygo_version = %v, go.mod requires %s", just, mygoWant)
	}

	ciPath := findOnly(t, filepath.Join(root, ".github", "workflows", "ci.yml"))
	ci, err := os.ReadFile(ciPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(ci), "go-version-file: go.mod") {
		t.Error("ci.yml does not read the Go version from go.mod")
	}
	requireVersionRefs(t, ciPath, `mygo@(\S+)`, mygoWant, "MyGo tool")
	pages := findOnly(t, filepath.Join(root, ".github", "workflows", "pages.yml"))
	requireVersionRefs(t, pages, `mygo@(\S+)`, mygoWant, "MyGo tool")

	// The versions a reader is told to install, and the version the site's
	// front page advertises, must match the module they are installing.
	requireVersionRefs(t, filepath.Join(root, "README.md"), `Go ([0-9]+\.[0-9]+\.[0-9]+)\+`, goWant, "Go version")
	requireVersionRefs(t, filepath.Join(root, "README.md"), `MyGo (v[0-9][0-9A-Za-z.\-]*)`, mygoWant, "MyGo version")
	requireVersionRefs(t, filepath.Join(root, "website", "src", "pages", "index.astro"), `MyGo (v[0-9][0-9A-Za-z.\-]*)`, mygoWant, "MyGo version")
	requireVersionRefs(t, filepath.Join(root, "website", "src", "pages", "llms.txt.ts"), `Go ([0-9]+\.[0-9]+\.[0-9]+)\+`, goWant, "Go version")
	requireVersionRefs(t, filepath.Join(root, "website", "src", "pages", "llms.txt.ts"), `MyGo (v[0-9][0-9A-Za-z.\-]*)`, mygoWant, "MyGo version")
}

// The site's package version is the tag the docs describe. A release bump that
// skips package.json leaves the site footer and llms.txt on the old number.
func TestSiteVersionMatchesLatestTag(t *testing.T) {
	root := repoRoot(t)
	pkg, err := os.ReadFile(filepath.Join(root, "website", "package.json"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`"version":\s*"([^"]+)"`).FindStringSubmatch(string(pkg))
	if m == nil {
		t.Fatal("website/package.json has no version")
	}
	want := strings.TrimPrefix(latestTag(t), "v")
	if m[1] != want {
		t.Errorf("website/package.json version = %s, latest tag is %s; bump it in the release commit", m[1], want)
	}
}

func latestTag(t *testing.T) string {
	t.Helper()
	cmd := exec.Command("git", "describe", "--tags", "--abbrev=0")
	cmd.Dir = repoRoot(t)
	out, err := cmd.Output()
	if err != nil {
		// CI checks out the repo; a checkout without tags would turn the site
		// version gate into a permanent no-op, so fail there instead of
		// skipping. Locally a fresh clone may legitimately have no tags.
		if os.Getenv("CI") != "" {
			t.Fatalf("no tags in CI; the checkout must fetch tags: %v", err)
		}
		t.Skipf("no tags: %v", err)
	}
	return strings.TrimSpace(string(out))
}

// The site's family intros embed a gallery PNG rendered by `just previews`. A
// renamed or added page without a preview leaves the catalog with a hole; the
// built-in walk keeps the check close to the thing it guards.
func TestEveryFamilyHasAPreview(t *testing.T) {
	root := repoRoot(t)
	families, err := os.ReadDir(filepath.Join(root, "website", "src", "content", "families"))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range families {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		path := filepath.Join(root, "website", "src", "content", "families", entry.Name())
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		m := regexp.MustCompile(`(?m)^preview:\s*"([^"]+)"`).FindStringSubmatch(string(body))
		if m == nil {
			t.Errorf("%s: no preview", path)
			continue
		}
		preview := filepath.Join(filepath.Dir(path), filepath.FromSlash(m[1]))
		if _, err := os.Stat(preview); err != nil {
			t.Errorf("%s: preview %q does not exist; run `just previews`", path, m[1])
		}
	}
}

// The gallery pages `just previews` renders must exist, and its output
// directory must be the one the site reads: a stale path here writes the PNGs
// where Astro never looks, and the catalog silently shows no previews.
func TestPreviewRecipeTargetsTheSite(t *testing.T) {
	root := repoRoot(t)
	justfile, err := os.ReadFile(filepath.Join(root, "justfile"))
	if err != nil {
		t.Fatal(err)
	}
	text := strings.ReplaceAll(string(justfile), "\r\n", "\n")
	start := strings.Index(text, "previews:")
	if start < 0 {
		t.Fatal("justfile has no previews recipe")
	}
	recipe := text[start:]
	forLine := regexp.MustCompile(`(?s)for page in (.+?); do`).FindStringSubmatch(recipe)
	if forLine == nil {
		t.Fatal("could not parse the previews recipe page list")
	}
	pages := strings.Fields(strings.ReplaceAll(forLine[1], `\`, ""))
	if len(pages) == 0 {
		t.Fatal("the previews recipe names no pages")
	}

	all, err := os.ReadFile(filepath.Join(root, "cmd", "gallery", "pages.go"))
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]bool{}
	for _, m := range regexp.MustCompile(`id: "([a-z]+)", label`).FindAllStringSubmatch(string(all), -1) {
		ids[m[1]] = true
	}
	for _, page := range pages {
		if !ids[page] {
			t.Errorf("just previews renders %q, but no gallery page has that id", page)
		}
	}

	pngLine := regexp.MustCompile(`just png "\$page" "([^"]*)\$page\.png"`).FindStringSubmatch(recipe)
	if pngLine == nil {
		t.Fatal("could not find the preview output path")
	}
	outDir := filepath.Join(root, filepath.Dir(filepath.FromSlash(pngLine[1])))
	if _, err := os.Stat(outDir); err != nil {
		t.Errorf("just previews writes to %s, which is not the site's asset directory", outDir)
	}
}
