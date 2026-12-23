package vlenyui

import (
	"github.com/egoist/mygo/ui"
)

// SplitPaneProps is a split's orientation, unit, reset, collapse and limits.
// The zero value is a horizontal split whose size is in DIPs, with no reset,
// no collapse and no dynamic limits.
type SplitPaneProps struct {
	// Vertical stacks the first pane above the second.
	Vertical bool
	// Percent reads the size as the first pane's percentage of the room, from
	// 0 to 100, so both panes grow and shrink in proportion. Zero reads it
	// as DIPs.
	Percent bool
	// Reset puts the first pane back at this size on a double click of the
	// divider, in the split's own unit. Zero leaves the divider's double
	// click without a reset.
	Reset float32
	// Collapsed hides the first pane and the divider while true, letting the
	// second pane take all the room; the size stays for when it shows again.
	// A nil signal leaves the split expanded.
	Collapsed *ui.Signal[bool]
	// LimitsFunc gives the panes limits that depend on room, the DIPs the
	// panes and the divider share along the split, as it is laid out. A nil
	// function sets no dynamic limits.
	LimitsFunc func(room float32) ui.SplitLimits
	// Handle sets how thick the divider's drag handle is, in DIPs: the band
	// the pointer drags it by, centered on the divider, over either pane. Zero
	// keeps MyGo's default: 6 DIPs, or the Gap when that is thicker. The panes
	// keep their room.
	Handle float32
}

// SplitPane lays first and second side by side, or one above the other when
// Vertical, with a divider the user drags or moves with the arrows. size is
// the first pane's width (or height), in DIPs or percent; the base keeps the
// divider at least 10 DIPs from either pane and remembers a size the window is
// too small to show.
//
// MyGo owns the drag, the keys, the focus, the divider's accessible role and
// range, the collapse and the limits, and the theme colors; the kit only
// chooses the orientation and unit and applies Reset, Collapsed, LimitsFunc
// and Handle. A nil size signal is a programming error and panics; a nil pane
// draws nothing.
//
// Known limitation: the divider's accessible name is MyGo's localized word for
// a divider, since the base builds the divider itself and exposes no handle to
// name it. A caller that needs its own word would have to compose the split
// from its parts.
//
// It returns MyGo's split element, so the caller can reach its methods.
func SplitPane(size *ui.Signal[float32], p SplitPaneProps, first, second func()) *ui.SplitElement {
	if size == nil {
		panic("vlenyui: SplitPane: nil size")
	}
	if first == nil {
		first = func() {}
	}
	if second == nil {
		second = func() {}
	}
	var sp *ui.SplitElement
	switch {
	case p.Vertical && p.Percent:
		sp = ui.SplitVerticalPercent(size, first, second)
	case p.Vertical:
		sp = ui.SplitVertical(size, first, second)
	case p.Percent:
		sp = ui.SplitPercent(size, first, second)
	default:
		sp = ui.Split(size, first, second)
	}
	if p.Reset > 0 {
		sp.Reset(p.Reset)
	}
	if p.Collapsed != nil {
		sp.Collapsed(p.Collapsed)
	}
	if p.LimitsFunc != nil {
		sp.LimitsFunc(p.LimitsFunc)
	}
	if p.Handle > 0 {
		sp.Handle(p.Handle)
	}
	return sp
}
