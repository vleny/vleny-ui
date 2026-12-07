package vlenyui

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

// gridLabel names an item the grid tests show.
func gridLabel(i int) string { return fmt.Sprintf("Item %d", i) }

// TODO(mygo 1.0): ui.GridState is gone: GridView takes items, a key and a cell function; a grid of elements is a Box with s.Columns(…)
// gridTester frames a grid of n items in 448 by 400 DIPs: with MinWidth 100
// and the theme's 8 gap, four columns fit.
func gridTester(s *ui.GridState, n int, p GridViewProps) *ui.Tester {
	p.Count = n
	return ui.NewTester(func() {
		GridView(s, p, func(i int) {
			ui.Text(gridLabel(i))
		})
	}, 448, 400)
}

// A click on a cell chooses it through the caller's state, and assistive
// technology reports the cell chosen in a grid named by the props.
func TestGridViewClickChoosesCell(t *testing.T) {
	selected := -1
	// TODO(mygo 1.0): ui.GridState is gone: GridView takes items, a key and a cell function; a grid of elements is a Box with s.Columns(…)
	s := ui.GridState{Selected: &selected, Label: gridLabel}
	tr := gridTester(&s, 10, GridViewProps{MinWidth: 100, Height: 80, Label: "Grid"})
	tr.Frame()

	if _, ok := tr.AccessByRole(ui.RoleList, "Grid"); !ok {
		t.Fatal("the grid is not named for assistive technology")
	}
	if err := tr.Click("Item 1"); err != nil {
		t.Fatal(err)
	}
	if selected != 1 {
		t.Fatalf("clicking Item 1 chose %d, want 1", selected)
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
	selected := -1
	// TODO(mygo 1.0): ui.GridState is gone: GridView takes items, a key and a cell function; a grid of elements is a Box with s.Columns(…)
	s := ui.GridState{Selected: &selected, Label: gridLabel}
	tr := gridTester(&s, 10, GridViewProps{MinWidth: 100, Height: 80})
	tr.Frame()

	if err := tr.Click("Item 1"); err != nil {
		t.Fatal(err)
	}
	tr.Key(0, ui.KeyRight)
	if selected != 2 {
		t.Fatalf("Right chose %d, want 2", selected)
	}
	tr.Key(0, ui.KeyDown)
	if selected != 6 {
		t.Fatalf("Down chose %d, want 6", selected)
	}
	tr.Key(0, ui.KeyUp)
	if selected != 2 {
		t.Fatalf("Up chose %d, want 2", selected)
	}
}

// Every cell takes the height the props give, or the kit's default when they
// give none.
func TestGridViewItemHeight(t *testing.T) {
	selected := -1
	// TODO(mygo 1.0): ui.GridState is gone: GridView takes items, a key and a cell function; a grid of elements is a Box with s.Columns(…)
	s := ui.GridState{Selected: &selected, Label: gridLabel}
	tr := gridTester(&s, 8, GridViewProps{MinWidth: 100, Height: 80})
	tr.Frame()

	cell, ok := tr.AccessByRole(ui.RoleListItem, "Item 0")
	if !ok {
		t.Fatal("no grid item named Item 0")
	}
	if cell.Bounds.H != 80 {
		t.Errorf("the item is %v high, want the given 80", cell.Bounds.H)
	}

	selected = -1
	s = ui.GridState{Selected: &selected, Label: gridLabel}
	tr = gridTester(&s, 8, GridViewProps{MinWidth: 100})
	tr.Frame()
	cell, ok = tr.AccessByRole(ui.RoleListItem, "Item 0")
	if !ok {
		t.Fatal("no grid item named Item 0")
	}
	if cell.Bounds.H != gridItemHeight {
		t.Errorf("the item is %v high, want the default %v", cell.Bounds.H, gridItemHeight)
	}
}

// A zero-value grid builds with no items and no state, and a nil item builds
// the cells empty.
func TestGridViewEmpty(t *testing.T) {
	tr := ui.NewTester(func() {
		GridView(nil, GridViewProps{}, nil)
	}, 300, 200)
	tr.Frame()
	for _, a := range tr.AccessAll() {
		if a.Role == ui.RoleListItem {
			t.Fatalf("an empty grid shows an item at %v", a.Bounds)
		}
	}

	selected := -1
	// TODO(mygo 1.0): ui.GridState is gone: GridView takes items, a key and a cell function; a grid of elements is a Box with s.Columns(…)
	s := ui.GridState{Selected: &selected, Label: gridLabel}
	tr = ui.NewTester(func() {
		GridView(&s, GridViewProps{Count: 3}, nil)
	}, 300, 200)
	tr.Frame()
	if _, ok := tr.AccessByRole(ui.RoleListItem, "Item 0"); !ok {
		t.Error("a nil item draws no cells")
	}
}

// A nil state uses the grid's own: the items still show, though the caller
// keeps no pointer for a choice.
func TestGridViewNilState(t *testing.T) {
	tr := ui.NewTester(func() {
		GridView(nil, GridViewProps{Count: 2, Label: "Own state"}, func(i int) {
			ui.Text(gridLabel(i))
		})
	}, 300, 200)
	tr.Frame()

	if _, ok := tr.Find("Item 0"); !ok {
		t.Fatal("a grid without caller state shows no items")
	}
	if _, ok := tr.AccessByRole(ui.RoleList, "Own state"); !ok {
		t.Error("a grid without caller state is not named")
	}
}
