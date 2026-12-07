package vlenyui

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// fileTree is the tree the tests below walk: a branch with a nested branch,
// and two items at the top.
func fileTree(srcOpen, cmdOpen *bool) []TreeItem {
	return []TreeItem{
		{ID: "src", Label: "src", Open: srcOpen, Children: []TreeItem{
			{ID: "main", Label: "main.go"},
			{ID: "cmd", Label: "cmd", Open: cmdOpen, Children: []TreeItem{
				{ID: "tool", Label: "tool.go"},
			}},
			{ID: "mux", Label: "mux.go"},
		}},
		{ID: "mod", Label: "go.mod"},
		{ID: "sum", Label: "go.sum"},
	}
}

// treeView shows a tree for the tests below.
func treeView(selected *string, items []TreeItem, onPick func(string)) *ui.Tester {
	return ui.NewTester(func() {
		Tree(selected, items, onPick)
	}, 400, 400)
}

// treeItemInfo reads the accessible state of the item named name.
func treeItemInfo(t *testing.T, tt *ui.Tester, name string) ui.AccessInfo {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleTreeItem, name)
	if !ok {
		t.Fatalf("no tree item named %s", name)
	}
	return info
}

// The tree is one stop of Tab; the keys move the focus, open and close a
// branch, and Home and End go to the ends. A closed branch builds none of its
// children.
func TestTreeKeysMoveAndOpen(t *testing.T) {
	srcOpen, cmdOpen := false, false
	tt := treeView(nil, fileTree(&srcOpen, &cmdOpen), nil)

	if tt.HasText("main.go") {
		t.Fatalf("a closed branch shows its children: %q", tt.Texts())
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("src") {
		t.Fatal("Tab did not focus the first item")
	}
	tt.Key(0, ui.KeyRight)
	if !srcOpen || !tt.HasText("main.go") {
		t.Fatal("Right on a closed branch did not open it")
	}
	steps := []struct {
		key   ui.Key
		focus string
	}{
		{ui.KeyDown, "main.go"},
		{ui.KeyDown, "cmd"},
		{ui.KeyRight, "cmd"}, // opens cmd
		{ui.KeyRight, "tool.go"},
		{ui.KeyLeft, "cmd"},
		{ui.KeyLeft, "cmd"}, // closes cmd
		{ui.KeyLeft, "src"},
		{ui.KeyHome, "src"},
		{ui.KeyEnd, "go.sum"},
		{ui.KeyUp, "go.mod"},
		{ui.KeyDown, "go.sum"},
		{ui.KeyDown, "go.sum"}, // the end holds
	}
	for _, step := range steps {
		tt.Key(0, step.key)
		if !tt.Focused(step.focus) {
			t.Fatalf("%v did not focus %s", step.key, step.focus)
		}
	}
	if cmdOpen || tt.HasText("tool.go") {
		t.Fatal("Left on the open cmd did not close it")
	}
	if info := treeItemInfo(t, tt, "src"); info.Level != 1 || !info.Expandable || !info.Expanded {
		t.Errorf("src = %+v, want an open top-level branch", info)
	}
}

// A click on a branch's chevron opens and closes it without picking the row:
// the chevron takes the click before it reaches the item, so it neither reports
// a pick nor moves the selection.
func TestTreeChevronClickToggles(t *testing.T) {
	srcOpen, cmdOpen := false, false
	selected := "mod"
	picked := ""
	tt := treeView(&selected, fileTree(&srcOpen, &cmdOpen), func(id string) { picked = id })

	chevron := func() (float32, float32) {
		row := treeItemInfo(t, tt, "src")
		x := row.Bounds.X + row.Bounds.W - treeRowPadX - selectGlyphSize/2
		return x, row.Bounds.Y + row.Bounds.H/2
	}
	x, y := chevron()
	tt.ClickAt(ui.Point{X: x, Y: y})
	if !srcOpen || !tt.HasText("main.go") {
		t.Fatal("clicking the chevron did not open the branch")
	}
	if picked != "" {
		t.Errorf("clicking the chevron picked %q, want no pick", picked)
	}
	if selected != "mod" {
		t.Errorf("opening the branch moved the selection to %q", selected)
	}
	tt.ClickAt(ui.Point{X: x, Y: y})
	if srcOpen || tt.HasText("main.go") {
		t.Fatal("clicking the chevron again did not close the branch")
	}
	if picked != "" {
		t.Errorf("closing the chevron picked %q, want no pick", picked)
	}
	if selected != "mod" {
		t.Errorf("closing the branch moved the selection to %q", selected)
	}
}

// Right to left, the chevron sits at the leading edge, which is now the left
// side of the row; a click there opens the branch without selecting or
// reporting it, as the same click does left to right.
func TestTreeChevronClickRightToLeft(t *testing.T) {
	rootOpen := false
	selected := "other"
	picked := ""
	items := []TreeItem{
		{ID: "root", Label: "root", Open: &rootOpen, Children: []TreeItem{
			{ID: "kid", Label: "kid"},
		}},
		{ID: "other", Label: "other"},
	}
	tt := treeView(&selected, items, func(id string) { picked = id })
	tt.SetDirection(ui.RightToLeft)

	row := treeItemInfo(t, tt, "root")
	x := row.Bounds.X + treeRowPadX + selectGlyphSize/2
	tt.ClickAt(ui.Point{X: x, Y: row.Bounds.Y + row.Bounds.H/2})
	if !rootOpen || !tt.HasText("kid") {
		t.Fatal("clicking the right-to-left chevron did not open the branch")
	}
	if picked != "" {
		t.Errorf("clicking the right-to-left chevron picked %q, want no pick", picked)
	}
	if selected != "other" {
		t.Errorf("clicking the right-to-left chevron selected %q, want the selection to stay", selected)
	}
}

// A branch with no children has nothing to unfold, so it draws no chevron: a
// click at the trailing edge, where the chevron would sit, picks the row
// instead of toggling it. It builds and clicks without panicking.
func TestTreeEmptyBranchHasNoChevron(t *testing.T) {
	emptyOpen := false
	picked := ""
	items := []TreeItem{{ID: "empty", Label: "empty", Open: &emptyOpen}}
	tt := treeView(nil, items, func(id string) { picked = id })

	row := treeItemInfo(t, tt, "empty")
	x := row.Bounds.X + row.Bounds.W - treeRowPadX - selectGlyphSize/2
	tt.ClickAt(ui.Point{X: x, Y: row.Bounds.Y + row.Bounds.H/2})
	if picked != "empty" {
		t.Errorf("a click where the chevron would be picked %q, want the row", picked)
	}
	if emptyOpen {
		t.Error("a click where the chevron would be opened the empty branch")
	}
}

// A click, Enter or Space picks a row: the tree writes its ID into the selected
// pointer and then reports it, as Select, Segmented and Tabs do.
func TestTreePickWritesSelection(t *testing.T) {
	srcOpen, cmdOpen := true, false
	selected := "mod"
	picked := ""
	tt := treeView(&selected, fileTree(&srcOpen, &cmdOpen), func(id string) { picked = id })

	if info := treeItemInfo(t, tt, "go.mod"); !info.Selected {
		t.Error("the item selected by the pointer is not exposed as selected")
	}
	if err := tt.Click("src"); err != nil {
		t.Fatal(err)
	}
	if picked != "src" {
		t.Errorf("clicking src reported %q, want its ID", picked)
	}
	if selected != "src" {
		t.Errorf("clicking src left selected at %q, want its ID", selected)
	}
	tt.Frame()
	if info := treeItemInfo(t, tt, "src"); !info.Selected {
		t.Error("the clicked item is not exposed as selected")
	}
	if info := treeItemInfo(t, tt, "go.mod"); info.Selected {
		t.Error("the item left behind is still exposed as selected")
	}

	// Enter picks the row that has the focus, as a click does.
	picked = ""
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if picked != "main" {
		t.Errorf("Enter on main.go reported %q, want its ID", picked)
	}
	if selected != "main" {
		t.Errorf("Enter on main.go left selected at %q, want its ID", selected)
	}
}

// A nil selected pointer is safe: a click still reports its ID and nothing is
// written, so a caller may show a tree without tracking a choice.
func TestTreeNilSelectedStillPicks(t *testing.T) {
	srcOpen, cmdOpen := true, false
	picked := ""
	tt := treeView(nil, fileTree(&srcOpen, &cmdOpen), func(id string) { picked = id })
	if err := tt.Click("main.go"); err != nil {
		t.Fatal(err)
	}
	if picked != "main" {
		t.Errorf("clicking with nil selected reported %q, want main", picked)
	}
}

// Typing the first letters moves the focus to the item starting with them;
// the same letter again moves on round, and more letters match the longer
// name.
func TestTreeTypeAhead(t *testing.T) {
	srcOpen, cmdOpen := true, false
	tt := treeView(nil, fileTree(&srcOpen, &cmdOpen), nil)
	tt.Key(0, ui.KeyTab)

	steps := []struct {
		key   ui.Key
		focus string
	}{
		{ui.KeyM, "main.go"},
		{ui.KeyM, "mux.go"},
		{ui.KeyM, "main.go"},
	}
	for _, step := range steps {
		tt.Advance(2 * time.Second) // apart, not one word
		tt.Key(0, step.key)
		if !tt.Focused(step.focus) {
			t.Fatalf("typing %v did not focus %s", step.key, step.focus)
		}
	}
	tt.Advance(2 * time.Second)
	tt.Key(0, ui.KeyG)
	tt.Key(0, ui.KeyO)
	if !tt.Focused("go.mod") {
		t.Error("typing go did not focus go.mod")
	}
}

// A child indents its start by one step per level: on the left reading left
// to right, and on the right reading right to left, with the tree's own
// level still starting at 1. The base flips the start edge, so the kit must
// not flip it again.
func TestTreeIndentFollowsDirection(t *testing.T) {
	srcOpen, cmdOpen := true, true
	tt := treeView(nil, fileTree(&srcOpen, &cmdOpen), nil)

	src, ok := tt.Find("src")
	if !ok {
		t.Fatal("no text src")
	}
	main, ok := tt.Find("main.go")
	if !ok {
		t.Fatal("no text main.go")
	}
	cmd, ok := tt.Find("cmd")
	if !ok {
		t.Fatal("no text cmd")
	}
	tool, ok := tt.Find("tool.go")
	if !ok {
		t.Fatal("no text tool.go")
	}
	if main.X <= src.X || tool.X <= cmd.X {
		t.Errorf("left to right: main at %v, src at %v, tool at %v, cmd at %v; want each child further right",
			main.X, src.X, tool.X, cmd.X)
	}
	if got := treeItemInfo(t, tt, "tool.go").Level; got != 3 {
		t.Errorf("tool.go level = %d, want 3", got)
	}

	tt.SetDirection(ui.RightToLeft)
	src, _ = tt.Find("src")
	main, _ = tt.Find("main.go")
	cmd, _ = tt.Find("cmd")
	tool, _ = tt.Find("tool.go")
	if main.X >= src.X || tool.X >= cmd.X {
		t.Errorf("right to left: main at %v, src at %v, tool at %v, cmd at %v; want each child further left",
			main.X, src.X, tool.X, cmd.X)
	}
	if got := treeItemInfo(t, tt, "tool.go").Level; got != 3 {
		t.Errorf("right to left: tool.go level = %d, want 3", got)
	}
}

// Right to left, the keys that point back and forth swap: Left opens and goes
// into a branch, Right closes it and goes to its parent.
func TestTreeRightToLeftKeys(t *testing.T) {
	srcOpen, cmdOpen := false, false
	tt := treeView(nil, fileTree(&srcOpen, &cmdOpen), nil)
	tt.SetDirection(ui.RightToLeft)
	tt.Key(0, ui.KeyTab)

	tt.Key(0, ui.KeyLeft)
	if !srcOpen || !tt.HasText("main.go") {
		t.Fatal("Left on a closed branch did not open it right to left")
	}
	tt.Key(0, ui.KeyLeft)
	if !tt.Focused("main.go") {
		t.Fatal("Left on an open branch did not move to its first child")
	}
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("src") {
		t.Fatal("Right on a child did not move to its parent")
	}
	tt.Key(0, ui.KeyRight)
	if srcOpen || tt.HasText("main.go") {
		t.Fatal("Right on an open branch did not close it right to left")
	}
}

// A nil onPick is safe to click, and an empty tree draws an empty tree rather
// than panicking.
func TestTreeNilCallbackAndEmpty(t *testing.T) {
	srcOpen, cmdOpen := true, false
	tt := treeView(nil, fileTree(&srcOpen, &cmdOpen), nil)
	if err := tt.Click("src"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("main.go"); err != nil {
		t.Fatal(err)
	}

	empty := treeView(nil, nil, nil)
	if _, ok := empty.AccessByRole(ui.RoleTree, ""); !ok {
		t.Fatal("the empty tree has no tree role")
	}
	if texts := empty.Texts(); len(texts) != 0 {
		t.Errorf("the empty tree shows %q", texts)
	}
}

// Rows separated by a level still take hoverRowGap: a nested group is a
// sibling column of its parent row, so it must carry the gap itself. Only the
// root column taking it would leave every level below the first touching.
func TestTreeNestedRowGap(t *testing.T) {
	rootOpen, branchOpen := true, true
	items := []TreeItem{
		{ID: "root", Label: "root", Open: &rootOpen, Children: []TreeItem{
			{ID: "first", Label: "first"},
			{ID: "branch", Label: "branch", Open: &branchOpen, Children: []TreeItem{
				{ID: "deep-a", Label: "deep-a"},
				{ID: "deep-b", Label: "deep-b"},
			}},
		}},
	}
	tt := treeView(nil, items, nil)

	rect := func(name string) ui.Rect {
		t.Helper()
		return treeItemInfo(t, tt, name).Bounds
	}
	near := func(a, b ui.Rect) float32 { return b.Y - (a.Y + a.H) }

	// One level down, first and branch are siblings in root's group.
	if gap := near(rect("first"), rect("branch")); math.Abs(float64(gap-hoverRowGap)) > 0.01 {
		t.Errorf("first to branch gap = %v, want %v", gap, hoverRowGap)
	}
	// Two levels down, deep-a and deep-b are siblings in branch's group.
	if gap := near(rect("deep-a"), rect("deep-b")); math.Abs(float64(gap-hoverRowGap)) > 0.01 {
		t.Errorf("deep-a to deep-b gap = %v, want %v", gap, hoverRowGap)
	}
}

// A badge is a visual hint, not part of the row's name, and it does not change
// the row's pitch: a badged row and a plain one stand the same height.
func TestTreeBadgeKeepsNameAndRowHeight(t *testing.T) {
	items := []TreeItem{
		{ID: "plain", Label: "plain"},
		{ID: "badged", Label: "badged", Icon: "check", Badge: "12"},
	}
	tt := treeView(nil, items, nil)

	plain, ok := tt.AccessByRole(ui.RoleTreeItem, "plain")
	if !ok {
		t.Fatal("no plain row")
	}
	badged, ok := tt.AccessByRole(ui.RoleTreeItem, "badged")
	if !ok {
		t.Fatal("the row with a badge is not named by its label alone")
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "badged 12"); ok {
		t.Error("the badge text joins the row's name")
	}
	if math.Abs(float64(plain.Bounds.H-badged.Bounds.H)) > 0.01 {
		t.Errorf("plain row %v high, badged row %v; a badge must not change the row's pitch",
			plain.Bounds.H, badged.Bounds.H)
	}
}

// The chevron turns from its closed direction down as the item opens: right to
// left it starts at 180 because icons are not mirrored.
func TestTreeChevronTurn(t *testing.T) {
	cases := []struct {
		progress float32
		rtl      bool
		want     float32
	}{
		{0, false, 0},
		{1, false, 90},
		{0.5, false, 45},
		{0, true, 180},
		{1, true, 90},
		{0.5, true, 135},
	}
	for _, c := range cases {
		if got := chevronTurn(c.progress, c.rtl); math.Abs(float64(got-c.want)) > 0.001 {
			t.Errorf("chevronTurn(%v, %v) = %v, want %v", c.progress, c.rtl, got, c.want)
		}
	}
}

// Every item needs its own ID: two items sharing one is a programming error,
// which the Tester, building in strict mode, panics on.
func TestTreeDuplicateIDsPanicInTester(t *testing.T) {
	msg, panicked := recoverMessage(func() {
		ui.NewTester(func() {
			items := []TreeItem{{ID: "same", Label: "one"}, {ID: "same", Label: "two"}}
			Tree(nil, items, nil)
		}, 200, 200)
	})
	if !panicked {
		t.Fatal("a tree with duplicate IDs did not panic")
	}
	if !strings.Contains(msg, "same") {
		t.Fatalf("panic message = %q, want it to name the duplicated key", msg)
	}
}
