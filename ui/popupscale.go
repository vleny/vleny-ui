package vlenyui

import (
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// canvasPopupScale remembers the viewport scale of the node whose inline
// controls are being built. A popup is a layer of its own, so MyGo places and
// sizes it in window units and it does not inherit the scale of the element it
// opens from; the kit's controls read this when they are built so that a
// panel opened inside a zoomed canvas grows and shrinks with the node.
//
// The value is kept per window: windows build on their own goroutines, and a
// scale set for one must not reach a control built in another.
var canvasPopupScale sync.Map // *ui.Context -> float32

// withCanvasPopupScale runs fn with the popups its controls open scaled by
// zoom, putting back the scale that was in force before.
func withCanvasPopupScale(c *ui.Context, zoom float64, fn func()) {
	if c == nil || zoom <= 0 || zoom == 1 {
		fn()
		return
	}
	k := float32(zoom)
	prev, had := canvasPopupScale.Swap(c, k)
	defer func() {
		if had {
			canvasPopupScale.Store(c, prev)
		} else {
			canvasPopupScale.Delete(c)
		}
	}()
	fn()
}

// popupScale returns the scale a popup panel takes in the window c: the
// viewport scale of the node widget building around it, or 1 outside one.
func popupScale(c *ui.Context) float32 {
	if v, ok := canvasPopupScale.Load(c); ok {
		return v.(float32)
	}
	return 1
}

// scalePopup scales panel, a popup layer's panel, by k around its top-left
// corner. The layer places the panel by its unscaled box, so the corner that
// faces the anchor stays where the anchor put it while the panel grows with
// the element it serves.
func scalePopup(panel ui.Element, k float32) {
	if k != 1 {
		panel.Style(s.Scale(k), s.Origin(0, 0))
	}
}
