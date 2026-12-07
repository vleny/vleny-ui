package vlenyui

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/internal/match"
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
		if got := commandMatches(cmds, tc.query, false); !slices.Equal(got, tc.want) {
			t.Errorf("commandMatches(%q) = %v, want %v", tc.query, got, tc.want)
		}
	}
}

// A query reaches a command by a literal substring in Chinese or English, or by
// its characters in order when a letter or two is skipped, and every word of
// the query has to match. Literal keeps only the substring path.
func TestCommandMatchesLoose(t *testing.T) {
	cmds := []Command{
		{ID: "button", Label: "基础按钮", Keywords: "button primary"},
		{ID: "dialog", Label: "对话框", Keywords: "dialog modal 弹窗"},
	}
	cases := []struct {
		query   string
		literal bool
		want    []int
	}{
		{"按钮", false, []int{0}},
		{"础钮", false, []int{0}},    // Han characters in order
		{"buton", false, []int{0}}, // a skipped letter
		{"btn", false, []int{0}},   // the loose acronym
		{"弹窗", false, []int{1}},
		{"button 按钮", false, []int{0}}, // each word may land in any field
		{"按钮 dialog", false, nil},      // but every word has to reach one row
		{"buton", true, nil},           // literal holds no loose path
		{"基础按钮", true, []int{0}},
		{"button primary", true, []int{0}}, // one substring of the keywords
	}
	for _, tc := range cases {
		if got := commandMatches(cmds, tc.query, tc.literal); !slices.Equal(got, tc.want) {
			t.Errorf("commandMatches(%q, literal=%v) = %v, want %v", tc.query, tc.literal, got, tc.want)
		}
	}
}

