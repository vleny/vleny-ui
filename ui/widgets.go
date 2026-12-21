package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// Divider draws a one pixel rule across the available width, carrying the
// separator role so assistive technology reads it as one.
func Divider() ui.Element {
	return ui.Divider().Style(s.Height(ruleHeight), s.NoShrink(true), s.Width(s.Fill), s.Background(s.Palette.Border))
}

// ColumnRule separates two groups of actions in a row: a short vertical rule
// with 12px of air on each side, so the groups read as blocks without adding a
// second gap. It returns the rule.
func ColumnRule() ui.Element {
	return ui.Box().Style(s.Width(columnRuleWidth), s.Height(ColumnRuleHeight), s.NoShrink(true), s.Margin(0, columnRuleGap, 0, columnRuleGap), s.Background(s.Palette.Border))
}

// RowTransition fades a row's fill as the pointer moves or the choice changes:
// quick enough to read at once, slow enough not to flash. Give it to a row
// with .Style(RowTransition): a transition is a style attribute in 1.0.
var RowTransition = ui.Animate(&ui.Transition{
	Animation: ui.Animation{Duration: MotionFast, Ease: EaseOut},
	Colors:    true,
})

// DisabledTip puts a disabled control's explanation on a shrink-wrapped row
// around it. The kit draws no tooltip for a disabled element itself, and the
// wrapper keeps the control's size and place.
func DisabledTip(tip string, control func() ui.Element) ui.Element {
	if tip == "" {
		return control()
	}
	wrap := ui.Row().Style(s.NoShrink(true))
	var el ui.Element
	wrap.Children(func() { el = control() })
	Tooltip(wrap, tip)
	return el
}

// messageTone is the look of one tone on a message surface.
type messageTone struct {
	BG, FG, Edge s.Color
	icon         *ui.SVG
}

// messageToneOf reads a tone's message surface from the package roles: the
// tinted fill and edge resolve as the theme paints. A bar always carries a
// message, so the neutral tone draws as information.
func messageToneOf(tone Tone) messageTone {
	fg, icon := messageToneMark(tone)
	switch tone {
	case ToneSuccess:
		return messageTone{theme.SuccessSubtle, fg, theme.SuccessBorder, icon}
	case ToneWarning:
		return messageTone{theme.WarningSubtle, fg, theme.WarningBorder, icon}
	case ToneError:
		return messageTone{theme.ErrorSubtle, fg, theme.ErrorBorder, icon}
	}
	return messageTone{theme.InfoSubtle, fg, theme.InfoBorder, icon}
}

// messageToneMark is the part of a tone that does not need the theme's values:
// its text color is a palette role, resolved as it paints, and its icon is the
// same in every theme.
func messageToneMark(tone Tone) (s.Color, *ui.SVG) {
	switch tone {
	case ToneSuccess:
		return s.Palette.Success, Icon("circle-check")
	case ToneWarning:
		return s.Palette.Warning, Icon("triangle-alert")
	case ToneError:
		return s.Palette.Danger, Icon("circle-alert")
	}
	return s.Palette.Accent, Icon("info")
}

// messageBarSurface is a bar's tinted fill, same-tone edge and corner. The
// roles resolve as the theme paints, so the bundle stays constant.
func messageBarSurface(p MessageBarProps) s.Attr {
	tone := messageToneOf(p.Tone)
	radius := p.Radius
	if radius <= 0 {
		radius = theme.RadiusSM
	}
	return s.Of(s.Background(tone.BG), s.BorderColor(tone.Edge), s.Radius(radius))
}

// MessageBarProps is one message bar's geometry. Zero padding and height let the
// content decide, which keeps a strip and an inset line on the same helper.
type MessageBarProps struct {
	// Tone is the bar's severity, drawn with the same color roles as a badge
	// or a tag. The neutral tone draws as information, since a bar always
	// carries a message.
	Tone     Tone
	Icon     *ui.SVG
	NoIcon   bool
	IconSize float32
	Height   float32
	PadX     float32
	PadY     float32
	Radius   float32
	Center   bool
}

