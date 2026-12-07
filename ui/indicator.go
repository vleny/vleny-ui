package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// indicatorSpan returns where a chosen item sits inside its track: the offset
	// from the track's top-left corner and the item's width, both in the track's
	// coordinates. A track or item with no width or height has no span, which is
	// how a frame before layout reports that the target is not known yet.
)

func indicatorSpan(track, item ui.Rect) (x, w float32, ok bool) {
	if track.W <= 0 || track.H <= 0 || item.W <= 0 || item.H <= 0 {
		return 0, 0, false
	}
	return item.X - track.X, item.W, true
}

// pillState is what a sliding pill keeps between frames: whether its position
// and width were seeded at the first target known, so a pill starts settled
// rather than sliding in from an empty track.
type pillState struct {
	seeded bool
}

// slidePill moves a strip's pill to the item at selected and paints it in the
// strip's Draw callback, after the strip's background and before its items, so
// the chosen item's label stays on top. paint draws the pill from the strip's
// current box and the animated offset and width. It reports false on the first
// frame, before any layout box is known, which lets the caller fall back to a
// static fill on the chosen item.
func slidePill(strip ui.Element, items []ui.Element, selected int,
	paint func(pl *ui.Painter, r ui.Rect, x, w float32)) bool {
	if selected < 0 || selected >= len(items) {
		return false
	}
	x, w, ok := indicatorSpan(strip.LayoutBounds(), items[selected].LayoutBounds())
	if !ok {
		return false
	}
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	state := ui.Local(strip, "pill", func() pillState { return pillState{} })
	travel := ui.Animation{Duration: MotionNormal, Ease: EaseEnter}
	if !state.seeded {
		strip.Jump("pill-x", x)
		strip.Jump("pill-w", w)
		state.seeded = true
	}
	px := strip.AnimateTo("pill-x", x, travel)
	pw := strip.AnimateTo("pill-w", w, travel)
	strip.Draw(func(pl *ui.Painter, r ui.Rect) {
		paint(pl, r, px, pw)
	})
	return true
}

// slideChoicePill slides the shared pill of a tab strip or a segmented control
// to the chosen item. Before layout is known, the chosen item keeps the
// fallback fill for one frame, so the strip never starts with no mark.
func slideChoicePill(strip ui.Element, items []ui.Element, selected int, fallback s.Color,
	paint func(pl *ui.Painter, r ui.Rect, x, w float32)) {
	if !slidePill(strip, items, selected, paint) &&
		selected >= 0 && selected < len(items) {
		items[selected].Background(fallback)
	}
}
