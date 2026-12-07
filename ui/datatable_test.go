package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// dataRows is the three-row table the tests below draw.
func dataRows() [][]string {
	return [][]string{
		{"Alpha", "Doc"},
		{"Beta", "Image"},
		{"Gamma", "Doc"},
	}
}

func dataColumns() []ui.TableColumn {
	return []ui.TableColumn{
		{Title: "Name", Width: 200},
		{Title: "Kind", Width: 120},
	}
}

// The kit's row height sets one pitch for every row, and the table keeps the
// caller's name.
func TestDataTableRowsAndHeight(t *testing.T) {
	selected := -1
	// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
	state := ui.ListState{Selected: &selected}
	tr := ui.NewTester(func() {
		DataTable(&state, DataTableProps{
			Columns: dataColumns(), Rows: 3, Label: "Files",
		}, func(row, col int) {
			DataText(dataRows()[row][col])
		})
	}, 500, 300)
	tr.Frame()

	if _, ok := tr.AccessByRole(ui.RoleTable, "Files"); !ok {
		t.Fatal("the table is not named for assistive technology")
	}
	if state.RowHeight != InlineHeight {
		t.Errorf("row height = %v, want the kit's %v", state.RowHeight, InlineHeight)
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

// A given row height overrides the kit's default.
func TestDataTableGivenRowHeight(t *testing.T) {
	// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
	state := ui.ListState{}
	tr := ui.NewTester(func() {
		DataTable(&state, DataTableProps{
			Columns: dataColumns(), Rows: 2, RowHeight: 40,
		}, func(row, col int) {
			DataText(dataRows()[row][col])
		})
	}, 500, 300)
	tr.Frame()

	alpha, _ := tr.Find("Alpha")
	beta, _ := tr.Find("Beta")
	if !near(beta.Y-alpha.Y, 40) {
		t.Errorf("row pitch = %v, want the given 40", beta.Y-alpha.Y)
	}
}

// A click chooses the row it lands on through the caller's state.
func TestDataTableClickChoosesRow(t *testing.T) {
	selected := 0
	// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
	state := ui.ListState{Selected: &selected}
	tr := ui.NewTester(func() {
		DataTable(&state, DataTableProps{Columns: dataColumns(), Rows: 3}, func(row, col int) {
			DataText(dataRows()[row][col])
		})
	}, 500, 300)
	tr.Frame()

	if err := tr.Click("Beta"); err != nil {
		t.Fatal(err)
	}
	if selected != 1 {
		t.Errorf("clicking Beta chose row %d, want 1", selected)
	}
}

// A click on a sortable header writes the sort into the caller's state, and a
// second click reverses it.
func TestDataTableSortsByHeader(t *testing.T) {
	order := ui.SortOrder{}
	// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
	state := ui.ListState{Sort: &order}
	columns := []ui.TableColumn{
		{Title: "Name", Width: 200, Sortable: true},
		{Title: "Kind", Width: 120},
	}
	tr := ui.NewTester(func() {
		DataTable(&state, DataTableProps{Columns: columns, Rows: 3}, func(row, col int) {
			DataText(dataRows()[row][col])
		})
	}, 500, 300)
	tr.Frame()

	if err := tr.Click("Name"); err != nil {
		t.Fatal(err)
	}
	if order.Column != "Name" || order.Descending {
		t.Fatalf("first click sorted by %+v, want Name ascending", order)
	}
	if err := tr.Click("Name"); err != nil {
		t.Fatal(err)
	}
	if !order.Descending {
		t.Errorf("second click left %+v, want Name descending", order)
	}
}

// A cell may hold a control: the table builds it and leaves its clicks to it.
func TestDataTableCellHoldsAControl(t *testing.T) {
	pressed := false
	columns := []ui.TableColumn{{Title: "Action", Width: 120}}
	tr := ui.NewTester(func() {
		DataTable(nil, DataTableProps{Columns: columns, Rows: 1}, func(row, col int) {
			// TODO(mygo 1.0): this handler changes pressed, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			Button("Edit", ButtonProps{}).OnClick(func() {
				pressed = true
			})
		})
	}, 300, 200)
	tr.Frame()

	if err := tr.Click("Edit"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if !pressed {
		t.Error("the button in the cell did not take the click")
	}
}

// A nil cell and a zero table draw without panicking.
func TestDataTableEmpty(t *testing.T) {
	tr := ui.NewTester(func() {
		DataTable(nil, DataTableProps{}, nil)
	}, 200, 100)
	tr.Frame()
}
