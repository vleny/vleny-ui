package vlenyui

import (
	s "github.com/egoist/mygo/style"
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

// doubleFocusRingTones is doubleFocusRing with the two strokes given: a part
// inside a themed subtree maps the canvas role to something else, as the nav
// row's theme maps Background to the text tone, so the pair is taken from the
// window's tokens outside that subtree.
func doubleFocusRingTones(el ui.Element, radius float32, primary, secondary s.Color) ui.Element {
	el.FocusRing(false)
	el.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !el.FocusVisible() {
			return
		}
		tk := theme.OfPainter(p)
		w, off := tk.FocusRingWidth, tk.FocusRingOffset
		if w <= 0 {
			w = 2
		}
		if off <= 0 {
			off = 1
		}
		p.Border(ui.Rect{X: r.X - off, Y: r.Y - off, W: r.W + 2*off, H: r.H + 2*off},
			secondary, 1, radius+off)
		d := off + w
		p.Border(ui.Rect{X: r.X - d, Y: r.Y - d, W: r.W + 2*d, H: r.H + 2*d},
			primary, w, radius+d)
	})
	ui.Effect(func() {
		el.FocusVisible()
		el.Repaint()
	})
	return el
}

// rowFocusVisual gives a list row the kit's two strokes while the row has the
// keyboard focus: focused is the row's ListRow.Focused, which is true only for
// the row the keys are on while the list has the keyboard focus. The effect
// repaints the row as the focus row moves, since DrawOver does not follow what
// it reads.
func rowFocusVisual(el ui.Element, focused func() bool, radius float32) {
	el.FocusRing(false)
	el.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if !focused() {
			return
		}
		// Inside the row: a list clips what its rows paint past them, so the
		// pair goes in from the edge, the primary stroke outside the
		// secondary one.
		tk := theme.OfPainter(p)
		w := tk.FocusRingWidth
		if w <= 0 {
			w = 2
		}
		p.Border(r, tk.TextPrimary, w, radius)
		inner := ui.Rect{X: r.X + w, Y: r.Y + w, W: max(r.W-2*w, 0), H: max(r.H-2*w, 0)}
		p.Border(inner, tk.Canvas, 1, max(radius-w, 0))
	})
	ui.Effect(func() {
		focused()
		el.Repaint()
	})
}
