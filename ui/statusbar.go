package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// StatusBarProps is a status bar's frame. The zero value draws an unnamed
// band.
type StatusBarProps struct {
	// Label names the band's group for assistive technology. Empty leaves it
	// unnamed.
	Label string
}

// StatusBar draws the quiet band at the bottom edge; body fills it with the
// program's entries. The band is a frame, not a tally: what it says is the
// program's business. It keeps the first group at the leading edge and the
// last at the trailing edge, so the bar reads as the two halves a desktop
// status bar has: global state on one side, contextual state on the other.
//
// Build the entries with StatusItem, and put them in a StatusLeading or a
// StatusTrailing group. A body that mixes both without groups keeps its order
// and can push the trailing entries with StatusSpacer. The band takes the
// window's canvas, a hairline along its top edge and a fixed 28 height, so a
// busy page can never move it.
func StatusBar(p StatusBarProps, body func()) ui.Element {
	if body == nil {
		body = func() {}
	}
	band := ui.Row().Style(
		s.Height(StatusBarHeight), s.NoShrink(true), s.Width(s.Fill),
		s.Padding(0, statusBarPaddingX, 0, statusBarPaddingX),
		s.Gap(statusBarGap), s.Align(s.Center),
		materialBackground(theme.MaterialCanvas, s.Palette.Background),
		s.BorderWidth(1, 0, 0, 0), s.BorderColor(theme.BorderHairline),
	).Role(ui.RoleGroup)
	band = withLabel(band, p.Label)
	band.Children(body)
	return band
}

// StatusLeading is the group at the start of a status bar, for the state that
// belongs to the whole program: a connection, a branch, a problem count. Use
// it inside StatusBar's body. A nil body draws an empty group.
func StatusLeading(body func()) ui.Element {
	return statusGroup(false, body)
}

// StatusTrailing is the group at the far end of a status bar, for the
// contextual state that reads last: a cursor, an encoding, a language. The
// group takes the free room left by the leading group, so it stays at the
// trailing edge even when the bar has no leading entries. Use it inside
// StatusBar's body. A nil body draws an empty group.
func StatusTrailing(body func()) ui.Element {
	return statusGroup(true, body)
}

// statusGroup builds one edge group. A trailing group's automatic start
// margin pushes it to the far edge in either writing direction.
func statusGroup(trailing bool, body func()) ui.Element {
	if body == nil {
		body = func() {}
	}
	row := ui.Row().Style(s.Gap(statusBarGap), s.Align(s.Center), s.NoShrink(true))
	if trailing {
		row.Style(s.MarginStart(s.AutoMargin))
	}
	row.Children(body)
	return row
}

// StatusItemProps is one status entry beyond its text. The zero value is a
// quiet text-only entry.
type StatusItemProps struct {
	// Icon is the glyph before the text. A nil icon draws none. The glyph is
	// decorative; the entry's name still comes from its text or Label.
	Icon *ui.SVG
	// Tooltip is the tip shown while the pointer rests on the entry or the
	// keyboard focus reaches it, and the description assistive technology
	// reads. Empty takes a string text for a compact entry or one capped by
	// MaxWidth, so a short entry still explains itself; a function or signal
	// text has no fixed string to use, so give it a Tooltip when it needs one.
	Tooltip string
	// Label names the entry for assistive technology, overriding its text. An
	// empty label leaves the text as the name; an icon-only entry needs one.
	Label string
	// Tone is the meaning the entry carries. The neutral tone is the quiet
	// text color; the other tones take the message bar's foreground, as a
	// badge or a tag does. The entry's text must still say the state, since
	// color alone is not information.
	Tone Tone
	// Filled draws the tone's tinted fill behind the entry, for a problem that
	// has to catch the eye. The neutral tone fills with the subtle surface.
	Filled bool
	// Progress draws a turning spinner before the icon while the entry shows.
	// The spinner is visual; the text or Label must say what is running.
	Progress bool
	// Compact keeps only the icon, for a bar that is short of room. The text
	// stays the entry's accessible name; a string text also becomes its tip
	// when Tooltip is empty. A compact entry without an icon keeps its text,
	// since an empty entry has nothing to read or click.
	Compact bool
	// MaxWidth caps the text in DIPs and cuts its middle with an ellipsis.
	// Zero leaves the text uncapped. Use it for a path or another value that
	// may outgrow the bar; a string text becomes the tip when Tooltip is
	// empty.
	MaxWidth float32
	// HideBelow hides the entry while the window is narrower than this many
	// DIPs. Zero never hides it. Give the contextual entries a threshold, the
	// lowest importance first, so a narrow window drops them instead of
	// letting them run off the band.
	HideBelow float32
	// Disabled keeps the entry out of the pointer's and the keys' way and
	// draws it dimmed. It only applies to an entry with OnClick; an entry
	// without an action is information, not a disabled control.
	Disabled bool
	// DisabledTip explains a disabled entry. The kit puts it on a wrapper,
	// because a disabled base draws no tip of its own.
	DisabledTip string
	// OnClick makes the entry an action. A nil callback leaves it as
	// information, which keeps the full tone instead of a disabled control's
	// half opacity.
	OnClick func()
}

