package vlenyui

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// paletteCommands is the list the tests below search: two file commands and a
// settings command reachable by a keyword.
func paletteCommands() []Command {
	return []Command{
		{ID: "open", Label: "Open File"},
		{ID: "save", Label: "Save File"},
		{ID: "settings", Label: "Settings", Keywords: "preferences theme"},
	}
}

// A query matches a label or a keyword without case, and an empty query
// matches every command in its order.
func TestCommandMatches(t *testing.T) {
	cmds := paletteCommands()
	cases := []struct {
		query string
		want  []int
	}{
		{"", []int{0, 1, 2}},
		{"   ", []int{0, 1, 2}},
		{"file", []int{0, 1}},
		{"OPEN", []int{0}},
		{"theme", []int{2}},
		{"pref", []int{2}},
		{"nothing", nil},
	}
	for _, tc := range cases {
		if got := commandMatches(cmds, tc.query); !slices.Equal(got, tc.want) {
			t.Errorf("commandMatches(%q) = %v, want %v", tc.query, got, tc.want)
		}
	}
}

// paletteView draws a palette over the test commands and keeps what its run
// callback received.
func paletteView(c *ui.Context, open *bool, query *string, cursor *int, cmds []Command, ran *string) {
	CommandPalette(c, open, CommandPaletteProps{
		Label:       "Commands",
		InputLabel:  "Search commands",
		Placeholder: "Type a command",
		EmptyText:   "No commands",
		Query:       query,
		Cursor:      cursor,
		Commands:    cmds,
	}, func(id string) { *ran = id })
}

// Typing narrows the list, moving the highlight back to the first match, and
// Enter runs the highlighted command and closes the palette.
func TestCommandPaletteFiltersAndRuns(t *testing.T) {
	open, query, cursor := true, "", 2
	var ran string
	tr := ui.NewTester(func(c *ui.Context) {
		paletteView(c, &open, &query, &cursor, paletteCommands(), &ran)
	}, 800, 600)
	tr.Advance(300 * time.Millisecond)
	tr.Frame()

	info, ok := tr.AccessByRole(ui.RoleDialog, "Commands")
	if !ok {
		t.Fatal("the palette is not a named dialog")
	}
	if !near(info.Bounds.W, DialogWidthWide) {
		t.Errorf("palette width = %v, want the default %v", info.Bounds.W, DialogWidthWide)
	}

	tr.Type("file")
	if cursor != 0 {
		t.Errorf("cursor = %d after the query narrowed the list, want 0", cursor)
	}
	if tr.HasText("Settings") {
		t.Error("the filtered list still shows Settings")
	}
	tr.Key(0, ui.KeyEnter)
	if ran != "open" {
		t.Errorf("Enter ran %q, want the first match open", ran)
	}
	if open {
		t.Error("running a command left the palette open")
	}
}

// The arrows, Home and End move the highlight, and the ends hold; Enter runs
// the highlighted command.
func TestCommandPaletteCursorKeys(t *testing.T) {
	open, query, cursor := true, "", 0
	var ran string
	tr := ui.NewTester(func(c *ui.Context) {
		paletteView(c, &open, &query, &cursor, paletteCommands(), &ran)
	}, 800, 600)
	tr.Frame()

	tr.Key(0, ui.KeyDown)
	tr.Key(0, ui.KeyDown)
	if cursor != 2 {
		t.Fatalf("cursor = %d after two downs, want 2", cursor)
	}
	tr.Key(0, ui.KeyDown)
	if cursor != 2 {
		t.Errorf("cursor = %d past the last match, want it to hold at 2", cursor)
	}
	tr.Key(0, ui.KeyHome)
	if cursor != 0 {
		t.Errorf("cursor = %d after Home, want 0", cursor)
	}
	tr.Key(0, ui.KeyUp)
	if cursor != 0 {
		t.Errorf("cursor = %d above the first match, want it to hold at 0", cursor)
	}
	tr.Key(0, ui.KeyEnd)
	tr.Key(0, ui.KeyEnter)
	if ran != "settings" {
		t.Errorf("End then Enter ran %q, want settings", ran)
	}
}

// A query with no match shows the empty line, and Enter runs nothing.
func TestCommandPaletteEmpty(t *testing.T) {
	open, query, cursor := true, "zzz", 0
	var ran string
	tr := ui.NewTester(func(c *ui.Context) {
		paletteView(c, &open, &query, &cursor, paletteCommands(), &ran)
	}, 800, 600)
	tr.Frame()

	if !tr.HasText("No commands") {
		t.Error("the empty palette does not show its empty line")
	}
	tr.Key(0, ui.KeyEnter)
	if ran != "" {
		t.Errorf("Enter on an empty list ran %q", ran)
	}
	if !open {
		t.Error("Enter on an empty list closed the palette")
	}
}

// A click runs the row it lands on and closes the palette; Escape closes it
// without running anything.
func TestCommandPaletteClickAndEscape(t *testing.T) {
	open, query, cursor := true, "", 0
	var ran string
	tr := ui.NewTester(func(c *ui.Context) {
		paletteView(c, &open, &query, &cursor, paletteCommands(), &ran)
	}, 800, 600)
	tr.Frame()

	if err := tr.Click("Save File"); err != nil {
		t.Fatal(err)
	}
	if ran != "save" {
		t.Errorf("clicking Save File ran %q", ran)
	}
	if open {
		t.Error("clicking a row left the palette open")
	}

	open, ran = true, ""
	tr.Frame()
	tr.Key(0, ui.KeyEscape)
	if open {
		t.Error("Escape left the palette open")
	}
	if ran != "" {
		t.Errorf("Escape ran %q", ran)
	}
}

// A disabled command does not run, and the palette stays open on it.
func TestCommandPaletteDisabled(t *testing.T) {
	open, query, cursor := true, "", 0
	var ran string
	cmds := []Command{{ID: "gone", Label: "Unavailable", Disabled: true}}
	tr := ui.NewTester(func(c *ui.Context) {
		paletteView(c, &open, &query, &cursor, cmds, &ran)
	}, 800, 600)
	tr.Frame()

	tr.Key(0, ui.KeyEnter)
	if ran != "" {
		t.Errorf("a disabled command ran %q", ran)
	}
	if !open {
		t.Error("a disabled command closed the palette")
	}
}

// The palette cannot work without an open flag, a query or a cursor, so each
// nil pointer panics with the kit's prefix.
func TestCommandPaletteNilPointersPanic(t *testing.T) {
	ok := true
	query, cursor := "", 0
	cases := map[string]func(c *ui.Context){
		"open": func(c *ui.Context) {
			CommandPalette(c, nil, CommandPaletteProps{Query: &query, Cursor: &cursor}, nil)
		},
		"query": func(c *ui.Context) {
			CommandPalette(c, &ok, CommandPaletteProps{Cursor: &cursor}, nil)
		},
		"cursor": func(c *ui.Context) {
			CommandPalette(c, &ok, CommandPaletteProps{Query: &query}, nil)
		},
	}
	for name, view := range cases {
		msg, panicked := recoverMessage(func() {
			ui.NewTester(view, 400, 300)
		})
		if !panicked {
			t.Errorf("a nil %s pointer did not panic", name)
			continue
		}
		if !strings.HasPrefix(msg, "vlenyui: ") {
			t.Errorf("the nil %s panic = %q, want the vlenyui prefix", name, msg)
		}
	}
}