// Order reorders the matches and changes nothing else: the matches it leaves
// out follow in their own order, a repeat draws once, and a command it was not
// given is ignored.
func TestCommandMatchesOrdered(t *testing.T) {
	cmds := []Command{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Beta"},
		{ID: "c", Label: "Gamma"},
	}
	cases := []struct {
		name  string
		order func(string, []Command) []Command
		want  []int
	}{
		{"nil", nil, []int{0, 1, 2}},
		{"reverse", func(_ string, m []Command) []Command {
			return []Command{m[2], m[1], m[0]}
		}, []int{2, 1, 0}},
		{"subset", func(_ string, m []Command) []Command {
			return []Command{m[1]}
		}, []int{1, 0, 2}},
		{"repeat and unknown", func(_ string, m []Command) []Command {
			return []Command{m[1], m[1], {ID: "zzz", Label: "Zzz"}}
		}, []int{1, 0, 2}},
	}
	for _, tc := range cases {
		if got := commandMatchesOrdered(cmds, "", false, tc.order); !slices.Equal(got, tc.want) {
			t.Errorf("%s: commandMatchesOrdered = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// The palette hands Order the query and the matches only, draws the returned
// order, and Enter runs the command the cursor points at in that order.
func TestCommandPaletteOrder(t *testing.T) {
	open, query, cursor := ui.NewSignal(true), ui.NewSignal("file"), ui.NewSignal(0)
	var ran, seenQuery string
	var seen []string
	tr := ui.NewTester(func() {
		CommandPalette(open, CommandPaletteProps{
			Label:    "Commands",
			Query:    query,
			Cursor:   cursor,
			Commands: paletteCommands(),
			Order: func(q string, m []Command) []Command {
				seenQuery = q
				seen = nil
				for _, cmd := range m {
					seen = append(seen, cmd.ID)
				}
				return []Command{m[1], m[0]}
			},
		}, func(id string) { ran = id })
	}, 800, 600)
	tr.Frame()

	if seenQuery != "file" {
		t.Errorf("Order got query %q, want file", seenQuery)
	}
	if want := []string{"open", "save"}; !slices.Equal(seen, want) {
		t.Errorf("Order got matches %v, want %v", seen, want)
	}
	tr.Key(0, ui.KeyEnter)
	if ran != "save" {
		t.Errorf("Enter ran %q, want save, the first command in Order's answer", ran)
	}
}

// The label's highlight follows the query's terms: every literal occurrence,
// or the characters of the word whose loose match wins, in rune indexes of the
// label as drawn. Literal keeps only the substring path.
func TestCommandLabelRanges(t *testing.T) {
	cases := []struct {
		label, query string
		literal      bool
		want         []match.Range
	}{
		{"Open File", "", false, nil},
		{"Open File", "file", false, []match.Range{{Start: 5, End: 9}}},
		{"Open File", "FILE", false, []match.Range{{Start: 5, End: 9}}},
		{"Open File", "open file", false, []match.Range{
			{Start: 0, End: 4}, {Start: 5, End: 9},
		}},
		{"Button", "btn", false, []match.Range{
			{Start: 0, End: 1}, {Start: 2, End: 3}, {Start: 5, End: 6},
		}},
		{"Button", "btn", true, nil},
		{"Button", "but", true, []match.Range{{Start: 0, End: 3}}},
		{"基础按钮", "础钮", false, []match.Range{
			{Start: 1, End: 2}, {Start: 3, End: 4},
		}},
		{"基础按钮", "础按", false, []match.Range{{Start: 1, End: 3}}},
		{"Open File", "zzz", false, nil},
	}
	for _, tc := range cases {
		if got := commandLabelRanges(tc.label, tc.query, tc.literal); !slices.Equal(got, tc.want) {
			t.Errorf("commandLabelRanges(%q, %q, literal=%v) = %v, want %v",
				tc.label, tc.query, tc.literal, got, tc.want)
		}
	}
}

// Adjacent matches with one group share a heading, and a heading takes no
// cursor stop: the arrows cross groups as they cross rows.
func TestCommandPaletteGroupHeadings(t *testing.T) {
	open, query, cursor := ui.NewSignal(true), ui.NewSignal(""), ui.NewSignal(0)
	var ran string
	cmds := []Command{
		{ID: "open", Label: "Open File", Group: "Files"},
		{ID: "save", Label: "Save File", Group: "Files"},
		{ID: "settings", Label: "Preferences", Group: "Settings"},
		{ID: "help", Label: "Help"},
	}
	tr := ui.NewTester(func() {
		paletteView(open, query, cursor, cmds, &ran)
	}, 800, 600)
	tr.Frame()

	if got := countTexts(tr.Texts(), "Files"); got != 1 {
		t.Errorf("the Files heading appears %d times, want once for two rows", got)
	}
	if got := countTexts(tr.Texts(), "Settings"); got != 1 {
		t.Errorf("the Settings heading appears %d times, want once", got)
	}
	tr.Key(0, ui.KeyDown) // Save File
	tr.Key(0, ui.KeyDown) // Preferences, past the Settings heading
	if cursor.Get() != 2 {
		t.Fatalf("cursor = %d after two downs, want 2; a heading took a stop", cursor)
	}
	tr.Key(0, ui.KeyEnter)
	if ran != "settings" {
		t.Errorf("Enter ran %q, want the third match settings", ran)
	}
}

// A query that leaves one group drops the other headings with their rows.
func TestCommandPaletteGroupHeadingFilters(t *testing.T) {
	open, query, cursor := ui.NewSignal(true), ui.NewSignal("pref"), ui.NewSignal(0)
	var ran string
	cmds := []Command{
		{ID: "open", Label: "Open File", Group: "Files"},
		{ID: "settings", Label: "Preferences", Group: "Settings"},
	}
	tr := ui.NewTester(func() {
		paletteView(open, query, cursor, cmds, &ran)
	}, 800, 600)
	tr.Frame()

	if !tr.HasText("Settings") {
		t.Error("the remaining group has no heading")
	}
	if tr.HasText("Files") {
		t.Error("a heading stayed after all its rows were filtered out")
	}
}

// Group headings take room in the list, and the height stops before a chunk
// that would cross the cap instead of showing a sliver of it.
func TestCommandListHeight(t *testing.T) {
	cmds := []Command{{Group: "Files"}, {Group: "Files"}, {Group: "Settings"}}
	matches := []int{0, 1, 2}
	row, head := float32(InlineHeight), commandPaletteGroupHeight
	cases := []struct {
		maxHeight, want float32
	}{
		{320, head + row + row + head + row},
		{100, head + row + row},
	}
	for _, tc := range cases {
		if got := commandListHeight(cmds, matches, tc.maxHeight); got != tc.want {
			t.Errorf("commandListHeight(cap %v) = %v, want %v", tc.maxHeight, got, tc.want)
		}
	}
}

// countTexts counts the text nodes equal to want.
func countTexts(texts []string, want string) int {
	n := 0
	for _, text := range texts {
		if text == want {
			n++
		}
	}
	return n
}

// paletteView draws a palette over the test commands and keeps what its run
// callback received.
func paletteView(open *ui.Signal[bool], query *ui.Signal[string], cursor *ui.Signal[int], cmds []Command, ran *string) {
	CommandPalette(open, CommandPaletteProps{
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
	open, query, cursor := ui.NewSignal(true), ui.NewSignal(""), ui.NewSignal(2)
	var ran string
	tr := ui.NewTester(func() {
		paletteView(open, query, cursor, paletteCommands(), &ran)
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
	if cursor.Get() != 0 {
		t.Errorf("cursor = %d after the query narrowed the list, want 0", cursor)
	}
	if tr.HasText("Settings") {
		t.Error("the filtered list still shows Settings")
	}
	// AccessByRole takes the role the platforms read: an option is a list item.
	if _, ok := tr.AccessByRole(ui.RoleListItem, "Open File"); !ok {
		t.Error("the highlighted label lost its accessible name")
	}
	tr.Key(0, ui.KeyEnter)
	if ran != "open" {
		t.Errorf("Enter ran %q, want the first match open", ran)
	}
	if open.Get() {
		t.Error("running a command left the palette open")
	}
}

// The arrows, Home and End move the highlight, and the ends hold; Enter runs
// the highlighted command.
func TestCommandPaletteCursorKeys(t *testing.T) {
	open, query, cursor := ui.NewSignal(true), ui.NewSignal(""), ui.NewSignal(0)
	var ran string
	tr := ui.NewTester(func() {
		paletteView(open, query, cursor, paletteCommands(), &ran)
	}, 800, 600)
	tr.Frame()

	tr.Key(0, ui.KeyDown)
	tr.Key(0, ui.KeyDown)
	if cursor.Get() != 2 {
		t.Fatalf("cursor = %d after two downs, want 2", cursor)
	}
	tr.Key(0, ui.KeyDown)
	if cursor.Get() != 2 {
		t.Errorf("cursor = %d past the last match, want it to hold at 2", cursor)
	}
	tr.Key(0, ui.KeyHome)
	if cursor.Get() != 0 {
		t.Errorf("cursor = %d after Home, want 0", cursor)
	}
	tr.Key(0, ui.KeyUp)
	if cursor.Get() != 0 {
		t.Errorf("cursor = %d above the first match, want it to hold at 0", cursor)
	}
	tr.Key(0, ui.KeyEnd)
	tr.Key(0, ui.KeyEnter)
	if ran != "settings" {
		t.Errorf("End then Enter ran %q, want settings", ran)
	}
}

// The panel hangs from the top edge, centered across the window, and stays
// there when the list narrows: its top edge is the same before and after the
// query drops a row, so the panel neither jumps nor re-centers under the
// pointer.
func TestCommandPaletteHangsFromTop(t *testing.T) {
	open, query, cursor := ui.NewSignal(true), ui.NewSignal(""), ui.NewSignal(0)
	var ran string
	tr := ui.NewTester(func() {
		paletteView(open, query, cursor, []Command{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
			{ID: "c", Label: "Gamma"},
		}, &ran)
	}, 800, 600)
	tr.Advance(300 * time.Millisecond)
	tr.Frame()

	before, ok := tr.AccessByRole(ui.RoleDialog, "Commands")
	if !ok {
		t.Fatal("the palette is not a named dialog")
	}
	if !near(before.Bounds.Y, CommandPaletteTopInset) {
		t.Errorf("palette top = %v, want the inset %v", before.Bounds.Y, CommandPaletteTopInset)
	}
	if !near(before.Bounds.X*2+before.Bounds.W, 800) {
		t.Errorf("palette spans %v..%v in an 800 wide window, want it centered",
			before.Bounds.X, before.Bounds.X+before.Bounds.W)
	}

	tr.Type("alph") // only Alpha stays
	tr.Frame()
	mid, ok := tr.AccessByRole(ui.RoleDialog, "Commands")
	if !ok {
		t.Fatal("the narrowed palette is not a named dialog")
	}
	if !near(mid.Bounds.Y, before.Bounds.Y) {
		t.Errorf("the palette top moved to %v with the list, want %v", mid.Bounds.Y, before.Bounds.Y)
	}
	if !(mid.Bounds.H < before.Bounds.H) {
		t.Errorf("palette height = %v after one row left, want under %v", mid.Bounds.H, before.Bounds.H)
	}
}

// A long list scrolls inside the panel instead of running past the window's
// bottom edge: it keeps the default cap in a tall window and takes the room
// left in a short one.
func TestCommandPaletteListFitsWindow(t *testing.T) {
	long := make([]Command, 60)
	for i := range long {
		long[i] = Command{ID: fmt.Sprintf("row-%d", i), Label: fmt.Sprintf("Row %02d", i)}
	}
	cases := []struct {
		window int
		// wantBottom is the lowest the panel may reach: past the cap in a
		// tall window, at the window's edge in a short one.
		wantBottom float32
	}{
		{900, 500}, // the cap, not the window
		{300, 300}, // the window, not the cap
	}
	for _, tc := range cases {
		open, query, cursor := ui.NewSignal(true), ui.NewSignal(""), ui.NewSignal(0)
		var ran string
		tr := ui.NewTester(func() {
			paletteView(open, query, cursor, long, &ran)
		}, 800, float32(tc.window))
		tr.Advance(300 * time.Millisecond)
		tr.Frame()

		info, ok := tr.AccessByRole(ui.RoleDialog, "Commands")
		if !ok {
			t.Fatalf("the palette in a %d high window is not a named dialog", tc.window)
		}
		if bottom := info.Bounds.Y + info.Bounds.H; bottom > float32(tc.window) {
			t.Errorf("the palette runs to %v in a %d high window", bottom, tc.window)
		}
		if info.Bounds.Y < CommandPaletteTopInset {
			t.Errorf("the palette top = %v, above the inset %v", info.Bounds.Y, CommandPaletteTopInset)
		}
		if got := info.Bounds.Y + info.Bounds.H; got > tc.wantBottom {
			t.Errorf("the palette ends at %v in a %d high window, want no lower than %v",
				got, tc.window, tc.wantBottom)
		}
		if _, ok := tr.Find("Row 00"); !ok {
			t.Errorf("the first row is not drawn in a %d high window", tc.window)
		}
	}
}

// A footer draws inside the panel under the last row, not past its bottom edge.
func TestCommandPaletteFooter(t *testing.T) {
	open, query, cursor := ui.NewSignal(true), ui.NewSignal(""), ui.NewSignal(0)
	var ran string
	tr := ui.NewTester(func() {
		CommandPalette(open, CommandPaletteProps{
			Label:    "Commands",
			Query:    query,
			Cursor:   cursor,
			Commands: paletteCommands(),
			Footer: func() {
				ui.Text("Enter runs").Style(s.FontSize(MetaSize))
			},
		}, func(id string) { ran = id })
	}, 800, 600)
	tr.Frame()
	tr.Frame() // the footer's height reaches the list cap on the next frame

	footer, ok := tr.Find("Enter runs")
	if !ok {
		t.Fatal("the footer is not drawn")
	}
	last, ok := tr.Find("Settings")
	if !ok {
		t.Fatal("the last command is not drawn")
	}
	if footer.Y < last.Y+last.H {
		t.Errorf("footer top = %v, want it below the last row at %v", footer.Y, last.Y+last.H)
	}
	panel, ok := tr.AccessByRole(ui.RoleDialog, "Commands")
	if !ok {
		t.Fatal("the palette is not a named dialog")
	}
	if bottom := footer.Y + footer.H; bottom > panel.Bounds.Y+panel.Bounds.H {
		t.Errorf("footer ends at %v, past the panel's %v", bottom, panel.Bounds.Y+panel.Bounds.H)
	}
	if ran != "" {
		t.Errorf("drawing the footer ran %q", ran)
	}
}

// The list gives the footer its room in a short window instead of pushing the
// panel past the window's edge.
func TestCommandPaletteFooterFitsWindow(t *testing.T) {
	long := make([]Command, 60)
	for i := range long {
		long[i] = Command{ID: fmt.Sprintf("row-%d", i), Label: fmt.Sprintf("Row %02d", i)}
	}
	open, query, cursor := ui.NewSignal(true), ui.NewSignal(""), ui.NewSignal(0)
	tr := ui.NewTester(func() {
		CommandPalette(open, CommandPaletteProps{
			Label:    "Commands",
			Query:    query,
			Cursor:   cursor,
			Commands: long,
			Footer: func() {
				ui.Text("Enter runs").Style(s.FontSize(MetaSize))
			},
		}, nil)
	}, 800, 300)
	tr.Advance(300 * time.Millisecond)
	tr.Frame()

	info, ok := tr.AccessByRole(ui.RoleDialog, "Commands")
	if !ok {
		t.Fatal("the palette is not a named dialog")
	}
	if bottom := info.Bounds.Y + info.Bounds.H; bottom > 300 {
		t.Errorf("the palette with a footer runs to %v in a 300 high window", bottom)
	}
	if !tr.HasText("Enter runs") {
		t.Error("the footer is not drawn in a short window")
	}
}

// The panel starts below what the system draws at the window's top edge, as a
// phone's bar or a cutout: the backdrop covers the whole window, so the panel
// adds the safe area to its own inset instead of trusting it.
func TestCommandPaletteClearsSafeArea(t *testing.T) {
	open, query, cursor := ui.NewSignal(true), ui.NewSignal(""), ui.NewSignal(0)
	var ran string
	tr := ui.NewTester(func() {
		paletteView(open, query, cursor, paletteCommands(), &ran)
	}, 800, 600)
	tr.SetInsets(100, 0, 50, 0)
	tr.Advance(300 * time.Millisecond)
	tr.Frame()

	info, ok := tr.AccessByRole(ui.RoleDialog, "Commands")
	if !ok {
		t.Fatal("the palette is not a named dialog")
	}
	if want := float32(100) + CommandPaletteTopInset; !near(info.Bounds.Y, want) {
		t.Errorf("palette top = %v under a 100 DIP safe area, want %v", info.Bounds.Y, want)
	}
}

// A query with no match shows the empty line, and Enter runs nothing.
func TestCommandPaletteEmpty(t *testing.T) {
	open, query, cursor := ui.NewSignal(true), ui.NewSignal("zzz"), ui.NewSignal(0)
	var ran string
	tr := ui.NewTester(func() {
		paletteView(open, query, cursor, paletteCommands(), &ran)
	}, 800, 600)
	tr.Frame()

	if !tr.HasText("No commands") {
		t.Error("the empty palette does not show its empty line")
	}
	tr.Key(0, ui.KeyEnter)
	if ran != "" {
		t.Errorf("Enter on an empty list ran %q", ran)
	}
	if !open.Get() {
		t.Error("Enter on an empty list closed the palette")
	}
}

// A click runs the row it lands on and closes the palette; Escape closes it
// without running anything.
func TestCommandPaletteClickAndEscape(t *testing.T) {
	open, query, cursor := ui.NewSignal(true), ui.NewSignal(""), ui.NewSignal(0)
	var ran string
	tr := ui.NewTester(func() {
		paletteView(open, query, cursor, paletteCommands(), &ran)
	}, 800, 600)
	tr.Frame()

	if err := tr.Click("Save File"); err != nil {
		t.Fatal(err)
	}
	if ran != "save" {
		t.Errorf("clicking Save File ran %q", ran)
	}
	if open.Get() {
		t.Error("clicking a row left the palette open")
	}

	open.Set(true)
	ran = ""
	tr.Frame()
	tr.Key(0, ui.KeyEscape)
	if open.Get() {
		t.Error("Escape left the palette open")
	}
	if ran != "" {
		t.Errorf("Escape ran %q", ran)
	}
}

// A disabled command does not run, and the palette stays open on it.
func TestCommandPaletteDisabled(t *testing.T) {
	open, query, cursor := ui.NewSignal(true), ui.NewSignal(""), ui.NewSignal(0)
	var ran string
	cmds := []Command{{ID: "gone", Label: "Unavailable", Disabled: true}}
	tr := ui.NewTester(func() {
		paletteView(open, query, cursor, cmds, &ran)
	}, 800, 600)
	tr.Frame()

	tr.Key(0, ui.KeyEnter)
	if ran != "" {
		t.Errorf("a disabled command ran %q", ran)
	}
	if !open.Get() {
		t.Error("a disabled command closed the palette")
	}
}

// The palette cannot work without an open flag, a query or a cursor, so each
// nil pointer panics with the kit's prefix.
func TestCommandPaletteNilPointersPanic(t *testing.T) {
	ok := ui.NewSignal(true)
	query, cursor := ui.NewSignal(""), ui.NewSignal(0)
	cases := map[string]func(){
		"open": func() {
			CommandPalette(nil, CommandPaletteProps{Query: query, Cursor: cursor}, nil)
		},
		"query": func() {
			CommandPalette(ok, CommandPaletteProps{Cursor: cursor}, nil)
		},
		"cursor": func() {
			CommandPalette(ok, CommandPaletteProps{Query: query}, nil)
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
