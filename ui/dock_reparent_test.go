package vlenyui

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// dockInputTab draws a text field in tab a and records how often each
// body is built.
func dockInputTab(text *ui.Signal[string], calls map[string]int) DockProps {
	p := dockSampleProps()
	p.Content = func(t DockTab) {
		calls[t.ID]++
		if t.ID == "a" {
			ui.TextInput(text).Label("field")
			return
		}
		ui.Text("body " + t.Title)
	}
	return p
}

// A tab dragged to another tabset keeps its mounted body: Content is not
// called again, and the text field keeps its caret.
func TestDockMoveBetweenHostsKeepsBody(t *testing.T) {
	layout, left, right := dockTwoGroups()
	text := ui.NewSignal("abc")
	calls := map[string]int{}
	tt := dockTester(layout, dockInputTab(text, calls), 800, 600)
	if err := tt.Focus("field"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyLeft) // caret before c

	dockDragTo(tt, dockTab(t, tt, "Alpha"), dockPanel(t, tt, "Gamma"))
	tt.Frame()
	if dockTabIndex(left.Tabs, "a") >= 0 || dockTabIndex(right.Tabs, "a") < 0 {
		t.Fatalf("the drag left a in %v and %v, want it in the right tabset", left.Tabs, right.Tabs)
	}
	if got := calls["a"]; got != 1 {
		t.Errorf("Content built the moved tab %d times, want 1", got)
	}
	if err := tt.Focus("field"); err != nil {
		t.Fatal(err)
	}
	tt.Type("X")
	if got := text.Peek(); got != "abXc" {
		t.Errorf("text = %q after moving the tab, want the caret kept before c", got)
	}
}

// A scroll view in a moved tab keeps its offset: the marker inside it
// stays where it was relative to the body.
func TestDockMoveBetweenHostsKeepsScroll(t *testing.T) {
	layout, _, right := dockTwoGroups()
	p := dockSampleProps()
	p.Content = func(tab DockTab) {
		if tab.ID != "a" {
			ui.Text("body " + tab.Title)
			return
		}
		ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			ui.Column().Style(style.Width(style.Fill)).Children(func() {
				ui.Box().Style(style.Width(style.Fill), style.Height(300))
				ui.Text("marker").Label("marker")
				ui.Box().Style(style.Width(style.Fill), style.Height(600))
			})
		})
	}
	tt := dockTester(layout, p, 800, 600)
	body := dockPanel(t, tt, "Alpha")
	tt.Scroll(ui.Point{X: body.X + body.W/2, Y: body.Y + body.H/2}, 0, 120)
	before, ok := tt.Find("marker")
	if !ok {
		t.Fatal("the marker is not shown")
	}
	offset := before.Y - body.Y
	if offset > 250 {
		t.Fatalf("the body did not scroll: the marker sits %v below the body top", offset)
	}
	if !DockMove(layout, "a", DockDropTarget{Node: right}) {
		t.Fatal("the move was refused")
	}
	tt.Frame()
	afterPanel := dockPanel(t, tt, "Alpha")
	after, ok := tt.Find("marker")
	if !ok {
		t.Fatal("the marker is not shown after the move")
	}
	if got := after.Y - afterPanel.Y; got < offset-2 || got > offset+2 {
		t.Errorf("the marker sits %v below the body after the move, was %v: the scroll was lost", got, offset)
	}
}

// Splitting a tab off into its own tabset keeps its body, and the focus
// inside it.
func TestDockMoveToSplitKeepsBody(t *testing.T) {
	layout, left, _ := dockTwoGroups()
	text := ui.NewSignal("abc")
	calls := map[string]int{}
	tt := dockTester(layout, dockInputTab(text, calls), 800, 600)
	if err := tt.Focus("field"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyLeft)
	if !DockMove(layout, "a", DockDropTarget{Node: left, Edge: DockBottom}) {
		t.Fatal("the split move was refused")
	}
	tt.Frame()
	if pane := layout.Root.First; pane == nil || pane.Type != DockSplitNode || !pane.Vertical ||
		pane.Second == nil || len(pane.Second.Tabs) != 1 || pane.Second.Tabs[0].ID != "a" {
		t.Fatalf("the left pane is %v, want a vertical split holding a", pane)
	}
	if got := calls["a"]; got != 1 {
		t.Errorf("Content built the moved tab %d times, want 1", got)
	}
	if !tt.Focused("field") {
		t.Error("the text field lost the focus across the split")
	}
	tt.Type("X")
	if got := text.Peek(); got != "abXc" {
		t.Errorf("text = %q after the split, want the caret kept before c", got)
	}
}

