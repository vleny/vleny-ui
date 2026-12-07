package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// listNames are the rows the tests below draw.
var listNames = []string{"Alpha", "Beta", "Gamma"}

// listView draws those rows with the props the test gives. A non-nil selected
// lets the user choose a row.
func listView(selected *ui.Signal[string], p ListViewProps, row func(string, ui.ListRow)) *ui.Tester {
	if row == nil {
		row = func(name string, _ ui.ListRow) {
			ui.Text(name)
		}
	}
	return ui.NewTester(func() {
		list := ListView(listNames, func(name string) string { return name }, p, row)
		if selected != nil {
			list.Select(selected)
		}
	}, 400, 400)
}

// The list carries its name for assistive technology, and its rows share the
// kit's minimum pitch.
func TestListViewLabelAndRowHeight(t *testing.T) {
	tr := listView(nil, ListViewProps{Label: "Files"}, nil)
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
	tr := listView(nil, ListViewProps{RowHeight: 40}, nil)
	tr.Frame()

	alpha, _ := tr.Find("Alpha")
	beta, _ := tr.Find("Beta")
	if !near(beta.Y-alpha.Y, 40) {
		t.Errorf("row pitch = %v, want the given 40", beta.Y-alpha.Y)
	}
}

// A click chooses the row it lands on through the caller's signal, and the
// row builder sees the choice in a binding on the next pass.
func TestListViewClickChoosesRow(t *testing.T) {
	selected := ui.NewSignal("")
	tr := listView(selected, ListViewProps{}, func(name string, r ui.ListRow) {
		ui.Text(func() string {
			if r.Selected() {
				return "chosen " + name
			}
			return name
		})
	})
	tr.Frame()

	if err := tr.Click("Beta"); err != nil {
		t.Fatal(err)
	}
	if got := selected.Get(); got != "Beta" {
		t.Fatalf("clicking Beta chose %q, want Beta", got)
	}
	tr.Frame()
	if !tr.HasText("chosen Beta") {
		t.Errorf("the row builder did not see the choice: %q", tr.Texts())
	}
}

// Once a click gives the list the focus, the arrow keys and Home and End move
// the choice.
func TestListViewKeysMoveTheChoice(t *testing.T) {
	selected := ui.NewSignal("")
	tr := listView(selected, ListViewProps{}, nil)
	tr.Frame()

	if err := tr.Click("Alpha"); err != nil {
		t.Fatal(err)
	}
	tr.Key(0, ui.KeyDown)
	if got := selected.Get(); got != "Beta" {
		t.Errorf("Down chose %q, want Beta", got)
	}
	tr.Key(0, ui.KeyEnd)
	if got := selected.Get(); got != "Gamma" {
		t.Errorf("End chose %q, want Gamma", got)
	}
	tr.Key(0, ui.KeyHome)
	if got := selected.Get(); got != "Alpha" {
		t.Errorf("Home chose %q, want Alpha", got)
	}
}

// A tall row grows past the minimum height instead of clipping its content.
func TestListViewTallRowGrows(t *testing.T) {
	tr := listView(nil, ListViewProps{}, func(name string, _ ui.ListRow) {
		ui.Text(name)
		ui.Text("second line")
	})
	tr.Frame()

	first, _ := tr.Find("Alpha")
	next, _ := tr.Find("Beta")
	if next.Y-first.Y <= InlineHeight {
		t.Errorf("a two-line row is %v high, want more than %v", next.Y-first.Y, InlineHeight)
	}
}

// A nil row and an empty list draw without panicking.
func TestListViewEmpty(t *testing.T) {
	tr := ui.NewTester(func() {
		ListView([]string(nil), func(name string) string { return name }, ListViewProps{}, nil)
	}, 200, 100)
	tr.Frame()
}
