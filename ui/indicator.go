package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// indicatorSpan returns where a chosen item sits inside its track: the offset
// from the track's top-left corner and the item's width, both in the track's
// coordinates. A track or item with no width or height has no span, which is
// how a frame before layout reports that the target is not known yet.
func indicatorSpan(track, item ui.Rect) (x, w float32, ok bool) {
	if track.W <= 0 || track.H <= 0 || item.W <= 0 || item.H <= 0 {
		return 0, 0, false
	}
	return item.X - track.X, item.W, true
}

// pillSpan is where an animated pill heads: the offset and width of the
// chosen item, or ok false before layout knows it.
type pillSpan struct {
	x, w float32
	ok   bool
}

// slidePill moves a strip's pill to the item named by selected and paints it
// in the strip's Draw callback, after the strip's background and before its
// items, so the chosen item's label stays on top. selected reports the chosen
// index, usually a signal's Get, so the pill follows the choice; paint draws
// the pill from the strip's current box and the animated offset and width.
//
// The pill is seeded at the first measured span, so it starts settled rather
// than sliding in from an empty track, and follows later changes of the choice
// or the layout with the kit's travel. It reports false only when selected is
// nil.
func slidePill(strip ui.Element, items []ui.Element, selected func() int,
	paint func(pl *ui.Painter, r ui.Rect, x, w float32)) bool {
	if selected == nil {
		return false
	}
	travel := ui.Animation{Duration: MotionNormal, Ease: EaseEnter}
	px := ui.NewAnimated(0, travel)
	pw := ui.NewAnimated(0, travel)
	strip.Draw(func(pl *ui.Painter, r ui.Rect) {
		paint(pl, r, px.Peek(), pw.Peek())
	})
	// The strip and its items tell their sizes after a layout that moved them,
	// which is when the pill heads for its new place; the choice is read as a
	// binding too, so a new selection moves it.
	stripSize := strip.Size()
	sizes := make([]ui.Reader[ui.Size], len(items))
	for i, it := range items {
		sizes[i] = it.Size()
	}
	seeded := false
	ui.Watch(func() pillSpan {
		stripSize.Get()
		for _, size := range sizes {
			size.Get()
		}
		i := selected()
		if i < 0 || i >= len(items) {
			return pillSpan{}
		}
		x, w, ok := indicatorSpan(strip.LayoutBounds(), items[i].LayoutBounds())
		return pillSpan{x: x, w: w, ok: ok}
	}, func(span, _ pillSpan) {
		if !span.ok {
			return
		}
		if !seeded {
			seeded = true
			px.Jump(span.x)
			pw.Jump(span.w)
			return
		}
		px.Animate(span.x, travel)
		pw.Animate(span.w, travel)
	})
	return true
}

// slideChoicePill slides the shared pill of a tab strip or a segmented control
// to the chosen item, which selected reports. The pill seeds itself as soon as
// the strip is laid out, so callers no longer need a fallback fill; fallback is
// kept for the call sites that still pass one.
func slideChoicePill(strip ui.Element, items []ui.Element, selected func() int, fallback s.Color,
	paint func(pl *ui.Painter, r ui.Rect, x, w float32)) {
	slidePill(strip, items, selected, paint)
}
