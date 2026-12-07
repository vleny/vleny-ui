package vlenyui

import (
	"sync"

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

// ratingThemes caches the theme variant the stars draw with, so a frame reuses
// one compile per palette.
var ratingThemes sync.Map // *ui.Theme -> *ui.Theme

// ratingTheme is the theme a rating's stars draw with: the window's, with the
// warning tone set to the accent for the filled stars. MyGo paints the stars
// itself, in the compiled theme's Warning and TextMuted, and offers no hook to
// change them; WinUI's RatingControl fills the chosen stars with
// AccentFillColorDefault and strokes the others with TextFillColorSecondary.
// Compile already maps TextSecondary to the base's TextMuted, so the empty
// stars keep WinUI's secondary tone; the accent also carries the hover tint
// the base draws as Warning.Alpha(0.6).
func ratingTheme(tk *theme.Tokens) *ui.Theme {
	c := ui.Current()
	base := c.Theme()
	if v, ok := ratingThemes.Load(base); ok {
		return v.(*ui.Theme)
	}
	variant := *tk
	variant.Warning = tk.Accent
	v := theme.Compile(variant)
	ratingThemes.Store(base, v)
	return v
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
	wrap := ui.Themed(func() *ui.Theme { return ratingTheme(theme.Of()) }).Style(s.NoShrink(true), s.Background(s.Transparent))
	wrap.Children(func() {
		r := ui.Rating(value, max)
		if p.Label != "" {
			r.Label(p.Label)
		}
	})
	return wrap
}
