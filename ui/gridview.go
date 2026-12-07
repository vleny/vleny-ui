package vlenyui

import "github.com/egoist/mygo/ui"

// GridViewProps is a grid's item count, column and row geometry, name and
// state. The zero value draws an empty grid.
type GridViewProps struct {
	// Count is the number of items. A negative count draws none.
	Count int
	// MinWidth is the narrowest an item may be, in DIPs: the grid takes as
	// many columns as fit items that wide. Zero takes gridItemMinWidth.
	MinWidth float32
	// Height is the height of every item in DIPs. Zero takes gridItemHeight.
	Height float32
	// Label names the grid for assistive technology. An empty label leaves it
	// unnamed.
	Label string
	// Disabled blocks the pointer and the keys.
	Disabled bool
}

// TODO(mygo 1.0): ui.GridState is gone: GridView takes items, a key and a cell function; a grid of elements is a Box with s.Columns(…)
// GridView shows Count items in a virtualized grid: only the items in view and
// a few beyond are built, so a grid of a million items costs what a grid of ten
// does. MyGo owns the columns, the virtualization, the scrolling, the keyboard
// (the arrows in two dimensions, Home, End and the first letters), the click
// and the double-click, the reorder drag and the cell look. The cell has no
// handle, so the kit fixes the name, the geometry defaults and the disabled
// state; the chosen cell's look is MyGo's, reading the kit's compiled theme:
// an accent tint with a 2 DIP accent border while the grid has the focus, a
// neutral fill and border without it.
//
// The caller owns s, as with ListView: fill it to keep the grid's place, its
// choice, its keys, its reorder callback or its multi-selection. Pass nil to
// use the grid's own state, which keeps its place but leaves the caller no
// pointer for a choice. GridState is MyGo's, not the kit's, because every one
// of those choices is the caller's.
//
// item builds one item's content. A nil item draws empty cells. The grid grows
// to fill its parent and needs a parent that gives it height.
func GridView(s *ui.GridState, p GridViewProps, item func(i int)) ui.Element {
	count := max(p.Count, 0)
	minW := p.MinWidth
	if minW <= 0 {
		minW = gridItemMinWidth
	}
	height := p.Height
	if height <= 0 {
		height = gridItemHeight
	}
	if item == nil {
		item = func(int) {}
	}
	grid := withLabel(ui.GridView(s, count, minW, height, item), p.Label)
	return grid.Disabled(p.Disabled)
}
