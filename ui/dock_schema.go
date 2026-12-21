package vlenyui

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
)

// DockSchemaVersion is the layout shape DockEncode writes and DockDecode
// brings a document up to. Version 0 is a document from before numbering,
// whose shape is this one, and reads as DockSchemaVersion.
const DockSchemaVersion = 1

// DockMigration moves one decoded layout document from the version it is
// keyed by to the next. It works on the JSON object, before the document is
// decoded into a DockLayout, so fields a newer shape dropped stay readable.
type DockMigration func(raw map[string]any) (map[string]any, error)

// DockMigrations holds one step per version a document may be saved at.
// DockDecode runs the steps in order until the document reaches
// DockSchemaVersion.
type DockMigrations map[int]DockMigration

// DockEncode marshals l at DockSchemaVersion. It reports the duplicate
// identities and edges DockValidate reports, since a document that would
// not load again is not worth writing.
func DockEncode(l *DockLayout) ([]byte, error) {
	if l == nil {
		return nil, errors.New("vlenyui: DockEncode needs a non-nil layout")
	}
	if err := DockValidate(l); err != nil {
		return nil, err
	}
	// Write the layout Dock draws, not the one the caller kept: normalization
	// repairs node types, ratios, indexes and boxes, and a document that needs
	// no repair on load keeps the two ends of a round trip equal.
	out := DockClone(l)
	dockNormalize(out)
	out.Version = DockSchemaVersion
	return json.Marshal(out)
}

// DockDecode reads a document DockEncode wrote, or one from before
// versioning, and brings it to DockSchemaVersion. m supplies the steps a
// document older than the current version needs; a missing step is an
// error, so an old document never loads half-migrated. The layout is
// validated and normalized, so its IDs are unique, its tree is shallow enough
// to walk, its indexes fit and its ratios and floating boxes hold usable
// values.
func DockDecode(data []byte, m DockMigrations) (*DockLayout, error) {
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("vlenyui: dock layout: %w", err)
	}
	version, err := dockRawVersion(raw)
	if err != nil {
		return nil, err
	}
	if version > DockSchemaVersion {
		return nil, fmt.Errorf(
			"vlenyui: dock layout is version %d, newer than %d",
			version, DockSchemaVersion)
	}
	// Version 0 is the shape before numbering, which is version 1.
	if version == 0 {
		version = 1
	}
	for version < DockSchemaVersion {
		step, ok := m[version]
		if !ok {
			return nil, fmt.Errorf(
				"vlenyui: dock layout has no migration from version %d", version)
		}
		next, err := step(raw)
		if err != nil {
			return nil, fmt.Errorf("vlenyui: dock layout migration %d: %w", version, err)
		}
		if next == nil {
			return nil, fmt.Errorf("vlenyui: dock layout migration %d returned nil", version)
		}
		raw = next
		version++
	}
	body, err := json.Marshal(raw)
	if err != nil {
		return nil, fmt.Errorf("vlenyui: dock layout: %w", err)
	}
	var l DockLayout
	if err := json.Unmarshal(body, &l); err != nil {
		return nil, fmt.Errorf("vlenyui: dock layout: %w", err)
	}
	l.Version = DockSchemaVersion
	if err := DockValidate(&l); err != nil {
		return nil, err
	}
	dockNormalize(&l)
	return &l, nil
}

// dockRawVersion reads a document's version, missing or zero for the shape
// before numbering.
func dockRawVersion(raw map[string]any) (int, error) {
	v, ok := raw["version"]
	if !ok || v == nil {
		return 0, nil
	}
	switch n := v.(type) {
	case float64:
		if n < 0 || n != float64(int(n)) {
			return 0, fmt.Errorf("vlenyui: dock layout has a bad version %v", n)
		}
		return int(n), nil
	case json.Number:
		i, err := n.Int64()
		if err != nil || i < 0 {
			return 0, fmt.Errorf("vlenyui: dock layout has a bad version %v", n)
		}
		return int(i), nil
	default:
		return 0, fmt.Errorf("vlenyui: dock layout has a bad version %v", v)
	}
}

