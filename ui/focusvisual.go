package vlenyui

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// focusVisual draws the kit's focus visual around r: MyGo's two-DIP ring in
// the theme's focus tone, and Fluent 2's one-DIP secondary stroke just inside
// it, in the canvas tone. The pair keeps the ring visible on a surface of
// either tone: whichever stroke matches what is under it, the other one
// contrasts.
//
// The secondary stroke sits in the ring's offset band, closest to the
// element, so the visual reaches no further than the ring alone.
//
// The caller draws it while its part shows the keyboard focus, as
// Painter.FocusRing is drawn.
func focusVisual(p *ui.Painter, r ui.Rect, radius float32) {
	tk := theme.OfPainter(p)
	off := tk.FocusRingOffset
	if off <= 0 {
		off = 1
	}
	p.Border(ui.Rect{
		X: r.X - off, Y: r.Y - off,
		W: r.W + 2*off, H: r.H + 2*off,
	}, tk.Canvas, 1, radius+off)
	p.FocusRing(r, radius)
}

// doubleFocusRing moves an element's keyboard focus visual to the kit's two
// strokes: MyGo's single ring is turned off, and focusVisual draws the pair in
// its place. The effect repaints the element as the focus comes and goes,
// since DrawOver does not follow what it reads.
func doubleFocusRing(el ui.Element, radius float32) ui.Element {
	el.FocusRing(false)
	el.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if el.FocusVisible() {
			focusVisual(p, r, radius)
		}
	})
	ui.Effect(func() {
		el.FocusVisible()
		el.Repaint()
	})
	return el
}
