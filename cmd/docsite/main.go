// Command docsite renders the component documentation in website/.
//
// The source tree is website/src: site.json holds the navigation order and
// short metadata, families/*.html holds one family intro each, and
// docs/<family>/<id>.html holds one component body each. The command writes
// website/components.html, one overview per family and one page per component.
package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

//go:embed templates/*.html
var templateFS embed.FS

// site is the generated navigation model. The content itself stays in HTML
// fragments, so writers do not need to escape it into JSON.
type site struct {
	Version          string   `json:"version"`
	IndexDescription string   `json:"indexDescription"`
	IndexLead        string   `json:"indexLead"`
	Families         []family `json:"families"`
}

type family struct {
	Slug        string      `json:"slug"`
	Anchor      string      `json:"anchor"`
	Name        string      `json:"name"`
	Latin       string      `json:"latin"`
	Blurb       string      `json:"blurb"`
	Description string      `json:"description"`
	Components  []component `json:"components"`
}

type component struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Kind    string `json:"kind"`
	Summary string `json:"summary"`
}

// familyView adds the URLs that depend on the depth of the rendered page.
type familyView struct {
	family
	URL             string
	Current         bool
	OverviewCurrent bool
	Links           []link
}

type link struct {
	Name    string
	Summary string
	URL     string
	Active  bool
}

type pageView struct {
	Root              string
	Title             string
	Description       string
	OgDescription     string
	OgType            string
	Version           string
	ComponentsCurrent bool

	IndexLead template.HTML
	Families  []familyView
	Family    *familyView
	Component *component

	Lead    template.HTML
	Preview template.HTML
	Guide   template.HTML
	Note    template.HTML
	Body    template.HTML

	Prev *link
	Next *link
}

var familyMarker = regexp.MustCompile(`(?m)^<!-- (lead|preview|guide|note) -->\s*$`)

func main() {
	src := flag.String("src", filepath.Join("website", "src"), "source directory")
	out := flag.String("out", "website", "output directory")
	flag.Parse()

	if err := run(*src, *out); err != nil {
		fmt.Fprintln(os.Stderr, "docsite:", err)
		os.Exit(1)
	}
}

func run(srcDir, outDir string) error {
	var model site
	raw, err := os.ReadFile(filepath.Join(srcDir, "site.json"))
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, &model); err != nil {
		return err
	}
	if len(model.Families) == 0 {
		return fmt.Errorf("site.json has no families")
	}
	// components/ is removed before it is rebuilt. Refuse any output directory
	// that does not look like the site, so a mistyped -out cannot delete an
	// unrelated components directory.
	if _, err := os.Stat(filepath.Join(outDir, "assets", "site.css")); err != nil {
		return fmt.Errorf("%s is not the website directory: %w", outDir, err)
	}

	tmpl, err := template.New("").ParseFS(templateFS, "templates/*.html")
	if err != nil {
		return err
	}

	var outputs []output
	index, err := buildIndex(tmpl, outDir, &model)
	if err != nil {
		return err
	}
	outputs = append(outputs, index)
	for i := range model.Families {
		pages, err := buildFamily(tmpl, srcDir, outDir, &model, i)
		if err != nil {
			return err
		}
		outputs = append(outputs, pages...)

		pages, err = buildComponents(tmpl, srcDir, outDir, &model, i)
		if err != nil {
			return err
		}
		outputs = append(outputs, pages...)
	}

	// Nothing is written until every source has been read and every page has
	// been rendered, so a missing fragment cannot leave a half-rebuilt tree.
	// Everything under components/ is generated; removing it first drops pages
	// whose source disappeared.
	if err := os.RemoveAll(filepath.Join(outDir, "components")); err != nil {
		return err
	}
	for _, page := range outputs {
		if err := writeFile(page.path, page.data); err != nil {
			return err
		}
	}
	return nil
}

// output is one rendered file, held in memory until the whole tree is valid.
type output struct {
	path string
	data []byte
}

func buildIndex(tmpl *template.Template, outDir string, model *site) (output, error) {
	families := buildFamilies(model, "", "", "", true)
	v := &pageView{
		Root:              "",
		Title:             "组件 — Vleny UI",
		Description:       model.IndexDescription,
		OgDescription:     "按用途浏览控件，名称打开独立页面。",
		OgType:            "website",
		Version:           model.Version,
		ComponentsCurrent: true,
		IndexLead:         template.HTML("<p class=\"page-lead\">" + model.IndexLead + "</p>"),
		Families:          families,
	}
	data, err := render(tmpl, "index-body", v)
	if err != nil {
		return output{}, err
	}
	return output{path: filepath.Join(outDir, "components.html"), data: data}, nil
}