// Maximizing a tabset and restoring it keep the chosen body mounted.
func TestDockMaximizeKeepsBody(t *testing.T) {
	layout, left, _ := dockTwoGroups()
	left.ID = "left"
	text := ui.NewSignal("abc")
	calls := map[string]int{}
	tt := dockTester(layout, dockInputTab(text, calls), 800, 600)
	if err := tt.Focus("field"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyLeft)
	if !DockMaximize(layout, "left") {
		t.Fatal("DockMaximize did not find the tabset")
	}
	tt.Frame()
	if got := calls["a"]; got != 1 {
		t.Errorf("Content built the tab %d times on maximize, want 1", got)
	}
	if !tt.Focused("field") {
		t.Error("the text field lost the focus on maximize")
	}
	if !DockRestore(layout) {
		t.Fatal("DockRestore reported nothing maximized")
	}
	tt.Frame()
	if got := calls["a"]; got != 1 {
		t.Errorf("Content built the tab %d times on restore, want 1", got)
	}
	tt.Type("X")
	if got := text.Peek(); got != "abXc" {
		t.Errorf("text = %q after restore, want the caret kept before c", got)
	}
}

// Moving a tab into a floating panel keeps its mounted body and focus.
func TestDockMoveToFloatKeepsBody(t *testing.T) {
	layout := &DockLayout{
		Root: NewDockTabset(
			DockTab{ID: "a", Title: "Alpha"},
			DockTab{ID: "b", Title: "Beta"},
		),
		Floating: []DockFloat{{
			ID: "f1", X: 400, Y: 60, W: 300, H: 240,
			Tabs: []DockTab{{ID: "c", Title: "Gamma"}},
		}},
	}
	text := ui.NewSignal("abc")
	calls := map[string]int{}
	tt := dockTester(layout, dockInputTab(text, calls), 900, 600)
	if err := tt.Focus("field"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyLeft)
	if !DockMove(layout, "a", DockDropTarget{Float: &layout.Floating[0]}) {
		t.Fatal("the move to the float was refused")
	}
	tt.Frame()
	if got := calls["a"]; got != 1 {
		t.Errorf("Content built the floated tab %d times, want 1", got)
	}
	if !tt.Focused("field") {
		t.Error("the text field lost the focus moving to the float")
	}
	tt.Type("X")
	if got := text.Peek(); got != "abXc" {
		t.Errorf("text = %q after floating, want the caret kept before c", got)
	}
}

// Switching away from a tab without KeepAlive drops its body: coming
// back builds a fresh one, so the old caret is gone.
func TestDockSwitchWithoutKeepAliveBuildsNewBody(t *testing.T) {
	layout := &DockLayout{Root: NewDockTabset(
		DockTab{ID: "a", Title: "Alpha"},
		DockTab{ID: "b", Title: "Beta"},
	)}
	text := ui.NewSignal("abc")
	calls := map[string]int{}
	tt := dockTester(layout, dockInputTab(text, calls), 800, 400)
	if err := tt.Focus("field"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyLeft)

	dockClickTab(t, tt, "Beta")
	tt.Frame()
	if got := calls["a"]; got != 1 {
		t.Fatalf("Alpha was built %d times after leaving, want 1", got)
	}
	dockClickTab(t, tt, "Alpha")
	tt.Frame()
	if got := calls["a"]; got != 2 {
		t.Fatalf("Content built Alpha %d times after coming back, want a fresh body", got)
	}
	if err := tt.Focus("field"); err != nil {
		t.Fatal(err)
	}
	tt.Type("X")
	if got := text.Peek(); got != "abcX" {
		t.Errorf("text = %q, want a fresh caret at the end", got)
	}
}

// A KeepAlive tab keeps its body, and the caret in it, while another tab
// is chosen.
func TestDockKeepAliveKeepsState(t *testing.T) {
	layout := &DockLayout{Root: NewDockTabset(
		DockTab{ID: "a", Title: "Alpha", KeepAlive: true},
		DockTab{ID: "b", Title: "Beta"},
	)}
	text := ui.NewSignal("abc")
	calls := map[string]int{}
	tt := dockTester(layout, dockInputTab(text, calls), 800, 400)
	if err := tt.Focus("field"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyLeft)

	dockClickTab(t, tt, "Beta")
	tt.Frame()
	dockClickTab(t, tt, "Alpha")
	tt.Frame()
	if got := calls["a"]; got != 1 {
		t.Fatalf("Content built the kept-alive tab %d times, want 1", got)
	}
	if err := tt.Focus("field"); err != nil {
		t.Fatal(err)
	}
	tt.Type("X")
	if got := text.Peek(); got != "abXc" {
		t.Errorf("text = %q, want the caret kept before c", got)
	}
}