// StatusItem is one entry of a status bar: its text, an optional glyph, tone
// and action. text follows a function, signal, memo or async, so a value such
// as a cursor position updates without rebuilding the bar.
//
// An entry with OnClick is a button: it takes the focus, and a click, Enter or
// Space runs the action. An entry without one is information and takes no
// focus. Both keep the 24-high entry box and the quiet 12/18 text.
//
// The entry draws its icon and text in the tone's color. Filled adds the
// tone's tint, which keeps the text color readable while the entry stands out
// from the band. A nil icon, empty text and no Progress draw nothing, so a
// caller may build an entry conditionally without leaving a gap.
func StatusItem[V ui.StringValue](text V, p StatusItemProps) ui.Element {
	if p.Icon == nil && !p.Progress && stringIsEmpty(text) {
		return ui.Element{}
	}
	textString, _ := any(text).(string)
	tip := p.Tooltip
	if tip == "" && textString != "" && (p.Compact || p.MaxWidth > 0) {
		tip = textString
	}
	// build makes the entry under whatever parent is current. When there is a
	// disabled tip it must run inside DisabledTip's wrapper: a constructor
	// attaches to the current parent, so an entry built before the wrapper would
	// sit outside it and the tip would never reach the entry.
	build := func() ui.Element {
		bg, fg := statusItemColors(p)
		interactive := p.OnClick != nil
		var item ui.Element
		if interactive {
			item = ui.ButtonBase()
		} else {
			item = ui.Row()
		}
		item.Style(
			s.Height(statusBarItemHeight), s.PaddingX(statusItemPaddingX),
			s.Gap(statusItemGap), s.Align(s.Center), s.NoShrink(true),
			s.Radius(theme.RadiusSM),
		)
		if interactive {
			// The raised fill keeps the quiet text above the reading-contrast rule
			// while the pointer rests on it; the pressed fill is the control's,
			// darker than the hover, so the press reads and the text stays legible.
			item.Style(
				s.Cursor(s.CursorPointer), RowTransition,
				s.Hover(s.Background(theme.SurfaceRaised)),
				s.Pressed(s.Background(theme.ControlFillPressed)),
			)
		}
		if bg.A > 0 {
			item.Style(s.Background(bg))
		}
		switch {
		case p.Label != "":
			item.Label(p.Label)
		case p.Compact && !stringIsEmpty(text):
			// The visible text is gone, so the text names the icon. A function or
			// signal keeps the name in step with the value.
			item.Label(text)
		}
		item.Children(func() {
			if p.Progress {
				ui.Spinner().Style(
					s.Width(statusItemProgressSize), s.Height(statusItemProgressSize),
					s.TextColor(fg), s.NoShrink(true),
				).AccessHidden(true)
			}
			if p.Icon != nil {
				ui.Icon(p.Icon).Style(
					s.Width(statusItemGlyphSize), s.Height(statusItemGlyphSize),
					s.TextColor(fg), s.NoShrink(true),
				).AccessHidden(true)
			}
			if !p.Compact || p.Icon == nil {
				label := ui.Text(text).Style(
					s.FontSize(MetaSize), s.FixedLineHeight(MetaLine),
					s.FontFeatures("tnum"), s.TextColor(fg), s.SingleLine(true),
				)
				if p.MaxWidth > 0 {
					label.Style(s.MaxWidth(p.MaxWidth), s.MaxLines(1)).TruncateMiddle()
				}
			}
		})
		if interactive {
			item.Disabled(p.Disabled)
			item.OnClick(p.OnClick)
		}
		if p.HideBelow > 0 {
			item.Hidden(func() bool {
				return ui.Current().Size().Get().Width < p.HideBelow
			})
		}
		if p.Icon == nil && !p.Progress {
			// An empty static text returned above; a dynamic text that becomes
			// empty hides the entry, so it takes no room, as the documented
			// contract says.
			item = hideWhenEmpty(item, text)
		}
		return item
	}
	if p.Disabled && p.DisabledTip != "" {
		return DisabledTip(p.DisabledTip, build)
	}
	item := build()
	if tip != "" {
		Tooltip(item, tip)
	}
	return item
}

// statusItemColors picks an item's fill and foreground from its tone. The
// neutral tone, and one outside the set, stay quiet; a filled neutral entry
// takes the subtle surface. The roles resolve as the theme paints, so a
// runtime switch needs no rebuild.
func statusItemColors(p StatusItemProps) (bg, fg s.Color) {
	switch p.Tone {
	case ToneSuccess, ToneError, ToneWarning, ToneInfo:
		bg, fg = toneColorsOf(p.Tone)
		if !p.Filled {
			bg = s.Transparent
		}
		return bg, fg
	}
	fg = theme.TextTertiary
	if p.Filled {
		bg = theme.FillSubtle
	}
	return bg, fg
}

// StatusDivider separates two groups of status entries with a short vertical
// rule. It takes the separator role, so assistive technology reads it as one.
func StatusDivider() ui.Element {
	return ui.Box().Style(
		s.Width(statusDividerWidth), s.Height(statusDividerHeight),
		s.NoShrink(true), s.Background(theme.Border),
	).Role(ui.RoleSeparator)
}

// StatusSpacer is the expandable gap between groups of status entries. It is
// for a body that places entries without StatusLeading and StatusTrailing; the
// two groups already keep their own edges.
func StatusSpacer() ui.Element {
	return ui.Box().Style(s.Grow(1))
}
