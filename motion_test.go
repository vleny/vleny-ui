package vlenyui

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

// The motion durations are ordered and positive, so callers can pick a step
// by weight of change rather than by raw milliseconds.
func TestMotionDurations(t *testing.T) {
	if MotionFaster <= 0 || MotionFast <= 0 || MotionNormal <= 0 {
		t.Fatalf("durations must be positive: %v %v %v", MotionFaster, MotionFast, MotionNormal)
	}
	if !(MotionFaster < MotionFast && MotionFast < MotionNormal) {
		t.Errorf("durations are not increasing: %v %v %v", MotionFaster, MotionFast, MotionNormal)
	}
}

// Every curve maps the ends of its input onto the ends of its output, so an
// animation on a token starts and finishes exactly on its target.
func TestMotionCurveEndpoints(t *testing.T) {
	curves := []struct {
		name string
		ease ui.Easing
	}{
		{"EaseEnter", EaseEnter},
		{"EaseExit", EaseExit},
		{"EaseOut", EaseOut},
	}
	const epsilon = 1e-4
	for _, tc := range curves {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.ease(0); math.Abs(float64(got)) > epsilon {
				t.Errorf("%s(0) = %v, want 0", tc.name, got)
			}
			if got := tc.ease(1); math.Abs(float64(got-1)) > epsilon {
				t.Errorf("%s(1) = %v, want 1", tc.name, got)
			}
		})
	}
}
