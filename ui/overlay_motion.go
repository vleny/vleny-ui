package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// overlayEnter is how a floating surface that MyGo builds straight into the
	// overlay appears and leaves: it fades in while sliding X and Y DIPs towards
	// its trigger and growing from MotionOverlayScale around the edge nearest it
	// (AttachedOrigin), over the normal tempo and the enter curve, and fades out
	// in place over the fast tempo and the exit curve. MyGo copies an overlay
	// element that goes into an inert ghost, which plays the exit (L-014).
	//
	// The slide is towards the trigger on the axes the attachment crosses, as
	// anchoredEntry reads it, and Flip mirrors it where the layout put the panel
	// on the other side of its trigger than it asked for: a menu asked below its
	// button that opened above it still comes from the button's side.
	//
	// Size is left out so a panel never animates its own bounds: content that
	// changes after the first frame would lay out at every intermediate size,
	// making a menu whose row count changes wobble.
)

// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
func overlayEnter(x, y float32) ui.ElementTransition {
	// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
	return ui.ElementTransition{
		Duration:     MotionNormal,
		Ease:         EaseEnter,
		Enter:        &ui.Motion{X: x, Y: y, Scale: MotionOverlayScale, Flip: true},
		ExitDuration: MotionFast,
		ExitEase:     EaseExit,
		Exit:         &ui.Motion{Opacity: 0},
		Position:     true,
		Colors:       true,
		Shadows:      true,
		Size:         false,
	}
}

// anchoredEntry is the slide a floating panel attached by AttachTo enters on:
// towards its target along the axis the attachment crosses, and none on an
// axis where its own point sits on the target's, as for a context menu that
// opens at the pointer. It reads the anchors the panel was asked for, not
// those the layout chose: Motion.Flip mirrors the slide when the layout puts
// the panel on the other side.
func anchoredEntry(panel ui.Element) (x, y float32) {
	c := ui.Current()
	at, self := panel.AttachedAnchors()
	atX, atY := anchorEdge(at, c.Direction())
	selfX, selfY := anchorEdge(self, c.Direction())
	switch {
	case atY == edgeEnd && selfY == edgeStart:
		return 0, -MotionOverlayY
	case atY == edgeStart && selfY == edgeEnd:
		return 0, MotionOverlayY
	case atX == edgeEnd && selfX == edgeStart:
		return -MotionOverlayY, 0
	case atX == edgeStart && selfX == edgeEnd:
		return MotionOverlayY, 0
	}
	return 0, 0
}

// The edges of an anchor along a box, as anchorEdge reports them.
const (
	edgeStart = iota
	edgeMiddle
	edgeEnd
)

// anchorEdge tells which edge of its box an anchor is on across (x) and down
// (y), reading a start or end anchor by the layout direction. It mirrors
// MyGo's unexported physical anchor, which the kit cannot call.
func anchorEdge(a s.Anchor, d ui.Direction) (x, y int) {
	if a >= s.AnchorTopStart {
		row := (a - s.AnchorTopStart) % 3
		if (a >= s.AnchorTopEnd) != (d == ui.RightToLeft) {
			a = row*3 + 2
		} else {
			a = row * 3
		}
	}
	return int(a % 3), int(a / 3)
}

// enterAnimation is the tempo and the curve every posed panel enters on.
var enterAnimation = ui.Animation{Duration: MotionFast, Ease: EaseEnter}

// A modal panel enters and leaves as WinUI 3's ContentDialog does: it comes in
// at 1.05 and contracts to its size over the normal tempo, and grows back out
// over the fast tempo, both on the fast-out-slow-in curve WinUI draws it with
// (the kit's EaseEnter; the platform's own exit runs the same way). Its opacity
// runs on a tempo of its own, the faster step at one speed, so the surface is
// solid within 83 ms while the last of the contraction still settles under it.
// That split is what makes a dialog land rather than pop: one pose carries one
// tempo for every channel, so opacity is animated apart from the pose.
var (
	modalEnterAnimation = ui.Animation{Duration: MotionNormal, Ease: EaseEnter}
	modalExitAnimation  = ui.Animation{Duration: MotionFast, Ease: EaseEnter}
	modalFade           = ui.Animation{Duration: MotionFaster, Ease: ui.Linear, NonMotion: true}
)

// modalFadeKey keys how opaque a modal panel is, from 0 to 1, which the scrim
// is painted with as well, and modalLeaveKey how long a closing panel is kept
// built: the contraction outlasts the fade, so the overlay stays until both
// have run, as WinUI keeps its popup through the whole storyboard.
const (
	modalFadeKey  = "modal-fade"
	modalLeaveKey = "modal-leave"
)