// Closing a tab drops its body from the cache: the same ID added later
// builds a fresh body instead of reusing the closed one.
func TestDockCloseTabDropsBody(t *testing.T) {
	layout := &DockLayout{Root: NewDockTabset(
		DockTab{ID: "a", Title: "Alpha"},
		DockTab{ID: "b", Title: "Beta"},
	)}
	text := ui.NewSignal("abc")
	calls := map[string]int{}
	var first ui.Element
	p := dockInputTab(text, calls)
	p.Content = func(tab DockTab) {
		calls[tab.ID]++
		if tab.ID == "a" {
			ti := ui.TextInput(text)
			ti.Label("field")
			if calls["a"] == 1 {
				first = ti.Element
			}
			return
		}
		ui.Text("body " + tab.Title)
	}
	p.OnClose = func(tab DockTab) { DockRemoveTab(layout, tab.ID) }
	tt := dockTester(layout, p, 800, 400)
	if !first.Valid() {
		t.Fatal("the first body was not made")
	}
	if err := tt.Click("Close Alpha"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if first.Valid() {
		t.Error("the closed tab's body is still alive")
	}
	if _, ok := tt.AccessByRole(ui.RoleTabPanel, "Alpha"); ok {
		t.Error("the closed tab still shows a body")
	}
	if got := calls["a"]; got != 1 {
		t.Fatalf("Content built the closed tab %d times, want 1", got)
	}
	// The same ID comes back: it must build a new body, not revive the old.
	layout.Root.Tabs = append(layout.Root.Tabs, DockTab{ID: "a", Title: "Again"})
	layout.Root.Selected = len(layout.Root.Tabs) - 1
	if s := dockShowing(layout); s != nil {
		s.bump()
	}
	tt.Frame()
	if got := calls["a"]; got != 2 {
		t.Errorf("Content built the returned ID %d times, want 2", got)
	}
	if _, ok := tt.AccessByRole(ui.RoleTabPanel, "Again"); !ok {
		t.Error("the returned tab has no body")
	}
}

// A tab without an ID keeps its body by its place, so moving it to
// another host builds a new one rather than sharing it.
func TestDockNoIDTabMoveBuildsNewBody(t *testing.T) {
	left := NewDockTabset(DockTab{Title: "Alpha"})
	right := NewDockTabset(DockTab{ID: "c", Title: "Gamma"})
	layout := &DockLayout{Root: NewDockSplit(false, 50, left, right)}
	calls := 0
	p := dockSampleProps()
	p.Content = func(tab DockTab) {
		if tab.Title == "Alpha" {
			calls++
		}
		ui.Text("body " + tab.Title)
	}
	tt := dockTester(layout, p, 800, 600)
	dockDragTo(tt, dockTab(t, tt, "Alpha"), dockPanel(t, tt, "Gamma"))
	tt.Frame()
	if got := len(left.Tabs); got != 0 {
		t.Fatalf("the left tabset still holds %d tabs", got)
	}
	if calls != 2 {
		t.Errorf("Content built the moved tab %d times, want 2 for a tab without an ID", calls)
	}
	if _, ok := tt.AccessByRole(ui.RoleTabPanel, "Alpha"); !ok {
		t.Error("the moved tab has no body")
	}
}

// Closing a tab without an ID lets the next tab take its place: the new
// occupant builds its own body instead of showing the closed tab's.
func TestDockCloseNoIDTabRebuildsNextTabBody(t *testing.T) {
	layout := &DockLayout{Root: NewDockTabset(
		DockTab{Title: "Alpha"},
		DockTab{Title: "Beta"},
	)}
	var calls []string
	p := dockSampleProps()
	p.Content = func(tab DockTab) {
		calls = append(calls, tab.Title)
		ui.Text("body " + tab.Title)
	}
	p.OnClose = func(tab DockTab) {
		tabs := layout.Root.Tabs
		for i, x := range tabs {
			if x.Title == tab.Title {
				layout.Root.Tabs = append(tabs[:i], tabs[i+1:]...)
				return
			}
		}
	}
	tt := dockTester(layout, p, 800, 400)
	if err := tt.Click("Close Alpha"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if got := len(layout.Root.Tabs); got != 1 || layout.Root.Tabs[0].Title != "Beta" {
		t.Fatalf("the tabs left are %v, want Beta", layout.Root.Tabs)
	}
	if !slices.Equal(calls, []string{"Alpha", "Beta"}) {
		t.Errorf("Content built %v, want Alpha then Beta", calls)
	}
	if !tt.HasText("body Beta") {
		t.Error("the remaining tab does not show its own body")
	}
	if tt.HasText("body Alpha") {
		t.Error("the closed tab's body still shows")
	}
}

// A control the caller puts in HeaderActions keeps its focus when the dock
// builds again.
func TestDockHeaderActionKeepsFocusAcrossRebuild(t *testing.T) {
	layout := &DockLayout{Root: NewDockTabset(
		DockTab{ID: "a", Title: "Alpha"},
		DockTab{ID: "b", Title: "Beta"},
	)}
	p := dockSampleProps()
	p.HeaderActions = func(DockDropTarget) { ui.Button("Header action") }
	tt := dockTester(layout, p, 800, 400)
	if err := tt.Focus("Header action"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("Header action") {
		t.Fatal("the header action did not take the focus")
	}
	if s := dockShowing(layout); s != nil {
		s.bump()
	}
	tt.Frame()
	if !tt.Focused("Header action") {
		t.Error("the header action lost the focus on a rebuild")
	}
}
