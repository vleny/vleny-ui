package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// live reports whether e belongs to the pass the window is painting. A Draw or
	// DrawOver callback asks e about its focus, hover and lay-out only while live:
	// MyGo replays a leaving element's callbacks from the pass that built it, where
	// e is expired, and reading it there panics in a development build (L-030).
	// The copy only fades out, so it draws without the state.
)

func live(e ui.Element) bool { return e.Valid() }

// pointerStateOf reads how far the pointer has taken a control from its rest
// look: 0 at rest, 1 under the pointer, 2 while pressed. The base reports no
// hover and no press while disabled, so a disabled control keeps the rest look.
func pointerStateOf(e ui.Element) float32 {
	if e.Pressed() {
		return 2
	}
	if e.Hovered() {
		return 1
	}
	return 0
}

// pointerAmounts splits a pointer state into a hover amount and a press amount,
// each from 0 to 1, for a fill or a size that steps through the two.
func pointerAmounts(state float32) (hot, press float32) {
	return max(float32(0), min(state, 1)), max(float32(0), min(state-1, 1))
}

// withWidth gives e width when it is positive; a zero width leaves the
// element to its parent's layout, the kit's zero-value contract.
func withWidth(e ui.Element, width float32) ui.Element {
	if width > 0 {
		return e.Width(width)
	}
	return e
}

// withLabel names e when label is not empty; an empty label leaves the
// element's own name, or none.
func withLabel(e ui.Element, label string) ui.Element {
	if label != "" {
		return e.Label(label)
	}
	return e
}

// detachedState puts state on a zero-size absolute box built ahead of the
// control that needs its pointer, so the box takes no cell of a gapped parent.
// It is the shape MyGo's bases need when they take a pointer before the
// control exists, as a menu button's open state and a color field's do.
func detachedState[T any](key any, init func() T) *T {
	box := ui.Box().Size(0, 0).Style(s.NoShrink(true), s.Position(s.Absolute))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	return ui.Local(box, key, init)
}
