package vlenyui

import (
	"encoding/json"
	"errors"
	"fmt"
)

// DockScopedLayoutsVersion is the shape DockScopedEncode writes and
// DockScopedDecode brings a document up to.
const DockScopedLayoutsVersion = 1

// DockScopedLayouts keeps a shared layout and the layouts of named projects,
// the two strategies a workbench offers for layout scope. A program in
// global scope reads and writes Shared for every project; one in project
// scope assigns a layout to each project and lets the shared one answer for
// projects that have none yet.
//
// It belongs to the caller like a DockLayout: the kit does not know what a
// project is, and only reads the set to encode and decode it.
type DockScopedLayouts struct {
	// Version is the schema version the set was saved at, zero for one from
	// before numbering.
	Version int `json:"version,omitempty"`
	// Shared is the layout used where a project has none of its own.
	Shared *DockLayout `json:"shared,omitempty"`
	// Projects are the per-project layouts, by project name.
	Projects map[string]*DockLayout `json:"projects,omitempty"`
}

// LayoutFor returns the layout of project: its own when it has one, else
// the shared layout. It returns nil when neither is set.
func (s *DockScopedLayouts) LayoutFor(project string) *DockLayout {
	if s == nil {
		return nil
	}
	if l := s.Projects[project]; l != nil {
		return l
	}
	return s.Shared
}

// Assign stores a clone of l for project, or replaces the shared layout when
// project is empty. A nil layout removes what was there: a project falls back
// to the shared layout, and the shared layout becomes unset. It reports
// whether it accepted the call.
func (s *DockScopedLayouts) Assign(project string, l *DockLayout) bool {
	if s == nil {
		return false
	}
	var c *DockLayout
	if l != nil {
		c = DockClone(l)
	}
	if project == "" {
		s.Shared = c
		return true
	}
	if c == nil {
		delete(s.Projects, project)
		return true
	}
	if s.Projects == nil {
		s.Projects = map[string]*DockLayout{}
	}
	s.Projects[project] = c
	return true
}

// Forget drops a project's own layout, so it reads the shared one again. It
// reports whether the set had one. The shared layout is not dropped here;
// Assign with an empty project and a nil layout does that.
func (s *DockScopedLayouts) Forget(project string) bool {
	if s == nil || project == "" {
		return false
	}
	if _, ok := s.Projects[project]; !ok {
		return false
	}
	delete(s.Projects, project)
	return true
}

// DockScopedEncode marshals s, each layout at DockSchemaVersion. It reports
// the errors a document that would not load again must not be written with:
// an empty project name and a layout DockValidate refuses.
func DockScopedEncode(s *DockScopedLayouts) ([]byte, error) {
	if s == nil {
		return nil, errors.New("vlenyui: DockScopedEncode needs a non-nil set")
	}
	out := DockScopedLayouts{Version: DockScopedLayoutsVersion}
	var err error
	if out.Shared, err = dockScopedLayout(s.Shared); err != nil {
		return nil, fmt.Errorf("vlenyui: shared dock layout: %w", err)
	}
	for name, l := range s.Projects {
		if name == "" {
			return nil, errors.New("vlenyui: dock project without a name")
		}
		c, err := dockScopedLayout(l)
		if err != nil {
			return nil, fmt.Errorf("vlenyui: dock project %q: %w", name, err)
		}
		if c == nil {
			continue
		}
		if out.Projects == nil {
			out.Projects = map[string]*DockLayout{}
		}
		out.Projects[name] = c
	}
	return json.Marshal(out)
}

// dockScopedLayout validates and clones one layout for the document, or
// returns nil for a set entry.
func dockScopedLayout(l *DockLayout) (*DockLayout, error) {
	if l == nil {
		return nil, nil
	}
	if err := DockValidate(l); err != nil {
		return nil, err
	}
	c := DockClone(l)
	dockNormalize(c)
	c.Version = DockSchemaVersion
	return c, nil
}

// DockScopedDecode reads a document DockScopedEncode wrote. m supplies the
// steps a layout older than DockSchemaVersion needs, as DockDecode does. A
// document newer than DockScopedLayoutsVersion is refused, so a newer
// build's layouts never load half-known.
func DockScopedDecode(data []byte, m DockMigrations) (*DockScopedLayouts, error) {
	var head struct {
		Version int `json:"version"`
	}
	if err := json.Unmarshal(data, &head); err != nil {
		return nil, fmt.Errorf("vlenyui: dock scoped layouts: %w", err)
	}
	if head.Version > DockScopedLayoutsVersion {
		return nil, fmt.Errorf(
			"vlenyui: dock scoped layouts need version %d, newer than %d",
			head.Version, DockScopedLayoutsVersion)
	}
	var raw struct {
		Shared   json.RawMessage            `json:"shared"`
		Projects map[string]json.RawMessage `json:"projects"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("vlenyui: dock scoped layouts: %w", err)
	}
	out := &DockScopedLayouts{Version: DockScopedLayoutsVersion}
	var err error
	if out.Shared, err = dockScopedDecodeOne(raw.Shared, m); err != nil {
		return nil, fmt.Errorf("vlenyui: shared dock layout: %w", err)
	}
	for name, layout := range raw.Projects {
		if name == "" {
			return nil, errors.New("vlenyui: dock project without a name")
		}
		l, err := dockScopedDecodeOne(layout, m)
		if err != nil {
			return nil, fmt.Errorf("vlenyui: dock project %q: %w", name, err)
		}
		if l == nil {
			continue
		}
		if out.Projects == nil {
			out.Projects = map[string]*DockLayout{}
		}
		out.Projects[name] = l
	}
	return out, nil
}

func dockScopedDecodeOne(raw json.RawMessage, m DockMigrations) (*DockLayout, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	return DockDecode(raw, m)
}
