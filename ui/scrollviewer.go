package vlenyui

import (
	"github.com/egoist/mygo/ui"
)

// ScrollViewer is a scroll container that glides a wheel's notches: MyGo's
// ScrollView owns the scrolling, the scroll bars, the clipping and the keys,
// and the kit turns the wheel into a short smooth scroll so the content moves
// in frames instead of jumping. A touchpad's precise moves and its momentum
// stay direct, as a finger's do; the wheel takes over a scroll already on its
// way, as MyGo's own.
//
// body builds the content. Give the viewer a size, as any scroll container:
// it fills the room its parent gives it otherwise.
func ScrollViewer(body func()) ui.Element {
	view := ui.ScrollView()
	st := ui.NewScrollState()
	view.TrackScroll(st)
	view.OnScroll(func(ev ui.ScrollEvent) bool {
		if ev.Precise {
			return false // a touchpad or a finger stays direct
		}
		x, y := st.X()+ev.DX, st.Y()+ev.DY
		maxX, maxY := st.MaxX(), st.MaxY()
		// Only take the scroll the view can move with; the rest goes on to
		// the containers around it, as a nested viewer should.
		if ev.DY != 0 && (y < 0 || y > maxY) || ev.DX != 0 && (x < 0 || x > maxX) {
			return false
		}
		if ev.DY == 0 && ev.DX == 0 {
			return false
		}
		st.ScrollTo(clampFloat(x, 0, maxX), clampFloat(y, 0, maxY), ui.Smooth)
		return true
	})
	if body != nil {
		view.Children(body)
	}
	return view
}

// clampFloat keeps v between lo and hi; an empty range with hi below lo
// lands on lo.
func clampFloat(v, lo, hi float32) float32 {
	if hi < lo {
		hi = lo
	}
	return max(lo, min(v, hi))
}
