package vlenyui

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// fileTree is the tree the tests below walk: a branch with a nested branch,
// and two items at the top.
func fileTree() []TreeItem {
	return []TreeItem{
		{ID: "src", Label: "src", Children: []TreeItem{
			{ID: "main", Label: "main.go"},
			{ID: "cmd", Label: "cmd", Children: []TreeItem{
				{ID: "tool", Label: "tool.go"},
			}},
			{ID: "mux", Label: "mux.go"},
		}},
		{ID: "mod", Label: "go.mod"},
		{ID: "sum", Label: "go.sum"},
	}
}

// treeView shows a tree for the tests below. A non-nil selected lets the user
// choose an item; a non-nil expanded owns the open branches.
func treeView(items []TreeItem, selected *ui.Signal[string], expanded *ui.Set[string]) *ui.Tester {
	return ui.NewTester(func() {
		tree := Tree(items, nil, nil, nil)
		if selected != nil {
			tree.Select(selected)
		}
		if expanded != nil {
			tree.Expanded(expanded)
		}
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

// The keys move the focus, open and close a branch, and Home and End go to the
// ends. A closed branch builds none of its children.
func TestTreeKeysMoveAndOpen(t *testing.T) {
	selected := ui.NewSignal("")
	expanded := ui.NewSet[string]()
	tt := treeView(fileTree(), selected, expanded)

	if tt.HasText("main.go") {
		t.Fatalf("a closed branch shows its children: %q", tt.Texts())
	}
	if err := tt.Click("src"); err != nil {
		t.Fatal(err)
	}
	if selected.Get() != "src" {
		t.Fatalf("clicking src chose %q", selected.Get())
	}
	tt.Key(0, ui.KeyRight)
	if !expanded.PeekHas("src") || !tt.HasText("main.go") {
		t.Fatal("Right on a closed branch did not open it")
	}
	steps := []struct {
		key   ui.Key
		focus string
	}{
		{ui.KeyDown, "main"},
		{ui.KeyDown, "cmd"},
		{ui.KeyRight, "cmd"}, // opens cmd
		{ui.KeyRight, "tool"},
		{ui.KeyLeft, "cmd"},
		{ui.KeyLeft, "cmd"}, // closes cmd
		{ui.KeyLeft, "src"},
		{ui.KeyHome, "src"},
		{ui.KeyEnd, "sum"},
		{ui.KeyUp, "mod"},
		{ui.KeyDown, "sum"},
		{ui.KeyDown, "sum"}, // the end holds
	}
	for _, step := range steps {
		tt.Key(0, step.key)
		if got := selected.Get(); got != step.focus {
			t.Fatalf("%v chose %q, want %s", step.key, got, step.focus)
		}
	}
	if expanded.PeekHas("cmd") || tt.HasText("tool.go") {
		t.Fatal("Left on the open cmd did not close it")
	}
	if info := treeItemInfo(t, tt, "src"); info.Level != 1 || !info.Expandable || !info.Expanded {
		t.Errorf("src = %+v, want an open top-level branch", info)
	}
}

// A click on the arrow opens and closes a branch without choosing the row: the
// arrow takes the click before it reaches the item, so it leaves the choice.
func TestTreeArrowClickToggles(t *testing.T) {
	selected := ui.NewSignal("mod")
	expanded := ui.NewSet[string]()
	tt := treeView(fileTree(), selected, expanded)

	row, ok := tt.Find("src")
	if !ok {
		t.Fatal("no text src")
	}
	// RowLabel names the row, so Find returns the row rather than its text;
	// the 16-wide arrow follows the row's 8-DIP start padding.
	x := row.X + 8 + 8
	y := row.Y + row.H/2
	tt.ClickAt(ui.Point{X: x, Y: y})
	if !expanded.PeekHas("src") || !tt.HasText("main.go") {
		t.Fatal("clicking the arrow did not open the branch")
	}
	if selected.Get() != "mod" {
		t.Errorf("opening the branch moved the choice to %q", selected.Get())
	}
	tt.ClickAt(ui.Point{X: x, Y: y})
	if expanded.PeekHas("src") || tt.HasText("main.go") {
		t.Fatal("clicking the arrow again did not close the branch")
	}
	if selected.Get() != "mod" {
		t.Errorf("closing the branch moved the choice to %q", selected.Get())
	}
}

// A click chooses the row and writes its key into the caller's signal; Enter
// reports the row through OnActivate, as Select, Segmented and Tabs do.
func TestTreePickAndActivate(t *testing.T) {
	selected := ui.NewSignal("mod")
	expanded := ui.NewSet[string]("src")
	activated := ""
	tt := ui.NewTester(func() {
		Tree(fileTree(), nil, nil, nil).
			Select(selected).Expanded(expanded).
			OnActivate(func(it TreeItem) { activated = it.ID })
	}, 400, 400)

	if info := treeItemInfo(t, tt, "go.mod"); !info.Selected {
		t.Error("the item selected by the caller is not exposed as selected")
	}
	if err := tt.Click("src"); err != nil {
		t.Fatal(err)
	}
	if got := selected.Get(); got != "src" {
		t.Errorf("clicking src left selected at %q, want src", got)
	}
	if info := treeItemInfo(t, tt, "src"); !info.Selected {
		t.Error("the clicked item is not exposed as selected")
	}
	if info := treeItemInfo(t, tt, "go.mod"); info.Selected {
		t.Error("the item left behind is still exposed as selected")
	}

	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if activated != "main" {
		t.Errorf("Enter on main.go activated %q, want main", activated)
	}
}

// A tree without a select signal still draws its rows, and a click does not
// panic or write anything.
func TestTreeNoSelection(t *testing.T) {
	expanded := ui.NewSet[string]("src")
	tt := treeView(fileTree(), nil, expanded)
	if err := tt.Click("main.go"); err != nil {
		t.Fatal(err)
	}
}

// Typing the first letters moves the choice to the item starting with them;
// the same letter again moves on round, and more letters match the longer
// name.
func TestTreeTypeAhead(t *testing.T) {
	selected := ui.NewSignal("")
	expanded := ui.NewSet[string]("src")
	tt := treeView(fileTree(), selected, expanded)
	if err := tt.Click("src"); err != nil {
		t.Fatal(err)
	}

	steps := []struct {
		key   ui.Key
		focus string
	}{
		{ui.KeyM, "main"},
		{ui.KeyM, "mux"},
		{ui.KeyM, "main"},
	}
	for _, step := range steps {
		tt.Advance(2 * time.Second) // apart, not one word
		tt.Key(0, step.key)
		if got := selected.Get(); got != step.focus {
			t.Fatalf("typing %v chose %q, want %s", step.key, got, step.focus)
		}
	}
	tt.Advance(2 * time.Second)
	tt.Key(0, ui.KeyG)
	tt.Key(0, ui.KeyO)
	if got := selected.Get(); got != "mod" {
		t.Error("typing go did not choose go.mod")
	}
}

// A child indents its start by one step per level: on the left reading left to
// right, and on the right reading right to left, with the tree's own level
// still starting at 1. The base flips the start edge, so the kit must not flip
// it again. The label fills the rest of the row, so in right to left its right
// edge, not its left, is the start the indent moves.
func TestTreeIndentFollowsDirection(t *testing.T) {
	expanded := ui.NewSet[string]("src", "cmd")
	// Find matches a row's accessible name before its content, and RowLabel
	// names every row; name the rows apart from their labels so Find returns
	// the label text, the box whose start the indent moves.
	tt := ui.NewTester(func() {
		tree := Tree(fileTree(), nil, nil, nil)
		tree.Expanded(expanded)
		tree.RowLabel(func(it TreeItem) string { return "row " + it.ID })
	}, 400, 400)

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
	if got := treeItemInfo(t, tt, "row tool").Level; got != 3 {
		t.Errorf("tool.go level = %d, want 3", got)
	}

	tt.SetDirection(ui.RightToLeft)
	src, _ = tt.Find("src")
	main, _ = tt.Find("main.go")
	cmd, _ = tt.Find("cmd")
	tool, _ = tt.Find("tool.go")
	if main.X+main.W >= src.X+src.W || tool.X+tool.W >= cmd.X+cmd.W {
		t.Errorf("right to left: main ends at %v, src at %v, tool at %v, cmd at %v; want each child further left",
			main.X+main.W, src.X+src.W, tool.X+tool.W, cmd.X+cmd.W)
	}
	if got := treeItemInfo(t, tt, "row tool").Level; got != 3 {
		t.Errorf("right to left: tool.go level = %d, want 3", got)
	}
}

// Right to left, the keys that point back and forth swap: Left opens and goes
// into a branch, Right closes it and goes to its parent.
func TestTreeRightToLeftKeys(t *testing.T) {
	selected := ui.NewSignal("")
	expanded := ui.NewSet[string]()
	tt := treeView(fileTree(), selected, expanded)
	tt.SetDirection(ui.RightToLeft)

	if err := tt.Click("src"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyLeft)
	if !expanded.PeekHas("src") || !tt.HasText("main.go") {
		t.Fatal("Left on a closed branch did not open it right to left")
	}
	tt.Key(0, ui.KeyLeft)
	if got := selected.Get(); got != "main" {
		t.Fatalf("Left on an open branch chose %q, want its first child", got)
	}
	tt.Key(0, ui.KeyRight)
	if got := selected.Get(); got != "src" {
		t.Fatalf("Right on a child chose %q, want its parent", got)
	}
	tt.Key(0, ui.KeyRight)
	if expanded.PeekHas("src") || tt.HasText("main.go") {
		t.Fatal("Right on an open branch did not close it right to left")
	}
}

// A nil row draws the kit's content, and an empty tree draws an empty tree
// rather than panicking.
func TestTreeDefaultRowAndEmpty(t *testing.T) {
	tt := treeView(nil, ui.NewSignal(""), nil)
	if _, ok := tt.AccessByRole(ui.RoleTree, ""); !ok {
		t.Fatal("the empty tree has no tree role")
	}
	if texts := tt.Texts(); len(texts) != 0 {
		t.Errorf("the empty tree shows %q", texts)
	}

	items := []TreeItem{
		{ID: "plain", Label: "plain"},
		{ID: "badged", Label: "badged", Icon: "check", Badge: "12"},
	}
	tt = treeView(items, ui.NewSignal(""), nil)
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "plain"); !ok {
		t.Fatal("no plain row")
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "badged"); !ok {
		t.Fatal("the row with a badge is not named by its label alone")
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "badged 12"); ok {
		t.Error("the badge text joins the row's name")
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
