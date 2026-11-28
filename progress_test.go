package uikit

import (
	"math"
	"testing"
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