func buildFamily(tmpl *template.Template, srcDir, outDir string, model *site, i int) ([]output, error) {
	f := &model.Families[i]
	fragments, err := readFamily(srcDir, f.Slug)
	if err != nil {
		return nil, err
	}

	families := buildFamilies(model, "../", f.Slug, "", false)
	v := &pageView{
		Root:              "../",
		Title:             f.Name + " — Vleny UI 组件文档",
		Description:       f.Description,
		OgDescription:     f.Blurb,
		OgType:            "article",
		Version:           model.Version,
		ComponentsCurrent: true,
		Families:          families,
		Family:            &families[i],
		Lead:              fragments["lead"],
		Preview:           fragments["preview"],
		Guide:             fragments["guide"],
		Note:              fragments["note"],
	}
	data, err := render(tmpl, "family-body", v)
	if err != nil {
		return nil, err
	}
	return []output{{path: filepath.Join(outDir, "components", f.Slug+".html"), data: data}}, nil
}

func buildComponents(tmpl *template.Template, srcDir, outDir string, model *site, i int) ([]output, error) {
	f := &model.Families[i]
	outputs := make([]output, 0, len(f.Components))
	for j := range f.Components {
		c := &f.Components[j]
		body, err := readDoc(srcDir, f.Slug, c.ID)
		if err != nil {
			return nil, err
		}

		families := buildFamilies(model, "../../", f.Slug, c.ID, false)
		v := &pageView{
			Root:              "../../",
			Title:             c.Name + " — Vleny UI 组件文档",
			Description:       c.Summary,
			OgDescription:     c.Summary,
			OgType:            "article",
			Version:           model.Version,
			ComponentsCurrent: true,
			Families:          families,
			Family:            &families[i],
			Component:         c,
			Body:              body,
		}
		if j > 0 {
			p := f.Components[j-1]
			v.Prev = &link{Name: p.Name, URL: componentURL("../../", f.Slug, p.ID)}
		}
		if j+1 < len(f.Components) {
			n := f.Components[j+1]
			v.Next = &link{Name: n.Name, URL: componentURL("../../", f.Slug, n.ID)}
		}

		data, err := render(tmpl, "component-body", v)
		if err != nil {
			return nil, err
		}
		target := filepath.Join(outDir, "components", f.Slug, c.ID+".html")
		outputs = append(outputs, output{path: target, data: data})
	}
	return outputs, nil
}

func buildFamilies(model *site, root, currentFamily, currentComponent string, index bool) []familyView {
	families := make([]familyView, 0, len(model.Families))
	for _, f := range model.Families {
		fv := familyView{family: f, URL: familyURL(root, f.Slug)}
		if !index {
			fv.Current = f.Slug == currentFamily
			fv.OverviewCurrent = f.Slug == currentFamily && currentComponent == ""
		}
		for _, c := range f.Components {
			fv.Links = append(fv.Links, link{
				Name:    c.Name,
				Summary: c.Summary,
				URL:     componentURL(root, f.Slug, c.ID),
				Active:  f.Slug == currentFamily && c.ID == currentComponent,
			})
		}
		families = append(families, fv)
	}
	return families
}

func familyURL(root, slug string) string {
	return root + "components/" + slug + ".html"
}

func componentURL(root, slug, id string) string {
	return root + "components/" + slug + "/" + id + ".html"
}

func readFamily(srcDir, slug string) (map[string]template.HTML, error) {
	path := filepath.Join(srcDir, "families", slug+".html")
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	text := string(raw)
	marks := familyMarker.FindAllStringSubmatchIndex(text, -1)
	if len(marks) == 0 {
		return nil, fmt.Errorf("%s has no <!-- lead --> markers", path)
	}

	parts := make(map[string]template.HTML, len(marks))
	for i, m := range marks {
		start := m[1]
		end := len(text)
		if i+1 < len(marks) {
			end = marks[i+1][0]
		}
		parts[text[m[2]:m[3]]] = template.HTML(strings.TrimSpace(text[start:end]))
	}
	for _, key := range []string{"lead", "preview", "guide", "note"} {
		if _, ok := parts[key]; !ok {
			return nil, fmt.Errorf("%s is missing <!-- %s -->", path, key)
		}
	}
	return parts, nil
}

func readDoc(srcDir, slug, id string) (template.HTML, error) {
	raw, err := os.ReadFile(filepath.Join(srcDir, "docs", slug, id+".html"))
	if err != nil {
		return "", err
	}
	return template.HTML(strings.TrimSpace(string(raw))), nil
}

func render(tmpl *template.Template, bodyName string, v *pageView) ([]byte, error) {
	var body bytes.Buffer
	if err := tmpl.ExecuteTemplate(&body, bodyName, v); err != nil {
		return nil, fmt.Errorf("%s: %w", v.Title, err)
	}
	v.Body = template.HTML(body.String())

	var out bytes.Buffer
	if err := tmpl.ExecuteTemplate(&out, "layout", v); err != nil {
		return nil, fmt.Errorf("%s: %w", v.Title, err)
	}
	return out.Bytes(), nil
}

func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
