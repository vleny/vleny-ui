package vlenyui

import (
	"time"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// DateFieldProps is a date field's name, state and width. The zero value is
// an enabled date field sized to its date.
type DateFieldProps struct {
	// Width sets the field's width in DIPs. Zero leaves it the width of its
	// date and calendar icon, with the shared control padding.
	Width float32
	// Disabled blocks the field, its keys and its calendar.
	Disabled bool
	// Label names the field for assistive technology. An empty label leaves
	// the date shown as its name.
	Label string
}

// DateField edits *date through a trigger showing the date in the user's
// regional format, opening a calendar in the kit's popover below it: a click,
// Enter, Space or Down opens it, the arrows move the calendar's cursor, Enter
// or Space picks the day under it, Page Up and Page Down move by months, and
// Escape closes. MyGo owns the calendar grid, the keys and the accessible
// table; the kit owns the trigger, the popover's surface and where the focus
// goes: a pointer opening leaves the focus on the trigger, while one from the
// keyboard puts it on the calendar, so the calendar's focus ring shows only
// when the keys are what move it. The date is written back keeping its time of
// day and location.
//
// A nil date pointer is a programming error and panics.
func DateField(date *ui.Signal[time.Time], p DateFieldProps) ui.Element {
	if date == nil {
		panic("vlenyui: DateField needs a non-nil date pointer")
	}
	c := ui.Current()
	tk := theme.Snapshot()
	m := inputMetrics(tk)
	open := ui.NewSignal(false)
	// byKeys says the trigger opened the calendar from the keyboard: then the
	// calendar takes the focus, as the keys are expected to move it.
	byKeys := ui.NewSignal(false)
	shown := dateFieldText(c, date)

	trig := ui.ButtonBase().
		Style(s.Height(m.height), s.Gap(selectGap), s.Align(s.Center), s.Cursor(s.CursorPointer)).
		Role(ui.RolePopUpButton).
		Disabled(p.Disabled).
		HasPopup(ui.PopupDialog).
		Expanded(open)
	trig.Label(func() string {
		if p.Label != "" {
			return p.Label
		}
		return shown()
	})
	trig.Value(shown)
	controlBox(trig, tk, m, controlSurfaceRaised)
	trig.Style(triggerFillStates())
	fieldEdgeOpen(trig, tk, open, false)
	trig = withWidth(trig, p.Width)
	trig.Children(func() {
		ui.Text(shown).Style(s.SingleLine(true), s.Grow(1))
		ui.Icon(Icon("calendar")).
			Style(s.Width(selectGlyphSize), s.Height(selectGlyphSize), s.TextColor(theme.Icon), s.NoShrink(true)).
			AccessHidden(true)
	})
	trig.OnClick(func() {
		byKeys.Set(false)
		open.Update(func(v bool) bool { return !v })
	})
	trig.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods == 0 && (k.Key == ui.KeyEnter || k.Key == ui.KeySpace || k.Key == ui.KeyDown) {
			byKeys.Set(true)
			open.Set(true)
			return true
		}
		return false
	})

	if !p.Disabled {
		ui.PopoverBase(trig, open, func(panel ui.Element) {
			// The calendar brings its own breathing room; the panel is sized to
			// the month grid instead of the popover width range.
			pm := popoverMetrics(tk)
			pm.padding, pm.minWidth, pm.maxWidth = CalendarPadding, 0, 0
			applyPanel(panel, pm)
			panel.Style(s.Margin(popoverGap, 0, 0, 0))
			if p.Label != "" {
				panel.Label(p.Label)
			}
			panel.Children(func() {
				cal := calendarGrid(date, CalendarProps{Browse: true})
				cal.OnChoose(func(time.Time) { open.Set(false) })
				// The effect runs when the panel opens and again when the trigger
				// shows the calendar to the keys while it is already open.
				ui.Effect(func() {
					if byKeys.Get() {
						cal.Focus()
					}
				})
			})
		})
	}
	return trig
}

// dateFieldText writes the date as the field shows it: the user's regional
// short date, as "11/4/2026" in the United States. The result is a binding, so
// the text follows the date and the region.
func dateFieldText(c *ui.Context, date *ui.Signal[time.Time]) func() string {
	return func() string {
		r := c.Region().Get()
		return i18n.FormatDate(r.FormatLocale(c.Locale()), date.Get(), i18n.DateOptions{Skeleton: "yMd"})
	}
}
