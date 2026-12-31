package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// FindBar wraps MyGo's find bar as a kit control: a toolbar with a search
// field, the match count, previous and next buttons and Done, shown while
// *open is true. MyGo owns the field's focus and selection, Enter and
// Shift+Enter, Cmd+G / F3 stepping, Escape and Done closing, the count and the
// accessible names; the kit sets the bar's surface and the rule under it.
//
// The app finds: matches counts the matches of query, which the bar follows,
// and the app shows match current, from 0, which the bar keeps below the
// count. Call Focus on the returned element beside open.Set(true) so pressing
// the find shortcut again while the bar is open returns to its field with the
// query selected:
//
//	bar := vui.FindBar(finding, query, func() int { return len(found.Get()) }, match)
//	ui.Shortcut(ui.Cmd, ui.KeyF, func() {
//		finding.Set(true)
//		bar.Focus()
//	})
//
// A nil open, query or current signal, or a nil matches function, is a
// programming error and panics.
func FindBar(open *ui.Signal[bool], query *ui.Signal[string], matches func() int, current *ui.Signal[int]) *ui.FindBarElement {
	if open == nil {
		panic("vlenyui: FindBar needs a non-nil open signal")
	}
	if query == nil {
		panic("vlenyui: FindBar needs a non-nil query signal")
	}
	if matches == nil {
		panic("vlenyui: FindBar needs a non-nil matches function")
	}
	if current == nil {
		panic("vlenyui: FindBar needs a non-nil current signal")
	}
	bar := ui.FindBar(open, query, matches, current)
	return bar.Style(
		s.Width(s.Fill),
		s.Background(theme.Surface),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(theme.BorderHairline),
	)
}
