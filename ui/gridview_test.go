package vlenyui

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

// gridLabel names an item the grid tests show.
func gridLabel(i int) string { return fmt.Sprintf("Item %d", i) }

// gridTester frames a grid of n items in 448 by 400 DIPs: with MinWidth 100
// and the theme's 8 gap, four columns fit. A non-nil selected lets the user
// choose a cell.
func gridTester(selected *ui.Signal[string], n int, p GridViewProps) *ui.Tester {
	items := make([]string, n)
	for i := range items {
		items[i] = gridLabel(i)
	}
	return ui.NewTester(func() {
		grid := GridView(items, func(v string) string { return v }, p, func(v string, _ ui.ListRow) {
			ui.Text(v)
		})
		if selected != nil {
			grid.Select(selected)
		}
	}, 448, 400)
}

// A click on a cell chooses it through the caller's signal, and assistive
// technology reports the cell chosen in a grid named by the props.
func TestGridViewClickChoosesCell(t *testing.T) {
	selected := ui.NewSignal("")
	tr := gridTester(selected, 10, GridViewProps{MinWidth: 100, Height: 80, Label: "Grid"})
	tr.Frame()

	if _, ok := tr.AccessByRole(ui.RoleList, "Grid"); !ok {
		t.Fatal("the grid is not named for assistive technology")
	}
	if err := tr.Click("Item 1"); err != nil {
		t.Fatal(err)
	}
	if got := selected.Get(); got != "Item 1" {
		t.Fatalf("clicking Item 1 chose %q, want Item 1", got)
	}
	cell, ok := tr.AccessByRole(ui.RoleListItem, "Item 1")
	if !ok {
		t.Fatal("no grid item named Item 1")
	}
	if !cell.Selected {
		t.Error("the chosen item does not report Selected")
	}
}

// Once a click gives the grid the focus, Right moves the choice one along its
// row and Down moves it a whole row: four columns wide, Down from Item 2 lands
// on Item 6.
func TestGridViewKeysMoveInTwoDimensions(t *testing.T) {
	selected := ui.NewSignal("")
	tr := gridTester(selected, 10, GridViewProps{MinWidth: 100, Height: 80})
	tr.Frame()

	if err := tr.Click("Item 1"); err != nil {
		t.Fatal(err)
	}
	tr.Key(0, ui.KeyRight)
	if got := selected.Get(); got != "Item 2" {
		t.Fatalf("Right chose %q, want Item 2", got)
	}
	tr.Key(0, ui.KeyDown)
	if got := selected.Get(); got != "Item 6" {
		t.Fatalf("Down chose %q, want Item 6", got)
	}
	tr.Key(0, ui.KeyUp)
	if got := selected.Get(); got != "Item 2" {
		t.Fatalf("Up chose %q, want Item 2", got)
	}
}

// Every cell takes the height the props give, or the kit's default when they
// give none.
func TestGridViewItemHeight(t *testing.T) {
	selected := ui.NewSignal("")
	tr := gridTester(selected, 8, GridViewProps{MinWidth: 100, Height: 80})
	tr.Frame()

	cell, ok := tr.AccessByRole(ui.RoleListItem, "Item 0")
	if !ok {
		t.Fatal("no grid item named Item 0")
	}
	if cell.Bounds.H != 80 {
		t.Errorf("the item is %v high, want the given 80", cell.Bounds.H)
	}

	tr = gridTester(ui.NewSignal(""), 8, GridViewProps{MinWidth: 100})
	tr.Frame()
	cell, ok = tr.AccessByRole(ui.RoleListItem, "Item 0")
	if !ok {
		t.Fatal("no grid item named Item 0")
	}
	if cell.Bounds.H != gridItemHeight {
		t.Errorf("the item is %v high, want the default %v", cell.Bounds.H, gridItemHeight)
	}
}

// A zero-value grid builds with no items and no state, and a nil cell builds
// the cells empty.
func TestGridViewEmpty(t *testing.T) {
	tr := ui.NewTester(func() {
		GridView([]string(nil), func(v string) string { return v }, GridViewProps{}, nil)
	}, 300, 200)
	tr.Frame()
	for _, a := range tr.AccessAll() {
		if a.Role == ui.RoleListItem {
			t.Fatalf("an empty grid shows an item at %v", a.Bounds)
		}
	}

	items := []string{"a", "b", "c"}
	tr = ui.NewTester(func() {
		GridView(items, func(v string) string { return v }, GridViewProps{}, nil)
	}, 300, 200)
	tr.Frame()
	// A nil cell still lays out one cell per item; it just draws nothing.
	cells := 0
	for _, a := range tr.AccessAll() {
		if a.Role != ui.RoleListItem {
			continue
		}
		cells++
		if a.Name != "" {
			t.Errorf("an empty cell is named %q, want no name", a.Name)
		}
	}
	if cells != len(items) {
		t.Errorf("the nil-cell grid shows %d cells, want %d", cells, len(items))
	}
	if texts := tr.Texts(); len(texts) != 0 {
		t.Errorf("the nil-cell grid shows %q, want nothing", texts)
	}
}

// A grid without a select signal shows its items, though the caller keeps no
// pointer for a choice.
func TestGridViewNoSelection(t *testing.T) {
	items := []string{gridLabel(0), gridLabel(1)}
	tr := ui.NewTester(func() {
		GridView(items, func(v string) string { return v }, GridViewProps{Label: "Own state"}, func(v string, _ ui.ListRow) {
			ui.Text(v)
		})
	}, 300, 200)
	tr.Frame()

	if _, ok := tr.Find("Item 0"); !ok {
		t.Fatal("a grid without a select signal shows no items")
	}
	if _, ok := tr.AccessByRole(ui.RoleList, "Own state"); !ok {
		t.Error("a grid without a select signal is not named")
	}
}
