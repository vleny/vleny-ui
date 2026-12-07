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
	return ui.Spinner().Style(
		s.Width(size),
		s.Height(size),
		s.TextColor(func() s.Color { return theme.Of().Icon }),
		s.NoShrink(true),
	)
}
