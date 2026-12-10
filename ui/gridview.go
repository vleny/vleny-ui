package vlenyui

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// GridViewProps is a grid's column and row geometry, name and state. The zero
// value draws an empty grid at the kit's default cell size.
type GridViewProps struct {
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

// GridView shows items in a virtualized grid: only the items in view and a
// few beyond are built, so a grid of a million items costs what a grid of ten
// does. MyGo owns the columns, the virtualization, the scrolling, the keyboard
// (the arrows in two dimensions, Home, End and the first letters), the click
// and the double-click, the reorder drag and the cell look. The kit fixes the
// name, the geometry defaults and the disabled state.
//
// The caller shows and keys the items and owns the choice: chain Select or
// SelectMany on the returned grid with a signal or a set. cell builds one
// item's content; read r.Index() and r.Selected() inside a binding so they
// follow the cell. A nil cell draws empty cells. The grid grows to fill its
// parent and needs a parent that gives it height.
func GridView[T any, K comparable](items []T, key func(T) K, p GridViewProps, cell func(item T, r ui.ListRow)) *ui.GridElement[T, K] {
	minW := p.MinWidth
	if minW <= 0 {
		minW = gridItemMinWidth
	}
	height := p.Height
	if height <= 0 {
		height = gridItemHeight
	}
	if cell == nil {
		cell = func(T, ui.ListRow) {}
	}
	var focused *ui.Memo[bool]
	grid := ui.GridView(items, key, func(item T, r ui.ListRow) {
		rowFocusVisual(r.Element(), focused, r.Selected, theme.RadiusSM)
		cell(item, r)
	}).CellSize(minW, height)
	focused = ui.NewMemo(func() bool { return grid.Focused() })
	ui.Effect(func() {
		focused.Get()
		grid.Repaint()
	})
	if p.Label != "" {
		grid.Label(p.Label)
	}
	if p.Disabled {
		grid.Disabled(true)
	}
	return grid
}