// MessageBar draws the shared message surface: the tone's fill, edge and icon;
// body adds the message and its actions. The editor banners, the recent
// list's issue line and the export status all use it, so a severity never picks
// a different color on another page. It owns no open state; a bar the user can
// close, whose height animates, is InfoBar.
func MessageBar(p MessageBarProps, body func(fg s.Color)) ui.Element {
	return messageBar(p, body, nil)
}

// messageBar is MessageBar with trailing drawn after body in the same row, for
// a control that puts an action of its own at the bar's edge.
func messageBar(p MessageBarProps, body, trailing func(fg s.Color)) ui.Element {
	fg, toneIcon := messageToneMark(p.Tone)
	// Win11's InfoBar: a tinted fill inside a one-pixel edge of the same tone,
	// with the small control corner. The edge is what keeps a tinted strip
	// from dissolving into a card of a similar tone.
	align := s.Start
	if p.Center {
		align = s.Center
	}
	bar := ui.Row().Style(s.NoShrink(true), s.Width(s.Fill), s.Gap(messageBarGap), s.Padding(p.PadY, p.PadX), s.BorderWidth(1), s.Align(align),
		messageBarSurface(p))
	if p.Height > 0 {
		bar.Style(s.Height(p.Height))
	}
	bar.Children(func() {
		if !p.NoIcon {
			icon := p.Icon
			if icon == nil {
				icon = toneIcon
			}
			size := p.IconSize
			if size == 0 {
				size = messageIconSize
			}
			ui.Icon(icon).Style(s.FontSize(size), s.TextColor(fg), s.NoShrink(true))
		}
		if body != nil {
			body(fg)
		}
		if trailing != nil {
			trailing(fg)
		}
	})
	return bar
}

// EllipsisText is one line of text that keeps its whole value in a tooltip when
// the line is narrower than the text. A zero width leaves the cap to the
// layout, for a field that grows with its row.
func EllipsisText(text string, width float32) ui.Element {
	e := ui.Text(text).Style(s.MaxLines(1)).TruncateMiddle()
	Tooltip(e, text)
	if width > 0 {
		e.Style(s.MaxWidth(width))
	}
	return e
}

// stringIsEmpty reports whether v, a string property, is the empty string. A
// function, signal, memo or async is never treated as empty: it may carry text
// later.
func stringIsEmpty[V ui.StringValue](v V) bool {
	text, ok := any(v).(string)
	return ok && text == ""
}

// hideWhenEmpty hides e while v's text reads empty, for a value that may
// change. A plain string already took the caller's zero-element fast path, so
// this adds a binding only to a function, signal, memo or async.
func hideWhenEmpty[V ui.StringValue](e ui.Element, v V) ui.Element {
	if _, ok := any(v).(string); ok {
		return e
	}
	read := stringReader(v)
	return e.Hidden(func() bool { return read() == "" })
}

// PrimaryButton is the single main action of a region.
func PrimaryButton[V ui.StringValue](label V) ui.Element {
	return Button(label, ButtonProps{
		Variant: Primary,
		Size:    Middle,
	})
}

// SecondaryButton is a normal action.
func SecondaryButton[V ui.StringValue](label V) ui.Element {
	return Button(label, ButtonProps{
		Variant: Default,
		Size:    Middle,
	})
}

// PickerButton opens a list of choices. It carries a chevron so the button
// reads as a menu, not as an action that does something on its own.
func PickerButton[V ui.StringValue](label V) ui.Element {
	return PickerButtonMarked(label, false, "")
}

// PickerButtonMarked is PickerButton with a small dot when the choice behind it
// changes what the page shows. The dot survives at a glance; markedName carries
// the same fact for a reader, in the program's own words, and is appended to
// the accessible name only when marked.
func PickerButtonMarked[V ui.StringValue](label V, marked bool, markedName string) ui.Element {
	b := ui.ButtonBase().Style(s.NoShrink(true))
	if marked && markedName != "" {
		read := stringReader(label)
		b.Label(func() string { return read() + markedName })
	} else {
		b.Label(label)
	}
	b.Children(func() {
		ui.Text(label).Style(s.SingleLine(true))
		if marked {
			ui.Box().Style(s.Width(pickerMarkSize), s.Height(pickerMarkSize), s.Radius(pickerMarkSize/2), s.Background(s.Palette.Warning))
		}
		// The tertiary text role has no palette entry; the package role
		// resolves it by appearance as it paints.
		ui.Icon(Icon("chevron-down")).Style(
			s.Width(pickerGlyphSize),
			s.Height(pickerGlyphSize),
			s.TextColor(theme.TextTertiary),
		)
	})
	return StyleButton(b, "", ButtonProps{
		Variant: Default,
		Size:    Middle,
	})
}

