package vlenyui

import "github.com/egoist/mygo/ui"

// ListViewProps is a list's row count, name and row pitch. The zero value
// draws an unnamed list with no rows.
type ListViewProps struct {
	// Count is the number of rows. A negative count draws none.
	Count int
	// Label names the list for assistive technology. An empty label leaves
	// it unnamed.
	Label string
	// RowHeight is the minimum height of every row in DIPs. Zero takes
	// InlineHeight. A row whose content is taller grows past it, so a
	// two-line row needs no second value.
	RowHeight float32
}

// ListView shows Count rows in a virtualized scroll list: only the rows in
// view and a few beyond are built, so a list of a million rows costs what a
// list of ten does. MyGo's List owns the scrolling, the keyboard, the
// selection, the first-letter jump and the row roles; the kit fixes the
// name, the row inset and the minimum row height.
//
// The caller owns s, as with DataTable: fill it to keep the list's place,
// its choice, its keys, its reorder callback or its multi-selection. Pass
// nil to use the list's own state, which keeps its place but leaves the
// caller no pointer for a choice. ListState is MyGo's, not the kit's,
// because every one of those choices is the caller's.
//
// row builds one row. Its Index and Context name the row, and its
// Selected, Hovered and Pressed report the row's state without taking the
// click from the row; build the content with row.Context, so a click on
// it still chooses the row. A nil row draws empty rows.
//
// Every row takes the select option's inset and the minimum height, so a
// list, a popup and a tree share one rhythm. The list grows to fill its
// parent and needs a parent that gives it height; inside a content-sized
// parent it is as tall as its rows.
func ListView(c *ui.Context, s *ui.ListState, p ListViewProps, row func(ui.ListRow)) ui.Element {
	count := max(p.Count, 0)
	height := p.RowHeight
	if height <= 0 {
		height = InlineHeight
	}
	if row == nil {
		row = func(ui.ListRow) {}
	}
	list := withLabel(ui.List(c, s, count).Grow(1).FillWidth(), p.Label)
	list.Rows(func(r ui.ListRow) {
		ui.Box(r.Context).FillWidth().MinHeight(height).
			PaddingY(SelectItemPadY).PaddingX(SelectItemPadX).
			Justify(ui.Center).
			Children(func() { row(r) })
	})
	return list
}
