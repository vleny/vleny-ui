package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// live reports whether e belongs to the pass the window is painting. A Draw or
// DrawOver callback asks e about its focus, hover and lay-out only while live:
// MyGo replays a leaving element's callbacks from the pass that built it, where
// e is expired, and reading it there panics in a development build (L-030).
// The copy only fades out, so it draws without the state.
func live(e ui.Element) bool { return e.Valid() }

// withWidth gives e width when it is positive; a zero width leaves the
// element to its parent's layout, the kit's zero-value contract.
func withWidth(e ui.Element, width float32) ui.Element {
	if width > 0 {
		return e.Style(s.Width(width))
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

// detachedState returns the state of a control that MyGo needs before the
// control exists, as a menu button's open state or a color field's picker. A
// signal lives as long as the component that makes it, so the state is made in
// place: the key only keeps the call sites readable and is not used to look
// anything up.
//
// The state need not be comparable: a picker holds a slice of recent colors.
// The signal therefore wakes its readers on every Set, as ui.NewSignalFunc
// with no equality does; new code with a comparable value can use
// ui.NewSignal directly to skip a Set of an equal value.
func detachedState[T any](key any, init func() T) *ui.Signal[T] {
	return ui.NewSignalFunc(init(), nil)
}
