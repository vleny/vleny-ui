package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// listNames are the rows the tests below draw.
var listNames = []string{"Alpha", "Beta", "Gamma"}

// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
// listView draws those rows with the state and props the test gives.
func listView(state *ui.ListState, count int, p ListViewProps, row func(ui.ListRow)) *ui.Tester {
	if row == nil {
		row = func(r ui.ListRow) {
			ui.Text(r.Context, listNames[r.Index])
		}
	}
	p.Count = count
	return ui.NewTester(func() {
		ListView(state, p, row)
	}, 400, 400)
}

// The list carries its name for assistive technology, and its rows share the
// kit's minimum pitch.
func TestListViewLabelAndRowHeight(t *testing.T) {
	// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
	state := ui.ListState{
		Label: func(i int) string { return listNames[i] },
	}
	tr := listView(&state, len(listNames), ListViewProps{Label: "Files"}, nil)
	tr.Frame()

	if _, ok := tr.AccessByRole(ui.RoleList, "Files"); !ok {
		t.Fatal("the list is not named for assistive technology")
	}
	for _, name := range listNames {
		if _, ok := tr.AccessByRole(ui.RoleListItem, name); !ok {
			t.Fatalf("no list item named %s", name)
		}
	}
	alpha, okA := tr.Find("Alpha")
	beta, okB := tr.Find("Beta")
	gamma, okG := tr.Find("Gamma")
	if !okA || !okB || !okG {
		t.Fatal("a row's text is not drawn")
	}
	if !near(beta.Y-alpha.Y, InlineHeight) {
		t.Errorf("row pitch = %v, want %v", beta.Y-alpha.Y, InlineHeight)
	}
	if !near(gamma.Y-beta.Y, InlineHeight) {
		t.Errorf("row pitch = %v, want %v", gamma.Y-beta.Y, InlineHeight)
	}
}

// A given minimum height raises every row.
func TestListViewGivenRowHeight(t *testing.T) {
	tr := listView(nil, len(listNames), ListViewProps{RowHeight: 40}, nil)
	tr.Frame()

	alpha, _ := tr.Find("Alpha")
	beta, _ := tr.Find("Beta")
	if !near(beta.Y-alpha.Y, 40) {
		t.Errorf("row pitch = %v, want the given 40", beta.Y-alpha.Y)
	}
}

// A click chooses the row it lands on through the caller's state, and the
// row builder sees the choice on the next pass.
func TestListViewClickChoosesRow(t *testing.T) {
	selected := 0
	// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
	state := ui.ListState{Selected: &selected}
	tr := listView(&state, len(listNames), ListViewProps{}, func(r ui.ListRow) {
		name := listNames[r.Index]
		if r.Selected() {
			name = "chosen " + name
		}
		ui.Text(r.Context, name)
	})
	tr.Frame()

	if err := tr.Click("Beta"); err != nil {
		t.Fatal(err)
	}
	if selected != 1 {
		t.Fatalf("clicking Beta chose row %d, want 1", selected)
	}
	tr.Frame()
	if !tr.HasText("chosen Beta") {
		t.Errorf("the row builder did not see the choice: %q", tr.Texts())
	}
}

// Once a click gives the list the focus, the arrow keys and Home and End move
// the choice.
func TestListViewKeysMoveTheChoice(t *testing.T) {
	selected := -1
	// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
	state := ui.ListState{Selected: &selected}
	tr := listView(&state, len(listNames), ListViewProps{}, nil)
	tr.Frame()

	if err := tr.Click("Alpha"); err != nil {
		t.Fatal(err)
	}
	tr.Key(0, ui.KeyDown)
	if selected != 1 {
		t.Errorf("Down chose row %d, want 1", selected)
	}
	tr.Key(0, ui.KeyEnd)
	if selected != len(listNames)-1 {
		t.Errorf("End chose row %d, want %d", selected, len(listNames)-1)
	}
	tr.Key(0, ui.KeyHome)
	if selected != 0 {
		t.Errorf("Home chose row %d, want 0", selected)
	}
}

// A tall row grows past the minimum height instead of clipping its content.
func TestListViewTallRowGrows(t *testing.T) {
	tr := listView(nil, len(listNames), ListViewProps{}, func(r ui.ListRow) {
		ui.Text(r.Context, listNames[r.Index])
		ui.Text(r.Context, "second line")
	})
	tr.Frame()

	first, _ := tr.Find("Alpha")
	next, _ := tr.Find("Beta")
	if next.Y-first.Y <= InlineHeight {
		t.Errorf("a two-line row is %v high, want more than %v", next.Y-first.Y, InlineHeight)
	}
}

// A nil state, a nil row and a negative count draw without panicking.
func TestListViewEmpty(t *testing.T) {
	tr := ui.NewTester(func() {
		ListView(nil, ListViewProps{Count: -3}, nil)
	}, 200, 100)
	tr.Frame()
}
