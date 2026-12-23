package vlenyui

import (
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// tabStrip shows one strip for the behavior tests below.
func tabStrip(selected *ui.Signal[int], labels []string, p TabsProps) *ui.Tester {
	return ui.NewTester(func() {
		Tabs(selected, labels, p)
	}, 320, 240)
}

// A click writes the tab's index back into the pointer, and assistive
// technology sees the strip as a tab list whose chosen tab is selected.
func TestTabsClickChooses(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := tabStrip(selected, []string{"General", "Appearance", "Advanced"}, TabsProps{})

	if _, ok := tt.AccessByRole(ui.RoleTabList, ""); !ok {
		t.Fatal("the strip has no tab list role")
	}
	if err := tt.Click("Advanced"); err != nil {
		t.Fatal(err)
	}
	if selected.Get() != 2 {
		t.Errorf("selected = %d after clicking Advanced, want 2", selected)
	}
	chosen, ok := tt.AccessByRole(ui.RoleTab, "Advanced")
	if !ok {
		t.Fatal("the strip has no tab named Advanced")
	}
	if !chosen.Selected {
		t.Error("the clicked tab is not the selected one")
	}
	if other, ok := tt.AccessByRole(ui.RoleTab, "General"); !ok || other.Selected {
		t.Errorf("the tab left behind = (%v, %v), want it unselected", other.Selected, ok)
	}
}

// The strip is one stop of Tab; the arrows, Home and End choose while it has
// the focus and write the choice back into the pointer.
func TestTabsKeysChoose(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := tabStrip(selected, []string{"General", "Appearance", "Advanced"}, TabsProps{})

	tt.Key(0, ui.KeyTab)
	steps := []struct {
		key  ui.Key
		want int
	}{
		{ui.KeyRight, 1},
		{ui.KeyEnd, 2},
		{ui.KeyLeft, 1},
		{ui.KeyHome, 0},
	}
	for _, step := range steps {
		tt.Key(0, step.key)
		if selected.Get() != step.want {
			t.Fatalf("after %v selected = %d, want %d", step.key, selected.Get(), step.want)
		}
	}
}

// A disabled tab is exposed as disabled and takes neither a click nor a key:
// the arrows step over it to the next enabled tab.
func TestTabsSkipDisabled(t *testing.T) {
	selected := ui.NewSignal(0)
	disabled := TabsProps{Disabled: []bool{false, true, false}}
	tt := tabStrip(selected, []string{"General", "Appearance", "Advanced"}, disabled)

	mid, ok := tt.AccessByRole(ui.RoleTab, "Appearance")
	if !ok || !mid.Disabled {
		t.Fatalf("the disabled tab = (%+v, %v), want it disabled", mid, ok)
	}
	if err := tt.Click("Appearance"); err != nil {
		t.Fatal(err)
	}
	if selected.Get() != 0 {
		t.Errorf("clicking the disabled tab chose %d, want the pointer left at 0", selected.Get())
	}

	selected.Set(0)
	tt = tabStrip(selected, []string{"General", "Appearance", "Advanced"}, disabled)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if selected.Get() != 2 {
		t.Errorf("Right from General chose %d, want the enabled Advanced at 2", selected.Get())
	}
	tt.Key(0, ui.KeyLeft)
	if selected.Get() != 0 {
		t.Errorf("Left from Advanced chose %d, want the enabled General at 0", selected.Get())
	}
}

// The strip takes the inline height, and every tab fills it.
func TestTabsHeight(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := tabStrip(selected, []string{"General", "Appearance"}, TabsProps{})

	list, ok := tt.AccessByRole(ui.RoleTabList, "")
	if !ok {
		t.Fatal("the strip has no tab list role")
	}
	if list.Bounds.H != InlineHeight {
		t.Errorf("strip height = %v, want the InlineHeight token %v", list.Bounds.H, InlineHeight)
	}
	for _, name := range []string{"General", "Appearance"} {
		tab, ok := tt.AccessByRole(ui.RoleTab, name)
		if !ok {
			t.Fatalf("no tab named %s", name)
		}
		if tab.Bounds.H != InlineHeight {
			t.Errorf("tab %s height = %v, want the InlineHeight token %v", name, tab.Bounds.H, InlineHeight)
		}
	}
}

// The list is as wide as its tabs even where the parent would stretch it, as
// a column does by default: it ends at its last tab instead of running to the
// parent's edge.
func TestTabsListFitsContent(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			Tabs(selected, []string{"General", "Appearance"}, TabsProps{})
		})
	}, 320, 240)

	list, ok := tt.AccessByRole(ui.RoleTabList, "")
	if !ok {
		t.Fatal("the strip has no tab list role")
	}
	last, ok := tt.AccessByRole(ui.RoleTab, "Appearance")
	if !ok {
		t.Fatal("the strip has no tab named Appearance")
	}
	wantRight := last.Bounds.X + last.Bounds.W
	gotRight := list.Bounds.X + list.Bounds.W
	if diff := gotRight - wantRight; diff > 0.5 || diff < -0.5 {
		t.Errorf("list right edge = %v, want the last tab's %v", gotRight, wantRight)
	}
	if list.Bounds.W >= 320 {
		t.Errorf("list width = %v, want it narrower than the 320-wide column", list.Bounds.W)
	}
}

