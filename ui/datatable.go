package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// DataTableProps is a data table's columns, name and kit choices. The zero
// value draws a table with no columns.
type DataTableProps struct {
	// Columns are the table's columns, as MyGo's Table takes them: titles,
	// widths, alignment and the sortable, fixed and row-header flags. MyGo
	// owns resizing, moving and the sort clicks.
	Columns []ui.TableColumn
	// Label names the table for assistive technology. An empty label leaves
	// it unnamed.
	Label string
	// RowHeight is every row's height in DIPs. Zero takes InlineHeight.
	RowHeight float32
}

// DataTable is the kit's data table: MyGo's Table with the kit's row height,
// surface and name. It builds only the rows in view, so a long set scrolls
// without building all its rows; the user resizes and moves columns, sorts by
// a sortable header and chooses rows through the returned table, as MyGo's
// Table does.
//
// The caller shows and keys the items and owns the choice, the sort and the
// column layout: chain Select, Sort or Columns on the returned table with a
// signal. cell draws one cell and may build any element, such as a Text, an
// Input or a Button, so a table edits in place; DataText is the kit's one-line
// text cell. A nil cell draws empty cells. A finger panning the table clears
// the focus and dismisses the software keyboard.
func DataTable[T any, K comparable](items []T, key func(T) K, p DataTableProps, cell func(item T, col int)) *ui.TableElement[T, K] {
	if cell == nil {
		cell = func(T, int) {}
	}
	height := p.RowHeight
	if height <= 0 {
		height = InlineHeight
	}
	table := ui.Table(items, key, p.Columns, cell).
		Style(s.Grow(1), s.Width(s.Fill)).
		RowHeight(height)
	table.KeyboardDismiss()
	if p.Label != "" {
		table.Label(p.Label)
	}
	return table
}

// DataText is a cell's text: the kit's body step, one line, ellipsized when
// the column is narrower than the text.
func DataText(text string) ui.Element {
	return ui.Text(text).Style(
		s.FontSize(theme.FontSize),
		s.SingleLine(true),
	)
}
