package vlenyui

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

// Progress keeps its value in [0,1]; NaN and out-of-range values land on an
// end of the bar rather than panicking or reaching the indeterminate negative
// mode.
func TestClampProgress(t *testing.T) {
	cases := []struct {
		in   float32
		want float64
	}{
		{0, 0},
		{0.25, 0.25},
		{1, 1},
		{-0.5, 0},
		{1.5, 1},
		{float32(math.NaN()), 0},
		{float32(math.Inf(1)), 1},
		{float32(math.Inf(-1)), 0},
	}
	for _, tc := range cases {
		if got := clampProgress(tc.in); got != tc.want {
			t.Errorf("clampProgress(%v) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

// The bar stays a progress indicator with the kit's 0..1 range, and the value
// read by assistive technology is the clamped one.
func TestProgressAccessibleRange(t *testing.T) {
	cases := []struct {
		in  float32
		now float64
	}{
		{0, 0},
		{0.5, 0.5},
		{1, 1},
		{-0.5, 0},
		{float32(math.NaN()), 0},
	}
	for _, tc := range cases {
		value := tc.in
		tr := ui.NewTester(func(c *ui.Context) {
			Progress(c, value, ProgressProps{})
		}, 300, 80)
		tr.Frame()
		info, ok := tr.AccessByRole(ui.RoleProgress, "")
		if !ok {
			t.Fatalf("value %v: no progress indicator", tc.in)
		}
		if info.Min != 0 || info.Max != 1 {
			t.Errorf("value %v: range = %v..%v, want 0..1", tc.in, info.Min, info.Max)
		}
		if info.Now != tc.now {
			t.Errorf("value %v: Now = %v, want %v", tc.in, info.Now, tc.now)
		}
	}
}
