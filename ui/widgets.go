package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// Divider draws a one pixel rule across the available width.
func Divider() {
	ui.Box().Style(s.Height(ruleHeight), s.NoShrink(true), s.Width(s.Fill), s.Background(s.Palette.Border))
}

// ColumnRule separates two groups of actions in a row: a short vertical rule
// with 12px of air on each side, so the groups read as blocks without adding a
// second gap.
func ColumnRule() {
	ui.Box().Style(s.Width(columnRuleWidth), s.Height(ColumnRuleHeight), s.NoShrink(true), s.Margin(0, columnRuleGap, 0, columnRuleGap), s.Background(s.Palette.Border))
}

// themed returns attributes read from the current theme each time it changes.
// The palette names the standard roles, but a token outside it (a subtle
// fill, a tone's edge) needs its value at paint time. A state's attributes
// must be constants, so a function property cannot go inside s.Hover or
// s.Pressed: the whole bundle, states included, is rebuilt in a Dynamic
// binding, which re-reads theme.Of when the theme does.
func themed(fn func(tk *theme.Tokens) s.Attr) s.Attr {
	return s.Dynamic(func() s.Attr { return fn(theme.Of()) })
}

// rowTone is the fill of a row a pointer or a choice can mark: the chosen row
// takes the stronger fill, so it always reads above the hovered one.
func rowTone(tk *theme.Tokens, selected, hovered bool) s.Color {
	switch {
	case selected:
		return tk.AccentSubtle
	case hovered:
		return tk.FillSubtle
	}
	return s.Transparent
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

// messageToneOf reads a tone's message surface from the tokens: the tinted
// fill and edge are extra tokens, read where the theme is current. A bar
// always carries a message, so the neutral tone draws as information.
func messageToneOf(tk *theme.Tokens, tone Tone) messageTone {
	fg, icon := messageToneMark(tone)
	switch tone {
	case ToneSuccess:
		return messageTone{tk.SuccessSubtle, fg, tk.SuccessBorder, icon}
	case ToneWarning:
		return messageTone{tk.WarningSubtle, fg, tk.WarningBorder, icon}
	case ToneError:
		return messageTone{tk.ErrorSubtle, fg, tk.ErrorBorder, icon}
	}
	return messageTone{tk.InfoSubtle, fg, tk.InfoBorder, icon}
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
		themed(func(tk *theme.Tokens) s.Attr {
			tone := messageToneOf(tk, p.Tone)
			radius := p.Radius
			if radius <= 0 {
				radius = tk.RadiusSM
			}
			return s.Of(s.Background(tone.BG), s.BorderColor(tone.Edge), s.Radius(radius))
		}))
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

// PrimaryButton is the single main action of a region.
func PrimaryButton(label string) ui.Element {
	return Button(label, ButtonProps{
		Variant: Primary,
		Size:    Middle,
	})
}

// SecondaryButton is a normal action.
func SecondaryButton(label string) ui.Element {
	return Button(label, ButtonProps{
		Variant: Default,
		Size:    Middle,
	})
}

// PickerButton opens a list of choices. It carries a chevron so the button
// reads as a menu, not as an action that does something on its own.
func PickerButton(label string) ui.Element {
	return PickerButtonMarked(label, false, "")
}

// PickerButtonMarked is PickerButton with a small dot when the choice behind it
// changes what the page shows. The dot survives at a glance; markedName carries
// the same fact for a reader, in the program's own words, and is appended to
// the accessible name only when marked.
func PickerButtonMarked(label string, marked bool, markedName string) ui.Element {
	name := label
	if marked && markedName != "" {
		name += markedName
	}
	b := ui.ButtonBase().Style(s.NoShrink(true)).Label(name)
	b.Children(func() {
		ui.Text(label).Style(s.SingleLine(true))
		if marked {
			ui.Box().Style(s.Width(pickerMarkSize), s.Height(pickerMarkSize), s.Radius(pickerMarkSize/2), s.Background(s.Palette.Warning))
		}
		// The tertiary text role has no palette entry, so the glyph reads it
		// through a function property of its own.
		ui.Icon(Icon("chevron-down")).Style(
			s.Width(pickerGlyphSize),
			s.Height(pickerGlyphSize),
			s.TextColor(func() s.Color { return theme.Of().TextTertiary }),
		)
	})
	return StyleButton(b, "", ButtonProps{
		Variant: Default,
		Size:    Middle,
	})
}

// GhostButton is a borderless action; only the pointer fill marks it.
func GhostButton(label string) ui.Element {
	return GhostButtonColor(label, s.Palette.Text)
}

// SmallGhostButton is GhostButton at the small size, so it sits on a section
// title's line without making the header taller.
func SmallGhostButton(label string) ui.Element {
	return Button(label, ButtonProps{
		Variant: Text,
		Size:    Small,
	})
}

// GhostButtonColor is GhostButton in a given text color, for destructive or
// warning actions that stay quiet until used.
func GhostButtonColor(label string, col s.Color) ui.Element {
	return Button(label, ButtonProps{
		Variant: Text,
		Size:    Middle,
	}).Style(s.TextColor(col))
}

// DangerButton is a destructive action that is not yet confirmed.
func DangerButton(label string) ui.Element {
	return GhostButtonColor(label, s.Palette.Danger)
}

// DangerConfirmButton commits the destructive action itself. The red keeps its
// three states: the kit's primary hover would otherwise stop at one red and
// leave its light border on the dark fill.
func DangerConfirmButton(label string) ui.Element {
	return Button(label, ButtonProps{
		Variant: Primary,
		Size:    Middle,
	}).Style(
		s.MinWidth(dangerButtonMinWidth),
		s.BorderWidth(1),
		// The three fills are extra tokens, not palette roles, so the whole
		// set, hover and pressed included, is rebuilt when the theme changes.
		themed(func(tk *theme.Tokens) s.Attr {
			return s.Of(
				s.Background(tk.ErrorFill),
				s.BorderColor(tk.ErrorFill),
				s.TextColor(tk.ErrorOnFill),
				s.Hover(s.Background(tk.ErrorFillHover), s.BorderColor(tk.ErrorFillHover)),
				s.Pressed(s.Background(tk.ErrorFillActive), s.BorderColor(tk.ErrorFillActive)),
			)
		}),
	)
}

// IconButton is one icon action of a page head: a 32 box, a 16 glyph and the
// control corner. The kit rounds a block icon to 6, the card corner, and a head
// icon sits beside 32-high controls, so its corner follows them instead.
func IconButton(b ui.Element, svg *ui.SVG, p ActionIconProps) ui.Element {
	p.BlockSize = iconButtonSize
	p.GlyphSize = iconButtonGlyphSize
	return StyleActionIcon(b, svg, p).Style(s.Radius(theme.Of().RadiusSM))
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
		// The subtle fill is an extra token, so the corner built from the same
		// palette is read with it when the theme changes.
		themed(func(tk *theme.Tokens) s.Attr {
			return s.Of(s.Background(tk.FillSubtle), s.Radius(tk.RadiusSM))
		}),
	)
}
