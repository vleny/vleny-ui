package vlenyui

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

// TreeItem.Equal tells items by what the row shows: the ID, label, icon,
// badge and children in order, with nil and empty Children kept apart.
func TestTreeItemEqual(t *testing.T) {
	base := TreeItem{
		ID: "src", Label: "src", Icon: "package", Badge: "M",
		Children: []TreeItem{{ID: "main", Label: "main.go"}},
	}
	same := base
	same.Children = slices.Clone(base.Children)
	if !base.Equal(same) {
		t.Error("an equal copy with a new Children slice compared unequal")
	}
	for name, change := range map[string]func(*TreeItem){
		"ID":       func(it *TreeItem) { it.ID = "lib" },
		"Label":    func(it *TreeItem) { it.Label = "source" },
		"Icon":     func(it *TreeItem) { it.Icon = "info" },
		"Badge":    func(it *TreeItem) { it.Badge = "X" },
		"Children": func(it *TreeItem) { it.Children = append(it.Children, TreeItem{ID: "x", Label: "x"}) },
		"child":    func(it *TreeItem) { it.Children[0].Label = "other.go" },
	} {
		changed := base
		changed.Children = slices.Clone(base.Children)
		change(&changed)
		if base.Equal(changed) {
			t.Errorf("a changed %s compared equal", name)
		}
	}
	leaf := TreeItem{ID: "a", Label: "a"}
	branch := TreeItem{ID: "a", Label: "a", Children: []TreeItem{}}
	if leaf.Equal(branch) || branch.Equal(leaf) {
		t.Error("a leaf and an empty branch compared equal")
	}
	if !leaf.Equal(TreeItem{ID: "a", Label: "a"}) {
		t.Error("equal leaves compared unequal")
	}
}

// Shortcut.Equal compares chords in order; nil and an empty shortcut are both
// unbound.
func TestShortcutEqual(t *testing.T) {
	a := Shortcut{{Mods: ui.Ctrl, Code: ui.CodeKeyK}}
	if !a.Equal(slices.Clone(a)) {
		t.Error("an equal copy compared unequal")
	}
	if a.Equal(Shortcut{{Mods: ui.Alt, Code: ui.CodeKeyK}}) {
		t.Error("a different modifier compared equal")
	}
	if a.Equal(append(slices.Clone(a), KeyChord{Mods: ui.Ctrl, Code: ui.CodeKeyC})) {
		t.Error("a longer shortcut compared equal")
	}
	if !Shortcut(nil).Equal(Shortcut{}) {
		t.Error("nil and an empty shortcut compared unequal")
	}
}

// The live bodies and palette rows compare by their fields, and the palette
// list key also compares the query and clamped cursor.
func TestInternalEqualMethods(t *testing.T) {
	if !(dockLiveBody{key: "a", gen: 1}).Equal(dockLiveBody{key: "a", gen: 1}) {
		t.Error("equal live bodies compared unequal")
	}
	if (dockLiveBody{key: "a", gen: 1}).Equal(dockLiveBody{key: "a", gen: 2}) {
		t.Error("a new generation compared equal")
	}
	m := nodeAddMatch{index: 1, pos: 2, count: 3, query: "add"}
	if !m.Equal(nodeAddMatch{index: 1, pos: 2, count: 3, query: "add"}) {
		t.Error("equal add matches compared unequal")
	}
	if m.Equal(nodeAddMatch{index: 1, pos: 2, count: 3, query: "add "}) {
		t.Error("a different query compared equal")
	}
	k := commandPaletteListKey{matches: []int{0, 2}, cursor: 1, query: "f"}
	if !k.Equal(commandPaletteListKey{matches: []int{0, 2}, cursor: 1, query: "f"}) {
		t.Error("equal palette list keys compared unequal")
	}
	if k.Equal(commandPaletteListKey{matches: []int{0, 1}, cursor: 1, query: "f"}) {
		t.Error("different matches compared equal")
	}
	if k.Equal(commandPaletteListKey{matches: []int{0, 2}, cursor: 0, query: "f"}) {
		t.Error("a different cursor compared equal")
	}
	if k.Equal(commandPaletteListKey{matches: []int{0, 2}, cursor: 1, query: "fi"}) {
		t.Error("a different query compared equal")
	}
}
