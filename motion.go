package uikit

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// Motion durations borrow the WinUI 3 platform tempo: faster for small state
// changes, slowest for surfaces that move further. They are the kit's own
// tokens, not a per-control copy of WinUI motion.
const (
	MotionFaster time.Duration = 83 * time.Millisecond
	MotionFast   time.Duration = 167 * time.Millisecond
	MotionNormal time.Duration = 250 * time.Millisecond
)

// EaseOut is the kit's ease-out curve: quick to leave, slow to settle.
var EaseOut = ui.CubicBezier(0.215, 0.61, 0.355, 1)

// EaseEnter starts instantly and settles: for elements entering or landing.
var EaseEnter = ui.CubicBezier(0, 0, 0, 1)

// EaseExit leaves immediately and keeps accelerating: for elements going away.
var EaseExit = ui.CubicBezier(1, 0, 1, 1)