// DockValidate reports what would keep a layout from drawing: two tabs or
// tabsets with one non-empty ID, two borders on one edge, a negative version,
// or a tree deeper than the kit walks, which is what a node pointing at itself
// looks like. Values the kit can repair, such as a selected index past the
// last tab, are not errors.
func DockValidate(l *DockLayout) error {
	if l == nil {
		return errors.New("vlenyui: nil dock layout")
	}
	if l.Version < 0 {
		return fmt.Errorf("vlenyui: dock layout has a negative version %d", l.Version)
	}
	if _, tooDeep := dockDepth(l.Root); tooDeep {
		return fmt.Errorf("vlenyui: dock layout is deeper than %d levels (a cycle?)", dockMaxDepth)
	}
	seen := map[string]bool{}
	check := func(id, what string) error {
		if id == "" {
			return nil
		}
		if seen[id] {
			return fmt.Errorf("vlenyui: duplicate dock ID %q in %s", id, what)
		}
		seen[id] = true
		return nil
	}
	var walk func(*DockNode) error
	walk = func(n *DockNode) error {
		if n == nil {
			return nil
		}
		if dockIsSplit(n) {
			if err := walk(n.First); err != nil {
				return err
			}
			return walk(n.Second)
		}
		if err := check(n.ID, "a tabset"); err != nil {
			return err
		}
		for _, t := range n.Tabs {
			if err := check(t.ID, "the tree"); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(l.Root); err != nil {
		return err
	}
	edges := map[DockEdge]bool{}
	for i := range l.Borders {
		// Normalization reads every edge that is not right, top or bottom
		// as left, so validation must too, or it lets two borders that
		// normalize to one edge through.
		edge := l.Borders[i].Edge
		if edge != DockRight && edge != DockTop && edge != DockBottom {
			edge = DockLeft
		}
		if edges[edge] {
			return fmt.Errorf("vlenyui: duplicate dock border edge %q", edge)
		}
		edges[edge] = true
		b := &l.Borders[i]
		for _, t := range b.Tabs {
			if err := check(t.ID, "a border"); err != nil {
				return err
			}
		}
		for j := range b.Groups {
			g := &b.Groups[j]
			if err := check(g.ID, "a border group"); err != nil {
				return err
			}
			for _, t := range g.Tabs {
				if err := check(t.ID, "a border group"); err != nil {
					return err
				}
			}
		}
	}
	for i := range l.Floating {
		f := &l.Floating[i]
		if err := check(f.ID, "a floating panel"); err != nil {
			return err
		}
		for _, t := range f.Tabs {
			if err := check(t.ID, "a floating panel"); err != nil {
				return err
			}
		}
	}
	return nil
}

// dockIsSplit reports whether a node draws as a split, counting a node with
// children and no type as one, as normalization does.
func dockIsSplit(n *DockNode) bool {
	return n.Type == DockSplitNode ||
		n.Type == "" && (n.First != nil || n.Second != nil)
}

// DockClone returns a deep copy of l, for a perspective a caller keeps
// beside the live layout without sharing its nodes or slices. A nil layout
// clones to nil; a tree deeper than the kit walks, which a node pointing at
// itself makes, panics rather than overflow the stack.
func DockClone(l *DockLayout) *DockLayout {
	if l == nil {
		return nil
	}
	dockCheckDepth(l.Root)
	out := &DockLayout{
		Version:   l.Version,
		EdgeAlign: l.EdgeAlign,
		Maximized: l.Maximized,
	}
	out.Root = dockCloneNode(l.Root)
	if l.Borders != nil {
		out.Borders = make([]DockBorder, len(l.Borders))
		for i, b := range l.Borders {
			b.Tabs = append([]DockTab(nil), b.Tabs...)
			b.ViewSizes = maps.Clone(b.ViewSizes)
			if b.Groups != nil {
				groups := make([]DockBorderGroup, len(b.Groups))
				for j, g := range b.Groups {
					g.Tabs = append([]DockTab(nil), g.Tabs...)
					groups[j] = g
				}
				b.Groups = groups
			}
			out.Borders[i] = b
		}
	}
	if l.Floating != nil {
		out.Floating = make([]DockFloat, len(l.Floating))
		for i, f := range l.Floating {
			f.Tabs = append([]DockTab(nil), f.Tabs...)
			out.Floating[i] = f
		}
	}
	return out
}

func dockCloneNode(n *DockNode) *DockNode {
	if n == nil {
		return nil
	}
	out := *n
	out.First = dockCloneNode(n.First)
	out.Second = dockCloneNode(n.Second)
	out.Tabs = append([]DockTab(nil), n.Tabs...)
	return &out
}
