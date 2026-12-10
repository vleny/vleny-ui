package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// ListViewProps is a list's name and row pitch. The zero value draws an
// unnamed list at the kit's inline height.
type ListViewProps struct {
	// Label names the list for assistive technology. An empty label leaves
	// it unnamed.
	Label string
	// RowHeight is the minimum height of every row in DIPs. Zero takes
	// InlineHeight. A row whose content is taller grows past it, so a
	// two-line row needs no second value.
	RowHeight float32
}

// ListView shows items in a virtualized scroll list: only the rows in view
// and a few beyond are built, so a list of a million items costs what a list
// of ten does. MyGo's List owns the scrolling, the keyboard, the selection,
// the first-letter jump and the row roles; the kit fixes the name, the row
// inset and the minimum row height.
//
// The caller shows and keys the items and owns the choice: chain Select or
// SelectMany on the returned list with a signal or a set. key must give every
// item a stable, unique key. row builds one row; read r.Index() and
// r.Selected() inside a binding so they follow the row. A nil row draws empty
// rows.
//
// Every row takes the select option's inset and the minimum height, so a
// list, a popup and a tree share one rhythm. The list grows to fill its
// parent and needs a parent that gives it height; inside a content-sized
// parent it is as tall as its rows.
func ListView[T any, K comparable](items []T, key func(T) K, p ListViewProps, row func(item T, r ui.ListRow)) *ui.ListElement[T, K] {
	height := p.RowHeight
	if height <= 0 {
		height = InlineHeight
	}
	if row == nil {
		row = func(T, ui.ListRow) {}
	}
	var focused *ui.Memo[bool]
	list := ui.List(items, key, func(item T, r ui.ListRow) {
		rowFocusVisual(r.Element(), focused, r.Selected, theme.RadiusSM)
		ui.Box().Style(
			s.Width(s.Fill),
			s.MinHeight(height),
			s.Padding(SelectItemPadY, SelectItemPadX, SelectItemPadY, SelectItemPadX),
			s.Justify(s.Center),
		).Children(func() { row(item, r) })
	}).Style(s.Grow(1), s.Width(s.Fill))
	focused = ui.NewMemo(func() bool { return list.Focused() })
	ui.Effect(func() {
		focused.Get()
		list.Repaint()
	})
	if p.Label != "" {
		list.Label(p.Label)
	}
	return list
}
