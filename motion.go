package vlenyui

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

// EaseStandard moves quickly and settles slowly: the curve a button's colors
// run on.
var EaseStandard = ui.CubicBezier(0.32, 0.72, 0, 1)

// The entry poses of the kit's floating surfaces and toasts: how far each
// rises and how far it scales from. They pair with the tempo above.
const (
	MotionTipY         float32 = 3
	MotionTipScale     float32 = 0.97
	MotionToastY       float32 = 4
	MotionOverlayY     float32 = 4
	MotionOverlayScale float32 = 0.98
	MotionDialogY      float32 = 8
	MotionDialogScale  float32 = 0.97
	MotionDrawerOffset float32 = 16
)
