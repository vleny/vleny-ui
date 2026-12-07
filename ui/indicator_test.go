package vlenyui

import (
	"testing"

	s "github.com/egoist/mygo/style"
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

// The first frame paints the pill at the chosen item's box, before the size
// readers report a box to seed the animated one. The target is the second
// item, so a paint at the track's corner would not pass.
func TestSlidePillFirstFrame(t *testing.T) {
	var strip, first, second ui.Element
	type span struct{ x, w float32 }
	var spans []span
	ui.NewTester(func() {
		strip = ui.Row().Style(s.Width(200), s.Height(40))
		strip.Children(func() {
			first = ui.Box().Style(s.Width(40), s.Height(20))
			second = ui.Box().Style(s.Width(60), s.Height(20))
		})
		slidePill(strip, []ui.Element{first, second}, func() int { return 1 },
			func(_ *ui.Painter, _ ui.Rect, x, w float32) {
				spans = append(spans, span{x: x, w: w})
			})
	}, 320, 200)

	if len(spans) == 0 {
		t.Fatal("the first frame painted no pill")
	}
	sb, bb := strip.LayoutBounds(), second.LayoutBounds()
	if spans[0].x != bb.X-sb.X || spans[0].w != bb.W {
		t.Errorf("first pill = %+v, want the chosen item's %+v",
			spans[0], span{x: bb.X - sb.X, w: bb.W})
	}
}
