package uikit

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// DataTableProps is a data table's columns, row count and kit choices. The
// zero value draws a table with no columns and no rows.
type DataTableProps struct {
	// Columns are the table's columns, as MyGo's Table takes them: titles,
	// widths, alignment and the sortable, fixed and row-header flags. MyGo
	// owns resizing, moving and the sort clicks.
	Columns []ui.TableColumn
	// Rows is the number of rows. A negative count draws none.
	Rows int
	// Label names the table for assistive technology. An empty label leaves
	// it unnamed.
	Label string
	// RowHeight is every row's height in DIPs. Zero takes InlineHeight.
	RowHeight float32
}

// DataTable is the kit's data table: MyGo's Table with the kit's row height,
// surface and name. It builds only the rows in view, so a long set scrolls
// without building all its rows; the user resizes and moves columns, sorts by
// a sortable header and chooses rows through s, as MyGo's Table does.
//
// cell draws one cell and may build any element, such as a Text, an Input or a
// Button, so a table edits in place; DataText is the kit's one-line text cell.
// A nil cell draws empty cells. A nil s leaves MyGo's own list state and
// content-high rows: pass a state to keep a choice, a sort or the kit's row
// height. The wrapper sets s.RowHeight, since MyGo reads it from there.
func DataTable(c *ui.Context, s *ui.ListState, p DataTableProps, cell func(row, col int)) ui.Element {
	if cell == nil {
		cell = func(int, int) {}
	}
	rows := max(p.Rows, 0)
	if s != nil {
		switch {
		case p.RowHeight > 0:
			s.RowHeight = p.RowHeight
		case s.RowHeight <= 0:
			s.RowHeight = InlineHeight
		}
	}
	table := ui.Table(c, s, p.Columns, rows, cell).Grow(1).FillWidth()
	if p.Label != "" {
		table.Label(p.Label)
	}
	return table
}

// DataText is a cell's text: the kit's body step, one line, ellipsized when
// the column is narrower than the text.
func DataText(c *ui.Context, text string) ui.Element {
	return ui.Text(c, text).FontSize(theme.Of(c).FontSize).SingleLine()
}
