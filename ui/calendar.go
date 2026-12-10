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
func Calendar(date *ui.Signal[time.Time], p CalendarProps) ui.Element {
	if date == nil {
		panic("vlenyui: Calendar needs a non-nil date pointer")
	}
	panel := ui.Column().Style(s.NoShrink(true), s.Padding(CalendarPadding), s.BorderWidth(1), s.Radius(theme.RadiusLG),
		s.Background(theme.SurfaceRaised), s.BorderColor(theme.Border))
	if p.Label != "" {
		panel.Role(ui.RoleGroup).Label(p.Label)
	}
	panel.Children(func() {
		calendarGrid(date, p)
	})
	return panel
}

// calendarGrid makes the bare month grid a Calendar wraps: MyGo owns the grid,
// the keys, the month buttons and the accessible table, and the kit adds its
// browse mode. DateField puts the same grid inside its own popover panel, so
// the calendar needs no second panel there.
func calendarGrid(date *ui.Signal[time.Time], p CalendarProps) *ui.CalendarElement {
	cal := ui.Calendar(date)
	if p.Browse {
		cal.Browse()
	}
	return cal
}
