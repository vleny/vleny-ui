package vlenyui

import (
	"github.com/egoist/mygo/ui"
)

// ScrollViewer is a scroll container for pages and panels: MyGo's ScrollView
// owns the scrolling, the smooth glide of a wheel's notches, the scroll bars,
// the clipping, the keys and the touch pan. A touchpad's precise moves stay
// direct, as a finger's do, and a finger panning dismisses the software
// keyboard.
//
// body builds the content. Give the viewer a size, as any scroll container:
// it fills the room its parent gives it otherwise.
func ScrollViewer(body func()) ui.Element {
	view := ui.ScrollView().KeyboardDismiss()
	if body != nil {
		view.Children(body)
	}
	return view
}