// enterPose animates panel from pose once, then settles it. The frame that
// first shows the panel draws it at pose and asks for one more frame; later
// frames pass the zero pose, so a panel whose body changes height afterwards
// is not moved by the entry. panel must keep its identity across frames, as a
// keyed panel does, or the Local state the entry reads starts over.
func enterPose(panel ui.Element, pose s.Transform, a ui.Animation) {
	c := ui.Current()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	entered := ui.Local(panel, "entered", func() bool { return false })
	if !*entered {
		*entered = true
		// TODO(mygo 1.0): c.Invalidate is gone: change a signal, and what reads it updates (from a goroutine, in c.Post)
		c.Invalidate()
	} else {
		pose = s.Transform{}
	}
	panel.AnimatePose(pose, a)
}

// panelEnter brings a modal panel in: the frame that first shows it draws it
// larger by scale, and it contracts into place. It is the entry for a panel
// overlayEnter cannot bring in, as a dialog's, whose backdrop MyGo builds in
// the same frame: a Transition enters only an element whose parent was there
// in the frame before (L-014).
//
// It returns how opaque the panel is now, which rises on the faster step and
// is what the scrim is painted with, so the surface and the dimming arrive
// together and ahead of the contraction settling.
func panelEnter(panel ui.Element, scale float32) float32 {
	enterPose(panel, s.Transform{Scale: scale}, modalEnterAnimation)
	return panelFadeIn(panel)
}

// panelExit sends a closing panel back to the scale it entered from, and
// returns how opaque it is now, from 1 on the frame the exit starts to 0, and
// whether the exit has run out. The opacity clears on the faster step, so the
// surface is gone within 83 ms, as WinUI's ContentDialog fades before it stops
// growing, while the scaling under it runs on to the fast tempo; the overlay is
// kept until both have run, or the panel would be dropped midway.
// panel must keep its identity across frames, as a keyed panel does.
func panelExit(panel ui.Element, st *modalPresence, scale float32) (dim float32, done bool) {
	if !st.exiting {
		st.exiting = true
		panel.Jump(modalLeaveKey, 1)
	}
	// A pose left in place for the whole exit: AnimatePose keeps the channels
	// it already heads for, so asking again each frame changes nothing.
	panel.AnimatePose(s.Transform{Scale: scale}, modalExitAnimation)
	dim = panel.AnimateTo(modalFadeKey, 0, modalFade)
	// The scale goes at once while the desktop asks for less motion, and the
	// fade runs on: the overlay still waits for it.
	scaleDone := panel.AnimateTo(modalLeaveKey, 0, modalExitAnimation) <= 0.001
	return dim, scaleDone && dim <= 0.001
}

// panelFadeIn animates a modal panel's opacity, and the scrim painted with it,
// from clear to full on the frame the panel first shows. The backdrop is born
// in the same frame as the panel, so a Transition would never enter (L-014);
// the keyed panel carries the amount, and the caller paints the backdrop with
// it. WinUI fades the dialog and its smoke layer as one, on the faster step,
// which is why this is not the enter curve the drawer's scrim runs on.
func panelFadeIn(panel ui.Element) float32 {
	c := ui.Current()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	entered := ui.Local(panel, "fade-entered", func() bool { return false })
	if !*entered {
		*entered = true
		panel.Jump(modalFadeKey, 0)
		// TODO(mygo 1.0): c.Invalidate is gone: change a signal, and what reads it updates (from a goroutine, in c.Post)
		c.Invalidate()
	}
	return panel.AnimateTo(modalFadeKey, 1, modalFade)
}

// scrimAmount animates a modal's dimming backdrop from clear to its full
// strength on the frame the dialog first shows. The backdrop is born in the
// same frame as the panel, so a Transition would never enter (L-014); the
// keyed panel carries the amount, and the caller paints the backdrop with it.
// It is the backdrop's half of the panel's entry, on the same tempo.
func scrimAmount(panel ui.Element) float32 {
	c := ui.Current()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	entered := ui.Local(panel, "scrim-entered", func() bool { return false })
	if !*entered {
		*entered = true
		panel.Jump("scrim", 0)
		// TODO(mygo 1.0): c.Invalidate is gone: change a signal, and what reads it updates (from a goroutine, in c.Post)
		c.Invalidate()
	}
	return panel.AnimateTo("scrim", 1, enterAnimation)
}
