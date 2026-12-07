package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// RatingProps is a rating's name. The zero value is an unnamed rating.
type RatingProps struct {
	// Label names the rating for assistive technology. An empty label leaves
	// it unnamed; the kit supplies no word of its own.
	Label string
}

// Rating shows max stars with value of them filled. MyGo owns the stars, the
// click that sets one, the arrows, Home and End, the focus and the accessible
// slider range; the kit re-tints the stars to WinUI's roles through a theme
// variant, because the base paints them with the compiled theme and offers no
// hook: filled stars take the accent, empty ones the secondary text tone.
//
// A click on the star already set clears the rating and a click on another
// fills up to it. max at or below zero draws an empty row. Name the rating
// with Label; the kit supplies no word of its own. A nil value signal is a
// programming error.
func Rating(value *ui.Signal[int], max int, p RatingProps) ui.Element {
	if value == nil {
		panic("vlenyui: Rating needs a non-nil value signal")
	}
	if max <= 0 {
		return ui.Row().Style(s.NoShrink(true))
	}
	wrap := ui.Themed(func() *ui.Theme { return theme.RatingTheme() }).Style(s.NoShrink(true), s.Background(s.Transparent))
	wrap.Children(func() {
		r := ui.Rating(value, max)
		if p.Label != "" {
			r.Label(p.Label)
		}
	})
	return wrap
}
