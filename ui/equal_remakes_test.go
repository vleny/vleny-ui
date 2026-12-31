//go:build !mygo_noinspector

package vlenyui

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// remakesSinceAt returns the remakes at the given source file after the first
// n that replaced what showed.
func remakesSinceAt(tt *ui.Tester, n int, file string) []ui.Remake {
	var out []ui.Remake
	for _, r := range tt.Remakes()[n:] {
		if r.Remade() && strings.Contains(r.At, file+":") {
			out = append(out, r)
		}
	}
	return out
}

// A palette whose cursor is set to another value that clamps to the same
// match keeps its list; moving the cursor remakes it.
func TestCommandPaletteKeepsListForSameClampedCursor(t *testing.T) {
	open, query, cursor := ui.NewSignal(true), ui.NewSignal(""), ui.NewSignal(99)
	tr := ui.NewTester(func() {
		CommandPalette(open, CommandPaletteProps{
			Label:    "Commands",
			Query:    query,
			Cursor:   cursor,
			Commands: paletteCommands(),
		}, nil)
	}, 800, 600)
	tr.Frame()
	tr.Frame()
	n := len(tr.Remakes())
	cursor.Set(98) // still clamps to the last of the three matches
	tr.Frame()
	if got := remakesSinceAt(tr, n, "commandpalette.go"); len(got) != 0 {
		t.Fatalf("a cursor clamped to the same match remade the list: %+v", got)
	}
	cursor.Set(1)
	tr.Frame()
	if got := remakesSinceAt(tr, n, "commandpalette.go"); len(got) == 0 {
		t.Fatal("moving the cursor did not remake the list")
	}
}

// The dock's overflow menu follows the hidden tab list: a resize that hides
// the same tabs keeps the menu, and hiding tabs for the first time makes it.
func TestDockOverflowMenuKeepsMenuForSameHiddenTabs(t *testing.T) {
	layout := &DockLayout{Root: NewDockTabset(
		DockTab{ID: "a", Title: "Alpha"},
		DockTab{ID: "b", Title: "Beta"},
		DockTab{ID: "c", Title: "Gamma"},
		DockTab{ID: "d", Title: "Delta"},
		DockTab{ID: "e", Title: "Epsilon"},
		DockTab{ID: "f", Title: "Zeta"},
	)}
	p := dockSampleProps()
	p.Labels.Overflow = "More"
	tt := dockTester(layout, p, 900, 400)
	tt.Frame()
	// All tabs fit: a resize that still fits them all remakes no menu.
	n := len(tt.Remakes())
	tt.Resize(820, 400)
	tt.Frame()
	if got := remakesSinceAt(tt, n, "dock_view.go"); len(got) != 0 {
		t.Fatalf("a resize that hid no tab remade the overflow action: %+v", got)
	}
	// A narrow strip hides tabs and shows the overflow action.
	tt.Resize(180, 400)
	tt.Frame()
	if got := remakesSinceAt(tt, n, "dock_view.go"); len(got) == 0 {
		t.Fatal("hiding tabs did not build the overflow action")
	}
	if !tt.HasText("More") {
		t.Fatalf("the narrow strip has no overflow button: %q", tt.Texts())
	}
	// The same width hides the same tabs, so a height resize keeps the menu.
	n = len(tt.Remakes())
	tt.Resize(180, 420)
	tt.Frame()
	if got := remakesSinceAt(tt, n, "dock_view.go"); len(got) != 0 {
		t.Fatalf("a resize with the same hidden tabs remade the overflow menu: %+v", got)
	}
}

// Setting the recorder's value to an equal shortcut wakes nothing: the
// validator does not run again and the face is not rebuilt. A changed value
// reaches the face.
func TestShortcutRecorderSkipsEqualValueUpdates(t *testing.T) {
	value := ui.NewSignalFunc[Shortcut](Shortcut{{Mods: ui.Ctrl, Code: ui.CodeKeyS}}, nil)
	validates := 0
	tt := shortcutView(func() {
		ShortcutRecorder(value, ShortcutRecorderProps{
			Label: "Save",
			Validate: func(Shortcut) ShortcutCheck {
				validates++
				return ShortcutCheck{}
			},
		})
	})
	before, n := validates, len(tt.Remakes())
	value.Set(Shortcut{{Mods: ui.Ctrl, Code: ui.CodeKeyS}})
	tt.Frame()
	if validates != before {
		t.Errorf("an equal value ran the validator %d more times", validates-before)
	}
	if got := remakesSinceAt(tt, n, "shortcut.go"); len(got) != 0 {
		t.Fatalf("an equal value remade the recorder: %+v", got)
	}
	value.Set(Shortcut{{Mods: ui.Ctrl, Code: ui.CodeKeyD}})
	tt.Frame()
	if !tt.HasText("D") {
		t.Errorf("a changed value is not shown: %q", tt.Texts())
	}
}

// While recording, the face shows the modifiers held and follows their
// changes.
func TestShortcutRecorderShowsHeldModifiers(t *testing.T) {
	value := ui.NewSignalFunc[Shortcut](nil, Shortcut.Equal)
	tt := shortcutView(func() {
		ShortcutRecorder(value, ShortcutRecorderProps{
			Label:         "Zoom",
			RecordingText: "Press keys",
		})
	})
	if err := tt.Click("Zoom"); err != nil {
		t.Fatal(err)
	}
	tt.HoldModifiers(ui.Ctrl | ui.Shift)
	if !tt.HasText("Ctrl") || !tt.HasText("Shift") {
		t.Fatalf("the held modifiers are not shown: %q", tt.Texts())
	}
	tt.HoldModifiers(0)
	if tt.HasText("Ctrl") || tt.HasText("Shift") {
		t.Fatalf("released modifiers are still shown: %q", tt.Texts())
	}
	if !tt.HasText("Press keys") {
		t.Fatalf("the recording prompt is not shown after release: %q", tt.Texts())
	}
}

// A combobox's options memo compares slices: setting an equal options slice
// builds no row anew, and a changed one updates the rows.
func TestComboboxKeepsRowsForEqualOptions(t *testing.T) {
	text := ui.NewSignal("")
	options := ui.NewSignalFunc([]string{"Alpha", "Beta", "Gamma"}, nil)
	tt := ui.NewTester(func() {
		Combobox(text, options, ComboboxProps{}).Label("Font")
	}, 320, 240)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Alpha"); !ok {
		t.Fatalf("the popup did not open: %q", tt.Texts())
	}
	made := tt.Stats().Made
	options.Set([]string{"Alpha", "Beta", "Gamma"})
	tt.Frame()
	if got := tt.Stats().Made - made; got != 0 {
		t.Errorf("an equal options slice made %d nodes", got)
	}
	options.Set([]string{"Alpha", "Delta", "Gamma"})
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleListItem, "Delta"); !ok {
		t.Errorf("the changed options are not shown: %q", tt.Texts())
	}
}
