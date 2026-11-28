package uikit

import (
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
	return ui.NewTester(func(c *ui.Context) {
		Tree(c, selected, items, onPick)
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
// the chevron takes the click before it reaches the item.
func TestTreeChevronClickToggles(t *testing.T) {
	srcOpen, cmdOpen := false, false
	picked := ""
	tt := treeView(nil, fileTree(&srcOpen, &cmdOpen), func(id string) { picked = id })

	chevron := func() (float32, float32) {
		row := treeItemInfo(t, tt, "src")
		x := row.Bounds.X + row.Bounds.W - TreeRowPadX - SelectGlyphSize/2
		return x, row.Bounds.Y + row.Bounds.H/2
	}
	x, y := chevron()
	tt.ClickAt(x, y)
	if !srcOpen || !tt.HasText("main.go") {
		t.Fatal("clicking the chevron did not open the branch")
	}
	if picked != "" {
		t.Errorf("clicking the chevron picked %q, want no pick", picked)
	}
	tt.ClickAt(x, y)
	if srcOpen || tt.HasText("main.go") {
		t.Fatal("clicking the chevron again did not close the branch")
	}
}

// A click, Enter or Space picks a row and reports its ID; the tree reads the
// selected pointer without writing it, so the caller chooses when it changes.
func TestTreePickReportsID(t *testing.T) {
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
	if selected != "mod" {
		t.Errorf("selected changed to %q; the tree must not write it", selected)
	}
	selected = picked
	tt.Frame()
	if info := treeItemInfo(t, tt, "src"); !info.Selected {
		t.Error("the item the caller selected is not exposed as selected")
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

// Every item needs its own ID: two items sharing one is a programming error,
// which the Tester, building in strict mode, panics on.
func TestTreeDuplicateIDsPanicInTester(t *testing.T) {
	msg, panicked := recoverMessage(func() {
		ui.NewTester(func(c *ui.Context) {
			items := []TreeItem{{ID: "same", Label: "one"}, {ID: "same", Label: "two"}}
			Tree(c, nil, items, nil)
		}, 200, 200)
	})
	if !panicked {
		t.Fatal("a tree with duplicate IDs did not panic")
	}
	if !strings.Contains(msg, "same") {
		t.Fatalf("panic message = %q, want it to name the duplicated key", msg)
	}
}
