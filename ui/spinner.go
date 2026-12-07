package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// Spinner is the indicator of work of unknown length: MyGo's spinning spokes,
// sized by the kit and drawn in the kit's icon tone. size is its width and
// height in DIPs; zero and negative take IconSize, the box of an icon beside
// body text. Assistive technology sees a progress indicator of unknown length;
// the caller names it with the surrounding text, as a labelled status region
// does.
func Spinner(size float32) ui.Element {
	if size <= 0 {
		size = IconSize
	}
	// TODO(mygo 1.0): .TextColor(theme.Of().Icon) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Spinner().Size(size, size).Style(s.TextColor(theme.Of().Icon), s.NoShrink(true))
}
