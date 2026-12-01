package vlenyui

import "github.com/egoist/mygo/ui"

// overlayEnter is how a floating surface that MyGo builds straight into the
// overlay appears and leaves: it fades in while rising y DIPs into place and
// growing from scale, over the normal tempo and the enter curve, and fades out
// in place over the fast tempo and the exit curve. MyGo copies an overlay
// element that goes into an inert ghost, which plays the exit (L-014).
//
// Size is left out so a panel never animates its own bounds: content that
// changes after the first frame would lay out at every intermediate size,
// making a menu whose row count changes wobble.
func overlayEnter(y, scale float32) ui.ElementTransition {
	return ui.ElementTransition{
		Duration:     MotionNormal,
		Ease:         EaseEnter,
		Enter:        &ui.Motion{Y: y, Scale: scale},
		ExitDuration: MotionFast,
		ExitEase:     EaseExit,
		Exit:         &ui.Motion{Opacity: 0},
		Position:     true,
		Colors:       true,
		Shadows:      true,
		Size:         false,
	}
}

// enterAnimation is the tempo and the curve every posed panel enters on.
var enterAnimation = ui.Animation{Duration: MotionFast, Ease: EaseEnter}

// enterPose animates panel from pose once, then settles it. The frame that
// first shows the panel draws it at pose and asks for one more frame; later
// frames pass the zero pose, so a panel whose body changes height afterwards
// is not moved by the entry. panel must keep its identity across frames, as a
// keyed panel does, or the Local state the entry reads starts over.
func enterPose(c *ui.Context, panel ui.Element, pose ui.Pose) {
	entered := ui.Local(panel, "entered", func() bool { return false })
	if !*entered {
		*entered = true
		c.Invalidate()
	} else {
		pose = ui.Pose{}
	}
	panel.AnimatePose(pose, enterAnimation)
}

// panelEnter brings a panel in by posing it: the frame that first shows it
// draws it raised by y DIPs, scaled and faded out, and asks for one more
// frame, which settles it. It is the entry for a panel overlayEnter cannot
// bring in, as a dialog's, whose backdrop MyGo builds in the same frame: a
// Transition enters only an element whose parent was there in the frame before
// (L-014).
func panelEnter(c *ui.Context, panel ui.Element, y, scale float32) {
	enterPose(c, panel, ui.Pose{Y: y, Scale: scale, Fade: 1})
}

// scrimAmount animates a modal's dimming backdrop from clear to its full
// strength on the frame the dialog first shows. The backdrop is born in the
// same frame as the panel, so a Transition would never enter (L-014); the
// keyed panel carries the amount, and the caller paints the backdrop with it.
// It is the backdrop's half of the panel's entry, on the same tempo.
func scrimAmount(c *ui.Context, panel ui.Element) float32 {
	entered := ui.Local(panel, "scrim-entered", func() bool { return false })
	if !*entered {
		*entered = true
		panel.Jump("scrim", 0)
		c.Invalidate()
	}
	return panel.AnimateTo("scrim", 1, enterAnimation)
}
