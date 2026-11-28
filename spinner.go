package uikit

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// SpinnerProps is a spinner's size. The zero value takes SpinnerSize.
type SpinnerProps struct {
	// Size is the spinner's width and height in DIPs. Zero and negative take
	// SpinnerSize.
	Size float32
}

// Spinner is the indicator of work of unknown length: MyGo's spinning spokes,
// sized by the kit and drawn in the kit's icon tone. Assistive technology sees
// a progress indicator of unknown length; the caller names it with the
// surrounding text, as a labelled status region does.
func Spinner(c *ui.Context, p SpinnerProps) ui.Element {
	size := p.Size
	if size <= 0 {
		size = SpinnerSize
	}
	return ui.Spinner(c).Size(size, size).TextColor(theme.Of(c).Icon).Shrink(0)
}