// GhostButton is a borderless action; only the pointer fill marks it.
func GhostButton[V ui.StringValue](label V) ui.Element {
	return GhostButtonColor(label, s.Palette.Text)
}

// SmallGhostButton is GhostButton at the small size, so it sits on a section
// title's line without making the header taller.
func SmallGhostButton[V ui.StringValue](label V) ui.Element {
	return Button(label, ButtonProps{
		Variant: Text,
		Size:    Small,
	})
}

// GhostButtonColor is GhostButton in a given text color, for destructive or
// warning actions that stay quiet until used.
func GhostButtonColor[V ui.StringValue](label V, col s.Color) ui.Element {
	return Button(label, ButtonProps{
		Variant: Text,
		Size:    Middle,
	}).Style(s.TextColor(col))
}

// DangerButton is a destructive action that is not yet confirmed.
func DangerButton[V ui.StringValue](label V) ui.Element {
	return GhostButtonColor(label, s.Palette.Danger)
}

// DangerConfirmButton commits the destructive action itself. The red keeps its
// three states: the kit's primary hover would otherwise stop at one red and
// leave its light border on the dark fill.
func DangerConfirmButton[V ui.StringValue](label V) ui.Element {
	return Button(label, ButtonProps{
		Variant: Primary,
		Size:    Middle,
	}).Style(
		s.MinWidth(dangerButtonMinWidth),
		s.BorderWidth(1),
		// The destructive fill and its pointer states are package roles, so
		// they resolve as the theme paints with no binding.
		s.Of(
			s.Background(theme.ErrorFill),
			s.BorderColor(theme.ErrorFill),
			s.TextColor(theme.ErrorOnFill),
			s.Hover(s.Background(theme.ErrorFillHover), s.BorderColor(theme.ErrorFillHover)),
			s.Pressed(s.Background(theme.ErrorFillActive), s.BorderColor(theme.ErrorFillActive)),
		),
	)
}

// IconButton is one icon action of a page head: a 32 box, a 16 glyph and the
// control corner. The kit rounds a block icon to 6, the card corner, and a head
// icon sits beside 32-high controls, so its corner follows them instead.
func IconButton(b ui.Element, svg *ui.SVG, p ActionIconProps) ui.Element {
	p.BlockSize = iconButtonSize
	p.GlyphSize = iconButtonGlyphSize
	return StyleActionIcon(b, svg, p).Style(s.Radius(theme.RadiusSM))
}

// mutedText is the kit's secondary copy at one type step, wrapping when wrap
// is set.
func mutedText(text string, size, line float32, wrap bool) ui.Element {
	e := ui.Text(text).Style(s.FontSize(size), s.FixedLineHeight(line), s.TextColor(s.Palette.TextMuted))
	if wrap {
		e.Style(s.Wrap(true))
	}
	return e
}

// Hint is secondary explanatory text.
func Hint(text string) ui.Element {
	return mutedText(text, MetaSize, MetaLine, false)
}

// Keycap renders a keyboard key without relying on the system font's symbol
// coverage.
func Keycap(text string) ui.Element {
	return ui.Text(text).Style(
		s.FontSize(keycapSize),
		s.FontWeight(s.Weight(fontWeightMedium)),
		s.FixedLineHeight(keycapHeight),
		s.TextColor(s.Palette.TextMuted),
		s.Padding(0, keycapPadX),
		s.MinWidth(keycapMinWidth),
		s.Height(keycapHeight),
		s.TextAlign(s.Center),
		s.Background(theme.FillSubtle), s.Radius(theme.RadiusSM),
	)
}