// movableTabs shows a strip whose labels a signal holds, so a close or a move
// rebuilds it as a document strip does, and gives it the callbacks that update
// the signal.
func movableTabs(selected *ui.Signal[int], names *ui.Signal[[]string]) *ui.Tester {
	return ui.NewTester(func() {
		ui.Dynamic(func() {
			Tabs(selected, names.Get(), TabsProps{
				OnClose: func(i int) {
					next := slices.Clone(names.Peek())
					names.Set(slices.Delete(next, i, i+1))
				},
				Reorder: func(from, to int) {
					names.Set(ui.MoveItems(names.Peek(), []int{from}, to))
				},
			}).Label("Files")
		})
	}, 480, 200)
}

// The close button closes the tab it sits in without choosing it, the choice
// moves to the tab after the one closed, and Delete closes the focused tab.
func TestTabsClose(t *testing.T) {
	names := ui.NewSignalFunc([]string{"A", "B", "C"}, slices.Equal[[]string])
	selected := ui.NewSignal(1)
	tt := movableTabs(selected, names)

	b, ok := tt.AccessByRole(ui.RoleTab, "B")
	if !ok {
		t.Fatal("the strip has no tab named B")
	}
	// The × sits at the tab's trailing content edge.
	at := ui.Point{
		X: b.Bounds.X + b.Bounds.W - tabsPaddingX - tabsCloseSize/2,
		Y: b.Bounds.Y + b.Bounds.H/2,
	}
	tt.ClickAt(at)
	tt.Frame()
	tt.Frame()
	if got := names.Peek(); !slices.Equal(got, []string{"A", "C"}) {
		t.Fatalf("closing B left %v, want [A C]", got)
	}
	if selected.Get() != 1 {
		t.Errorf("selected = %d after closing B, want the tab after it at 1", selected.Get())
	}

	// Delete closes the tab with the focus, as WAI-ARIA's tabs do.
	tt.Click("A")
	tt.Key(0, ui.KeyDelete)
	tt.Frame()
	tt.Frame()
	if got := names.Peek(); !slices.Equal(got, []string{"C"}) {
		t.Fatalf("deleting A left %v, want [C]", got)
	}
}

