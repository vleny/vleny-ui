package vlenyui

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// Divider draws a one pixel rule across the available width.
func Divider() {
	// TODO(mygo 1.0): .Background(theme.Of().Border) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Style(s.Height(ruleHeight), s.NoShrink(true), s.Width(s.Fill), s.Background(theme.Of().Border))
}

// ColumnRule separates two groups of actions in a row: a short vertical rule
// with 12px of air on each side, so the groups read as blocks without adding a
// second gap.
func ColumnRule() {
	// TODO(mygo 1.0): .Background(theme.Of().Border) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Style(s.Width(columnRuleWidth), s.Height(ColumnRuleHeight), s.NoShrink(true), s.Margin(0, columnRuleGap, 0, columnRuleGap), s.Background(theme.Of().Border))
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

// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
// RowTransition fades a row's fill as the pointer moves or the choice changes:
// quick enough to read at once, slow enough not to flash.
var RowTransition = ui.ElementTransition{
	Duration: MotionFast,
	Ease:     EaseOut,
	Colors:   true,
}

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

// messageToneOf reads a tone's message surface from the tokens. A bar always
// carries a message, so the neutral tone draws as information.
func messageToneOf(tk *theme.Tokens, tone Tone) messageTone {
	switch tone {
	case ToneSuccess:
		return messageTone{tk.SuccessSubtle, tk.Success, tk.SuccessBorder, Icon("circle-check")}
	case ToneWarning:
		return messageTone{tk.WarningSubtle, tk.Warning, tk.WarningBorder, Icon("triangle-alert")}
	case ToneError:
		return messageTone{tk.ErrorSubtle, tk.Error, tk.ErrorBorder, Icon("circle-alert")}
	}
	return messageTone{tk.InfoSubtle, tk.Info, tk.InfoBorder, Icon("info")}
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
	tk := theme.Of()
	tone := messageToneOf(tk, p.Tone)
	// Win11's InfoBar: a tinted fill inside a one-pixel edge of the same tone,
	// with the small control corner. The edge is what keeps a tinted strip
	// from dissolving into a card of a similar tone.
	// TODO(mygo 1.0): .Padding(p.PadY) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(tone.BG) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(tone.Edge) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	bar := ui.Row().Style(s.NoShrink(true), s.Width(s.Fill), s.Gap(messageBarGap), s.Padding(p.PadY, p.PadX), s.Background(tone.BG), s.BorderWidth(1), s.BorderColor(tone.Edge))
	if p.Height > 0 {
		// TODO(mygo 1.0): .Height is an attribute now: put s.Height(…) in the element's Style, given a signal or a function of the state
		bar.Height(p.Height)
	}
	radius := p.Radius
	if radius <= 0 {
		radius = tk.RadiusSM
	}
	// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
	bar.Radius(radius)
	if p.Center {
		// TODO(mygo 1.0): .AlignItems is an attribute now: put s.AlignItems(…) in the element's Style, given a signal or a function of the state
		bar.AlignItems(s.Center)
	} else {
		// TODO(mygo 1.0): .AlignItems is an attribute now: put s.AlignItems(…) in the element's Style, given a signal or a function of the state
		bar.AlignItems(s.Start)
	}
	bar.Children(func() {
		if !p.NoIcon {
			icon := p.Icon
			if icon == nil {
				icon = tone.icon
			}
			size := p.IconSize
			if size == 0 {
				size = messageIconSize
			}
			// TODO(mygo 1.0): .FontSize(size) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(tone.FG) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Icon(icon).Style(s.FontSize(size), s.TextColor(tone.FG), s.NoShrink(true))
		}
		if body != nil {
			body(tone.FG)
		}
		if trailing != nil {
			trailing(tone.FG)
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
		// TODO(mygo 1.0): .MaxWidth is an attribute now: put s.MaxWidth(…) in the element's Style, given a signal or a function of the state
		e.MaxWidth(width)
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
	tk := theme.Of()
	name := label
	if marked && markedName != "" {
		name += markedName
	}
	b := ui.ButtonBase().Style(s.NoShrink(true)).Label(name)
	b.Children(func() {
		ui.Text(label).Style(s.SingleLine(true))
		if marked {
			// TODO(mygo 1.0): .Background(tk.Warning) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Size(pickerMarkSize, pickerMarkSize).Style(s.Radius(pickerMarkSize/2), s.Background(tk.Warning))
		}
		Lucide("chevron-down", pickerGlyphSize, tk.TextTertiary)
	})
	return StyleButton(b, "", ButtonProps{
		Variant: Default,
		Size:    Middle,
	})
}

// GhostButton is a borderless action; only the pointer fill marks it.
func GhostButton(label string) ui.Element {
	return GhostButtonColor(label, theme.Of().TextPrimary)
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
	return GhostButtonColor(label, theme.Of().Error)
}

// DangerConfirmButton commits the destructive action itself. The red keeps its
// three states: the kit's primary hover would otherwise stop at one red and
// leave its light border on the dark fill.
func DangerConfirmButton(label string) ui.Element {
	tk := theme.Of()
	b := Button(label, ButtonProps{
		Variant: Primary,
		Size:    Middle,
	}).Style(s.MinWidth(dangerButtonMinWidth))
	col := tk.ErrorFill
	// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	switch {
	case b.Pressed():
		col = tk.ErrorFillActive
	case b.Hovered():
		col = tk.ErrorFillHover
	}
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	return b.Background(col).Border(1, col).TextColor(tk.ErrorOnFill)
}

// IconButton is one icon action of a page head: a 32 box, a 16 glyph and the
// control corner. The kit rounds a block icon to 6, the card corner, and a head
// icon sits beside 32-high controls, so its corner follows them instead.
func IconButton(b ui.Element, svg *ui.SVG, p ActionIconProps) ui.Element {
	p.BlockSize = iconButtonSize
	p.GlyphSize = iconButtonGlyphSize
	// TODO(mygo 1.0): .Radius(theme.Of().RadiusSM) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return StyleActionIcon(b, svg, p).Style(s.Radius(theme.Of().RadiusSM))
}

// mutedText is the kit's secondary copy at one type step, wrapping when wrap
// is set.
func mutedText(text string, size, line float32, wrap bool) ui.Element {
	// TODO(mygo 1.0): .TextColor(theme.Of().TextSecondary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	e := ui.Text(text).Style(s.FontSize(size), s.FixedLineHeight(line), s.TextColor(theme.Of().TextSecondary))
	if wrap {
		// TODO(mygo 1.0): .Wrap is an attribute now: put s.Wrap(…) in the element's Style, given a signal or a function of the state
		e.Wrap()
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
	tk := theme.Of()
	// TODO(mygo 1.0): .TextColor(tk.TextSecondary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(tk.FillSubtle) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Radius(tk.RadiusSM) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Text(text).Style(s.FontSize(keycapSize), s.FontWeight(s.Weight(
		fontWeightMedium)), s.FixedLineHeight(keycapHeight), s.TextColor(tk.TextSecondary), s.Background(tk.FillSubtle), s.Radius(tk.RadiusSM), s.Padding(0, keycapPadX), s.MinWidth(keycapMinWidth), s.Height(keycapHeight), s.TextAlign(s.Center))
}
