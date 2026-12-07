package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// dataRow is one row the table tests show.
type dataRow struct {
	Name, Kind string
}

// dataRows is the three-row table the tests below draw.
func dataRows() []dataRow {
	return []dataRow{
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

// dataCell draws a row's value by column.
func dataCell(row dataRow, col int) {
	switch col {
	case 0:
		DataText(row.Name)
	case 1:
		DataText(row.Kind)
	}
}

// The kit's row height sets one pitch for every row, and the table keeps the
// caller's name.
func TestDataTableRowsAndHeight(t *testing.T) {
	selected := ui.NewSignal("")
	tr := ui.NewTester(func() {
		DataTable(dataRows(), func(r dataRow) string { return r.Name }, DataTableProps{
			Columns: dataColumns(), Label: "Files",
		}, dataCell).Select(selected)
	}, 500, 300)
	tr.Frame()

	if _, ok := tr.AccessByRole(ui.RoleTable, "Files"); !ok {
		t.Fatal("the table is not named for assistive technology")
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
	tr := ui.NewTester(func() {
		DataTable(dataRows()[:2], func(r dataRow) string { return r.Name }, DataTableProps{
			Columns: dataColumns(), RowHeight: 40,
		}, dataCell)
	}, 500, 300)
	tr.Frame()

	alpha, _ := tr.Find("Alpha")
	beta, _ := tr.Find("Beta")
	if !near(beta.Y-alpha.Y, 40) {
		t.Errorf("row pitch = %v, want the given 40", beta.Y-alpha.Y)
	}
}

// A click chooses the row it lands on through the caller's signal.
func TestDataTableClickChoosesRow(t *testing.T) {
	selected := ui.NewSignal("")
	tr := ui.NewTester(func() {
		DataTable(dataRows(), func(r dataRow) string { return r.Name }, DataTableProps{Columns: dataColumns()}, dataCell).Select(selected)
	}, 500, 300)
	tr.Frame()

	if err := tr.Click("Beta"); err != nil {
		t.Fatal(err)
	}
	if got := selected.Get(); got != "Beta" {
		t.Errorf("clicking Beta chose %q, want Beta", got)
	}
}

// A click on a sortable header writes the sort into the caller's signal, and a
// second click reverses it.
func TestDataTableSortsByHeader(t *testing.T) {
	order := ui.NewSignal(ui.SortOrder{})
	columns := []ui.TableColumn{
		{Title: "Name", Width: 200, Sortable: true},
		{Title: "Kind", Width: 120},
	}
	tr := ui.NewTester(func() {
		DataTable(dataRows(), func(r dataRow) string { return r.Name }, DataTableProps{Columns: columns}, dataCell).Sort(order)
	}, 500, 300)
	tr.Frame()

	if err := tr.Click("Name"); err != nil {
		t.Fatal(err)
	}
	if got := order.Get(); got.Column != "Name" || got.Descending {
		t.Fatalf("first click sorted by %+v, want Name ascending", got)
	}
	if err := tr.Click("Name"); err != nil {
		t.Fatal(err)
	}
	if got := order.Get(); !got.Descending {
		t.Errorf("second click left %+v, want Name descending", got)
	}
}

// A cell may hold a control: the table builds it and leaves its clicks to it.
func TestDataTableCellHoldsAControl(t *testing.T) {
	pressed := ui.NewSignal(false)
	columns := []ui.TableColumn{{Title: "Action", Width: 120}}
	tr := ui.NewTester(func() {
		DataTable([]dataRow{{Name: "Edit"}}, func(r dataRow) string { return r.Name }, DataTableProps{Columns: columns}, func(dataRow, int) {
			Button("Edit", ButtonProps{}).OnClick(func() {
				pressed.Set(true)
			})
		})
	}, 300, 200)
	tr.Frame()

	if err := tr.Click("Edit"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if !pressed.Get() {
		t.Error("the button in the cell did not take the click")
	}
}

// A nil cell and a zero table draw without panicking.
func TestDataTableEmpty(t *testing.T) {
	tr := ui.NewTester(func() {
		DataTable([]dataRow(nil), func(r dataRow) string { return r.Name }, DataTableProps{}, nil)
	}, 200, 100)
	tr.Frame()
}