// The close button takes the pointer in its hit slop without changing its
// box: a click past the slop selects the tab instead of closing it.
func TestTabsCloseHitSlop(t *testing.T) {
	names := ui.NewSignalFunc([]string{"A", "B", "C"}, slices.Equal[[]string])
	selected := ui.NewSignal(0)
	tt := movableTabs(selected, names)

	b, ok := tt.AccessByRole(ui.RoleTab, "B")
	if !ok {
		t.Fatal("the strip has no tab named B")
	}
	cx := b.Bounds.X + b.Bounds.W - tabsPaddingX - tabsCloseSize/2
	cy := b.Bounds.Y + b.Bounds.H/2
	boxBottom := cy + tabsCloseSize/2

	// Past the slop, still over the tab: the tab is chosen, not closed.
	tt.ClickAt(ui.Point{X: cx, Y: boxBottom + tabCloseHitSlop + 2})
	tt.Frame()
	tt.Frame()
	if got := names.Peek(); !slices.Equal(got, []string{"A", "B", "C"}) {
		t.Fatalf("clicking past the slop left %v, want the tabs untouched", got)
	}
	if selected.Get() != 1 {
		t.Fatalf("selected = %d after clicking the tab beside its close button, want 1", selected.Get())
	}

	// Inside the slop but outside the box: the close button takes it.
	tt.ClickAt(ui.Point{X: cx, Y: boxBottom + tabCloseHitSlop/2})
	tt.Frame()
	tt.Frame()
	if got := names.Peek(); !slices.Equal(got, []string{"A", "C"}) {
		t.Fatalf("closing B in its slop left %v, want [A C]", got)
	}
}

// Dragging a tab past another's middle moves it there, and the dragged tab
// becomes the chosen one.
func TestTabsReorder(t *testing.T) {
	names := ui.NewSignalFunc([]string{"One", "Two", "Three"}, slices.Equal[[]string])
	selected := ui.NewSignal(0)
	tt := movableTabs(selected, names)

	one, ok := tt.AccessByRole(ui.RoleTab, "One")
	if !ok {
		t.Fatal("the strip has no tab named One")
	}
	two, ok := tt.AccessByRole(ui.RoleTab, "Two")
	if !ok {
		t.Fatal("the strip has no tab named Two")
	}
	from := ui.Point{X: one.Bounds.X + tabsPaddingX + 8, Y: one.Bounds.Y + one.Bounds.H/2}
	to := ui.Point{X: two.Bounds.X + two.Bounds.W*3/4, Y: two.Bounds.Y + two.Bounds.H/2}
	tt.Press(from, 0)
	tt.MoveTo(ui.Point{X: from.X + 8, Y: from.Y + 8})
	tt.MoveTo(to)
	tt.Release(to)
	tt.Frame()
	tt.Frame()
	if got := names.Peek(); !slices.Equal(got, []string{"Two", "One", "Three"}) {
		t.Fatalf("dragging One past Two left %v, want [Two One Three]", got)
	}
	if selected.Get() != 1 {
		t.Errorf("selected = %d after dragging One, want 1", selected.Get())
	}
}

// Tabs needs the pointer it chooses into; a nil one is a programming error,
// caught before the context is read.
func TestTabsNilSelectedPanics(t *testing.T) {
	msg, panicked := recoverMessage(func() {
		Tabs(nil, nil, TabsProps{})
	})
	if !panicked {
		t.Fatal("Tabs with a nil selected pointer did not panic")
	}
	if !strings.Contains(msg, "Tabs") || !strings.Contains(msg, "selected") {
		t.Fatalf("panic message = %q, want it to name Tabs and the selected pointer", msg)
	}
}

// A slight movement below the drag threshold stays a click instead of
// starting a reorder.
func TestTabsSmallMoveDoesNotReorder(t *testing.T) {
	names := ui.NewSignalFunc([]string{"One", "Two", "Three"}, slices.Equal[[]string])
	selected := ui.NewSignal(1)
	tt := movableTabs(selected, names)
	one, ok := tt.AccessByRole(ui.RoleTab, "One")
	if !ok {
		t.Fatal("the strip has no tab named One")
	}
	from := ui.Point{X: one.Bounds.X + tabsPaddingX + 8, Y: one.Bounds.Y + one.Bounds.H/2}
	tt.Press(from, 0)
	tt.MoveTo(ui.Point{X: from.X + 5, Y: from.Y})
	tt.Release(ui.Point{X: from.X + 5, Y: from.Y})
	tt.Frame()
	if got := names.Peek(); !slices.Equal(got, []string{"One", "Two", "Three"}) {
		t.Fatalf("a 5 DIP move reordered the tabs to %v", got)
	}
}
