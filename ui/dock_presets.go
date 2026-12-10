package vlenyui

import (
	"encoding/json"
	"errors"
	"fmt"
)

// DockPresetsVersion is the shape DockPresetsEncode writes and
// DockPresetsDecode brings a document up to.
const DockPresetsVersion = 1

// DockPreset is one named docking layout: a workspace the program offers by
// name, such as Coding, Debugging or Review.
type DockPreset struct {
	// Name identifies the preset across saves. Names are unique within a set
	// and never empty.
	Name string `json:"name"`
	// Layout is the preset's layout; nil for a name saved without one.
	Layout *DockLayout `json:"layout,omitempty"`
}

// DockPresets is a program's named layouts and, among them, the built-in
// default a reset returns to. The caller owns it like a DockLayout; the kit
// only reads it to encode and decode, and its methods change the set, never
// a layout the dock shows.
//
// The preset named Default is immutable through Save, Rename and Delete, so
// a user who drags the workspace apart can always reset to it. An empty
// Default leaves every preset editable.
type DockPresets struct {
	// Version is the schema version the set was saved at, zero for one from
	// before numbering.
	Version int `json:"version,omitempty"`
	// Default names the built-in preset; empty when the set has none.
	Default string `json:"default,omitempty"`
	// Presets are the named layouts, in the order the program lists them.
	Presets []DockPreset `json:"presets,omitempty"`
}

// Find returns the preset named name, or nil when the set has none.
func (p *DockPresets) Find(name string) *DockPreset {
	if p == nil || name == "" {
		return nil
	}
	for i := range p.Presets {
		if p.Presets[i].Name == name {
			return &p.Presets[i]
		}
	}
	return nil
}

// Save stores l as the preset named name, replacing the one there, and
// reports whether it did. It refuses an empty name, a nil layout and the
// Default preset, and keeps a clone so later changes to l do not reach the
// saved one.
func (p *DockPresets) Save(name string, l *DockLayout) bool {
	if p == nil || name == "" || l == nil || name == p.Default {
		return false
	}
	c := DockClone(l)
	if prev := p.Find(name); prev != nil {
		prev.Layout = c
		return true
	}
	p.Presets = append(p.Presets, DockPreset{Name: name, Layout: c})
	return true
}

// Rename gives the preset from the name to, and reports whether it did. It
// refuses an empty name, a missing preset, a name already taken and the
// Default preset at either end.
func (p *DockPresets) Rename(from, to string) bool {
	if p == nil || from == "" || to == "" || from == to ||
		from == p.Default || to == p.Default || p.Find(to) != nil {
		return false
	}
	prev := p.Find(from)
	if prev == nil {
		return false
	}
	prev.Name = to
	return true
}

// Delete drops the preset named name, and reports whether it did. It refuses
// the Default preset.
func (p *DockPresets) Delete(name string) bool {
	if p == nil || name == "" || name == p.Default {
		return false
	}
	for i := range p.Presets {
		if p.Presets[i].Name == name {
			p.Presets = append(p.Presets[:i], p.Presets[i+1:]...)
			return true
		}
	}
	return false
}

// DockApply replaces the contents of l with a copy of src, so a program
// switches to a preset or resets to its default while every holder of l
// keeps the same pointer. A dock showing l redraws after the call; a layout
// no dock shows changes alone. It reports whether it applied src.
func DockApply(l, src *DockLayout) bool {
	if l == nil || src == nil {
		return false
	}
	if l != src {
		*l = *DockClone(src)
	}
	dockBump(l)
	return true
}

// DockPresetsEncode marshals p, each layout at DockSchemaVersion. It reports
// the errors a document that would not load again must not be written with:
// an empty or duplicate name, a layout DockValidate refuses, and a Default
// that names no preset.
func DockPresetsEncode(p *DockPresets) ([]byte, error) {
	if p == nil {
		return nil, errors.New("vlenyui: DockPresetsEncode needs a non-nil set")
	}
	out := DockPresets{Version: DockPresetsVersion, Default: p.Default}
	seen := map[string]bool{}
	for _, preset := range p.Presets {
		if preset.Name == "" {
			return nil, errors.New("vlenyui: dock preset without a name")
		}
		if seen[preset.Name] {
			return nil, fmt.Errorf("vlenyui: duplicate dock preset name %q", preset.Name)
		}
		seen[preset.Name] = true
		c := DockPreset{Name: preset.Name}
		if preset.Layout != nil {
			if err := DockValidate(preset.Layout); err != nil {
				return nil, fmt.Errorf("vlenyui: dock preset %q: %w", preset.Name, err)
			}
			l := DockClone(preset.Layout)
			dockNormalize(l)
			l.Version = DockSchemaVersion
			c.Layout = l
		}
		out.Presets = append(out.Presets, c)
	}
	if out.Default != "" && !seen[out.Default] {
		return nil, fmt.Errorf("vlenyui: default dock preset %q is missing", out.Default)
	}
	return json.Marshal(out)
}

// DockPresetsDecode reads a document DockPresetsEncode wrote. m supplies the
// steps a preset layout older than DockSchemaVersion needs, as DockDecode
// does. A document newer than DockPresetsVersion is refused, so a newer
// build's presets never load half-known.
func DockPresetsDecode(data []byte, m DockMigrations) (*DockPresets, error) {
	var head struct {
		Version int `json:"version"`
	}
	if err := json.Unmarshal(data, &head); err != nil {
		return nil, fmt.Errorf("vlenyui: dock presets: %w", err)
	}
	if head.Version > DockPresetsVersion {
		return nil, fmt.Errorf(
			"vlenyui: dock presets need version %d, newer than %d",
			head.Version, DockPresetsVersion)
	}
	var raw struct {
		Default string `json:"default"`
		Presets []struct {
			Name   string          `json:"name"`
			Layout json.RawMessage `json:"layout"`
		} `json:"presets"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("vlenyui: dock presets: %w", err)
	}
	out := &DockPresets{Version: DockPresetsVersion, Default: raw.Default}
	seen := map[string]bool{}
	for _, preset := range raw.Presets {
		if preset.Name == "" {
			return nil, errors.New("vlenyui: dock preset without a name")
		}
		if seen[preset.Name] {
			return nil, fmt.Errorf("vlenyui: duplicate dock preset name %q", preset.Name)
		}
		seen[preset.Name] = true
		p := DockPreset{Name: preset.Name}
		if len(preset.Layout) > 0 && string(preset.Layout) != "null" {
			l, err := DockDecode(preset.Layout, m)
			if err != nil {
				return nil, fmt.Errorf("vlenyui: dock preset %q: %w", preset.Name, err)
			}
			p.Layout = l
		}
		out.Presets = append(out.Presets, p)
	}
	if out.Default != "" && !seen[out.Default] {
		return nil, fmt.Errorf("vlenyui: default dock preset %q is missing", out.Default)
	}
	return out, nil
}
