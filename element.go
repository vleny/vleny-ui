package vlenyui

import "github.com/egoist/mygo/ui"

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
func detachedState[T any](c *ui.Context, key any, init func() T) *T {
	box := ui.Box(c).Size(0, 0).Shrink(0).Absolute()
	return ui.Local(box, key, init)
}
