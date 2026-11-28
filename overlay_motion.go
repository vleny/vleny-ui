package uikit

import "github.com/egoist/mygo/ui"

// overlayEnter is how a floating surface that MyGo builds straight into the
// overlay appears: it fades in while rising y DIPs into place and growing from
// scale, over the fast tempo and the enter curve. Only the entry is animated:
// MyGo's bases drop the overlay in the same frame the flag turns false, so
// there is no exit to hook (L-014).
//
// Size is left out so a panel never animates its own bounds: content that
// changes after the first frame would lay out at every intermediate size,
// making a menu whose row count changes wobble.
func overlayEnter(y, scale float32) ui.ElementTransition {
	return ui.ElementTransition{
		Duration: MotionFast,
		Ease:     EaseEnter,
		Enter:    &ui.Motion{Y: y, Scale: scale},
		Position: true,
		Colors:   true,
		Shadows:  true,
		Size:     false,
	}
}

// panelEnter brings a panel in by posing it: the frame that first shows it
// draws it raised by y DIPs, scaled and faded out, and asks for one more
// frame, which settles it over the fast tempo on the enter curve. It is the
// entry for a panel overlayEnter cannot bring in, as a dialog's, whose backdrop
// MyGo builds in the same frame: a Transition enters only an element whose
// parent was there in the frame before (L-014).
//
// The pose is only set from the second frame, so a panel whose body changes
// height afterwards is not moved by the entry: the layout re-centers it, and
// the pose adds nothing to it. panel must keep its identity across frames, as
// a keyed panel does, or the Local state the entry reads starts over.
func panelEnter(c *ui.Context, panel ui.Element, y, scale float32) {
	entered := ui.Local(panel, "entered", func() bool { return false })
	p := ui.Pose{}
	if !*entered {
		p, *entered = ui.Pose{Y: y, Scale: scale, Fade: 1}, true
		c.Invalidate()
	}
	panel.AnimatePose(p, ui.Animation{Duration: MotionFast, Ease: EaseEnter})
}
