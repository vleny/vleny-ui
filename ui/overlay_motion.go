package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// overlayEnter is how a floating surface that MyGo builds straight into the
// overlay appears and leaves: it fades in while sliding X and Y DIPs towards
// its trigger and growing from MotionOverlayScale, over the normal tempo and
// the enter curve, and fades out in place over the fast tempo and the exit
// curve. MyGo copies an overlay element that goes into an inert ghost, which
// plays the exit (L-014).
//
// Transition.Flip mirrors the slide where the layout put the panel on the
// other side of its trigger than it asked for: a menu asked below its button
// that opened above it still comes from the button's side. Size is left out so
// a panel never animates its own bounds: content that changes after the first
// frame would lay out at every intermediate size, making a menu whose row count
// changes wobble.
func overlayEnter(x, y float32) s.Attr {
	return s.Of(
		s.Enter(s.X(x), s.Y(y), s.Scale(MotionOverlayScale)),
		s.Exit(s.Opacity(0)),
		ui.Animate(&ui.Transition{
			Animation:    ui.Animation{Duration: MotionNormal, Ease: EaseEnter},
			Colors:       true,
			Shadow:       true,
			Pose:         true,
			Flip:         true,
			ExitDuration: MotionFast,
			ExitEase:     EaseExit,
		}),
	)
}

// modalEnterAnimation is the tempo and curve a modal panel comes and goes on. A
// modal panel enters as WinUI 3's ContentDialog does: it comes in at 1.05 and
// contracts to its size over the normal tempo on the fast-out-slow-in curve,
// and grows back out over the fast tempo. One Transition carries one Animation
// for every channel, so opacity and pose share the enter curve; the exit takes
// the same curve on the fast tempo.
var modalEnterAnimation = ui.Animation{Duration: MotionNormal, Ease: EaseEnter}

// panelEnter gives a modal panel its whole story: it comes in larger by scale
// and contracts into place, and leaves the way it came. The panel installs
// both poses at once, because MyGo plays the Exit when the dialog's open flag
// turns false; the scrim fades with the panel's own opacity.
//
// It cannot use overlayEnter: the backdrop MyGo builds with the dialog is made
// in the same frame as the panel, so the panel's Transition is what animates
// both (L-014).
func panelEnter(panel ui.Element, scale float32) {
	pose := s.Transform{Scale: scale}
	panel.Style(
		s.Enter(s.Pose(pose), s.Opacity(0)),
		s.Exit(s.Pose(pose), s.Opacity(0)),
		ui.Animate(&ui.Transition{
			Animation:    modalEnterAnimation,
			Pose:         true,
			Opacity:      true,
			ExitDuration: MotionFast,
			ExitEase:     EaseEnter,
		}),
	)
}
