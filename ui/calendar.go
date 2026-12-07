package vlenyui

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// CalendarProps is a calendar's name and mode. The zero value is an unnamed
// calendar that chooses the day the user picks.
type CalendarProps struct {
	// Label names the calendar's group for assistive technology; the month
	// grid keeps its own month and year name.
	Label string
	// Browse lets the keys and the month buttons move without choosing a day,
	// as a calendar in a popover that closes on a choice needs. A click still
	// chooses.
	Browse bool
}

// Calendar is a month's calendar choosing *date, in the window's language,
// with weeks starting on the region's first day. A click chooses a day, the
// arrows move among days, Page Up and Page Down or the buttons move by months,
// and Home and End go to the month's first and last day.
//
// MyGo owns the grid, the keys, the month navigation, the focus and the
// accessible table; the kit gives the standalone grid the raised surface a
// calendar needs on a page, since the base draws no panel of its own. Label
// wraps the grid in a named group rather than renaming the month table, so
// assistive technology still reads the month and year.
//
// A nil date pointer is a programming error and panics.
func Calendar(date *time.Time, p CalendarProps) ui.Element {
	if date == nil {
		panic("vlenyui: Calendar needs a non-nil date pointer")
	}
	tk := theme.Of()
	// TODO(mygo 1.0): .Background(tk.SurfaceRaised) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(tk.Border) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Radius(tk.RadiusLG) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	panel := ui.Column().Style(s.NoShrink(true), s.Padding(CalendarPadding), s.Background(tk.SurfaceRaised), s.BorderWidth(1), s.BorderColor(tk.Border), s.Radius(tk.RadiusLG))
	if p.Label != "" {
		panel.Role(ui.RoleGroup).Label(p.Label)
	}
	panel.Children(func() {
		cal := ui.Calendar(date)
		if p.Browse {
			cal.Browse()
		}
	})
	return panel
}
