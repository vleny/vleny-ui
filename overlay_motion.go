package uikit

import "github.com/egoist/mygo/ui"

// overlayEnter is how a floating surface appears: it fades in while rising y
// DIPs into place and growing from scale, over the fast tempo and the enter
// curve. Only the entry is animated: MyGo's bases drop the overlay in the
// same frame the flag turns false, so there is no exit to hook (L-014).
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
