package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// skeletonMarkerX returns where a marker text starts after body runs in a row.
func skeletonMarkerX(t *testing.T, body func(c *ui.Context)) float32 {
	t.Helper()
	tr := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Children(func() {
			body(c)
			ui.Text(c, "after")
		})
	}, 200, 100)
	tr.Frame()
	box, ok := tr.Find("after")
	if !ok {
		t.Fatal("the marker was not drawn")
	}
	return box.X
}

// A sized bar holds its width; a zero or negative width or height draws
// nothing, so the row reads as it would without the bar.
func TestSkeletonZeroSizeDrawsNothing(t *testing.T) {
	base := skeletonMarkerX(t, func(c *ui.Context) {})
	sized := skeletonMarkerX(t, func(c *ui.Context) { Skeleton(c, 40, 12) })
	if sized <= base {
		t.Errorf("a 40 wide skeleton left the marker at %v, the empty row's %v", sized, base)
	}
	for _, tc := range []struct {
		name string
		w, h float32
	}{
		{"zero width", 0, 12},
		{"zero height", 40, 0},
		{"negative width", -4, 12},
		{"negative height", 40, -4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := skeletonMarkerX(t, func(c *ui.Context) { Skeleton(c, tc.w, tc.h) })
			if got != base {
				t.Errorf("the marker moved to %v from %v: the empty skeleton took room", got, base)
			}
		})
	}
}

// skeletonMarkerY returns where a marker text starts after SkeletonText runs in
// a column, which is the paragraph's height.
func skeletonMarkerY(t *testing.T, lines int) float32 {
	t.Helper()
	tr := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Children(func() {
			SkeletonText(c, lines)
			ui.Text(c, "after")
		})
	}, 200, 400)
	tr.Frame()
	box, ok := tr.Find("after")
	if !ok {
		t.Fatal("the marker was not drawn")
	}
	return box.Y
}

// SkeletonText stacks one bar per line with the token gap; zero or negative
// lines draw nothing.
func TestSkeletonTextLines(t *testing.T) {
	none := skeletonMarkerY(t, 0)
	if negative := skeletonMarkerY(t, -2); negative != none {
		t.Errorf("negative lines took %v, zero took %v", negative, none)
	}
	if one := skeletonMarkerY(t, 1); one != SkeletonTextLineHeight {
		t.Errorf("one line = %v high, want %v", one, SkeletonTextLineHeight)
	}
	want := 3*SkeletonTextLineHeight + 2*SkeletonTextGap
	if three := skeletonMarkerY(t, 3); three != want {
		t.Errorf("three lines = %v high, want %v", three, want)
	}
}
