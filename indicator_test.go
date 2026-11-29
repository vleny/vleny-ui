package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// A chosen item on the track's corner has no offset; one further along takes
// its own distance from the corner and its own width.
func TestIndicatorSpan(t *testing.T) {
	track := ui.Rect{X: 10, Y: 20, W: 200, H: 32}
	cases := []struct {
		name string
		item ui.Rect
		x, w float32
	}{
		{"corner", ui.Rect{X: 10, Y: 20, W: 30, H: 32}, 0, 30},
		{"offset", ui.Rect{X: 54, Y: 20, W: 46, H: 32}, 44, 46},
	}
	for _, tc := range cases {
		x, w, ok := indicatorSpan(track, tc.item)
		if !ok {
			t.Fatalf("%s: no span for an item inside the track", tc.name)
		}
		if x != tc.x || w != tc.w {
			t.Errorf("%s: span = (%v, %v), want (%v, %v)", tc.name, x, w, tc.x, tc.w)
		}
	}
}

// A track or an item with no box has no span: a frame before layout must not
// place the pill.
func TestIndicatorSpanEmpty(t *testing.T) {
	track := ui.Rect{X: 10, Y: 20, W: 200, H: 32}
	item := ui.Rect{X: 10, Y: 20, W: 30, H: 32}
	empty := []struct {
		name        string
		track, item ui.Rect
	}{
		{"no track", ui.Rect{}, item},
		{"no track width", ui.Rect{X: 10, Y: 20, W: 0, H: 32}, item},
		{"no item", track, ui.Rect{}},
		{"no item height", track, ui.Rect{X: 10, Y: 20, W: 30, H: 0}},
	}
	for _, tc := range empty {
		if _, _, ok := indicatorSpan(tc.track, tc.item); ok {
			t.Errorf("%s: a span was reported", tc.name)
		}
	}
}
