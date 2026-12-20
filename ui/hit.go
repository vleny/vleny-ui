package vlenyui

import "github.com/egoist/mygo/ui"

// hitRounded makes el take the pointer only inside its rounded box: a press
// or a hover over a corner the shape does not paint reaches what is under it,
// as MyGo's HitTest does for an irregular region. The element's children take
// the pointer as they would.
//
// A rounded surface that takes input uses it, so the click area is the shape
// the eye sees rather than its square bounding box.
func hitRounded(el ui.Element, radius float32) ui.Element {
	return hitRoundedSlop(el, radius, 0)
}

// hitRoundedSlop is hitRounded with slop DIPs of hit slop (s.HitSlop) around
// the box. The rounded shape decides inside the box; outside it the slop
// follows the same curve dilated by slop, so a small control stays rounded
// while taking the pointer past its edges.
func hitRoundedSlop(el ui.Element, radius, slop float32) ui.Element {
	return el.HitTest(func(x, y float32, r ui.Rect) bool {
		if r.Contains(ui.Point{X: x, Y: y}) {
			return roundedContains(r, radius, x, y)
		}
		if slop <= 0 {
			return false
		}
		outer := ui.Rect{X: r.X - slop, Y: r.Y - slop, W: r.W + 2*slop, H: r.H + 2*slop}
		return roundedContains(outer, radius+slop, x, y)
	})
}

// roundedContains reports whether (x, y) lies inside r with corners rounded by
// radius, in the coordinates Draw paints in, as Element.HitTest gives them. A
// radius past half the shorter side is folded to it, so a pill's ends meet
// without overlapping.
func roundedContains(r ui.Rect, radius float32, x, y float32) bool {
	if !r.Contains(ui.Point{X: x, Y: y}) {
		return false
	}
	if radius <= 0 || r.W <= 0 || r.H <= 0 {
		return true
	}
	radius = min(radius, min(r.W, r.H)/2)
	cx := min(max(x, r.X+radius), r.X+r.W-radius)
	cy := min(max(y, r.Y+radius), r.Y+r.H-radius)
	dx, dy := x-cx, y-cy
	return dx*dx+dy*dy <= radius*radius
}
