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

// The navigation indicator's travel, as WinUI 3's NavigationView plays it: the
// whole trip is NavigationDistance long, and the bar takes its first third to
// reach the row it heads for, stretched over the gap it crossed, and the rest
// to pull its trailing edge in. The trailing edge holds still for that first
// third, which is the stickiness: a bar a row away reads as one leaning over to
// the next row rather than one that let go of its place. The trip runs longer
// than the kit's steps above because it measures a bar crossing rows, not a
// state change.
const (
	// NavigationDistance is how long a trip between two rows takes.
	NavigationDistance time.Duration = 600 * time.Millisecond
	// NavigationPivot is where the leading edge lands and the trailing edge
	// starts to follow, as a fraction of the trip.
	NavigationPivot float32 = 0.333
)

// nodeEdgeFlowRate is how often a moving edge dash repaints: fast enough for
// the pattern to read as travel, and slow enough that a canvas does not pay the
// display's full refresh for a decoration. The window rounds it to a rate the
// display shows evenly.
const nodeEdgeFlowRate float32 = 30

// NavigationStretch eases the leading edge and the stretch, and
// NavigationSettle the trailing edge's catch-up: WinUI's curves, which leave
// fast and settle, so the bar leans over at once and lands softly.
var (
	NavigationStretch = ui.CubicBezier(0.9, 0.1, 1, 0.2)
	NavigationSettle  = ui.CubicBezier(0.1, 0.9, 0.2, 1)
)

// The entry poses of the kit's floating surfaces and toasts: how far each
// starts towards its trigger and how far it scales from. They pair with the
// tempo above. A floating surface slides in from the side of the control that
// opened it and grows from the edge nearest that control, so it reads as
// coming out of the control rather than covering the surface under it. A
// dialog is the one that comes in larger instead of smaller: WinUI 3's
// ContentDialog opens at 1.05 and contracts to its size, so it reads as
// landing rather than springing open, and it travels no distance.
const (
	MotionTipY     float32 = 3
	MotionTipScale float32 = 0.97
	MotionToastY   float32 = 4
	// MotionOverlayY is how far a floating surface starts towards its trigger
	// along the axis it opens on, and MotionOverlayScale the size it grows
	// from at the edge nearest the trigger.
	MotionOverlayY     float32 = 4
	MotionOverlayScale float32 = 0.9
	MotionDialogScale  float32 = 1.05
	MotionDrawerOffset float32 = 16
)
