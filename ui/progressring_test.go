package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// The ring shows the value assistive technology reads: the bar's role and
// range are its own, so a ring reads as a progress indicator from 0 to 1.
func TestProgressRingAccessibleValue(t *testing.T) {
	value := ui.NewSignal(0.25)
	tr := ui.NewTester(func() {
		ProgressRing(value, ProgressRingProps{}).Label("Upload")
	}, 120, 120)
	tr.Frame()
	info, ok := tr.AccessByRole(ui.RoleProgress, "Upload")
	if !ok {
		t.Fatal("no progress ring")
	}
	if info.Min != 0 || info.Max != 1 || info.Now != 0.25 {
		t.Errorf("ring range = %v..%v at %v, want 0..1 at 0.25", info.Min, info.Max, info.Now)
	}
	value.Set(0.75)
	tr.Frame()
	info, _ = tr.AccessByRole(ui.RoleProgress, "Upload")
	if info.Now != 0.75 {
		t.Errorf("ring value after the signal moved = %v, want 0.75", info.Now)
	}
}

// The arc starts at the top and runs clockwise: at a quarter its end is on
// the right edge, at half at the bottom, and at three quarters on the left.
func TestArcPointsRunClockwiseFromTop(t *testing.T) {
	const cx, cy, r = 50.0, 50.0, 40.0
	cases := []struct {
		f         float32
		x, y      float32
		tolerance float32
	}{
		{0.25, cx + r, cy, 0.01},
		{0.5, cx, cy + r, 0.01},
		{0.75, cx - r, cy, 0.01},
	}
	for _, c := range cases {
		pts := arcPoints(cx, cy, r, c.f, progressRingSteps)
		end := pts[len(pts)-1]
		if abs(end[0]-c.x) > c.tolerance || abs(end[1]-c.y) > c.tolerance {
			t.Errorf("arc at %v ends at %v, want %v,%v", c.f, end, c.x, c.y)
		}
	}
	// The first point is the top, for every fraction.
	if pts := arcPoints(cx, cy, r, 0.25, progressRingSteps); abs(pts[0][0]-cx) > 0.01 || abs(pts[0][1]-(cy-r)) > 0.01 {
		t.Errorf("arc starts at %v, want the top %v,%v", pts[0], cx, cy-r)
	}
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
