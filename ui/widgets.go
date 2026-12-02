package vlenyui

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// Divider draws a one pixel rule across the available width.
func Divider(c *ui.Context) {
	ui.Box(c).Height(ruleHeight).Shrink(0).FillWidth().Background(theme.Of(c).Border)
}

// ColumnRule separates two groups of actions in a row: a short vertical rule
// with 12px of air on each side, so the groups read as blocks without adding a
// second gap.
func ColumnRule(c *ui.Context) {
	ui.Box(c).Width(columnRuleWidth).Height(ColumnRuleHeight).Shrink(0).
		Margin(0, columnRuleGap, 0, columnRuleGap).Background(theme.Of(c).Border)
}

// rowTone is the fill of a row a pointer or a choice can mark: the chosen row
// takes the stronger fill, so it always reads above the hovered one.
func rowTone(tk *theme.Tokens, selected, hovered bool) ui.Color {
	switch {
	case selected:
		return tk.AccentSubtle
	case hovered:
		return tk.FillSubtle
	}
	return ui.Transparent
}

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
func DisabledTip(c *ui.Context, tip string, control func() ui.Element) ui.Element {
	if tip == "" {
		return control()
	}
	wrap := ui.Row(c).Shrink(0)
	var el ui.Element
	wrap.Children(func() { el = control() })
	Tooltip(c, wrap, tip)
	return el
}

// messageTone is the look of one tone on a message surface.
type messageTone struct {
	BG, FG, Edge ui.Color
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

// MessageBar draws the shared message surface: the kind's fill, edge, icon and
// tone; body adds the message and its actions. The editor banners, the recent
// list's issue line and the export status all use it, so a severity never picks
// a different color on another page. It owns no open state; a bar the user can
// close, whose height animates, is InfoBar.
func MessageBar(c *ui.Context, p MessageBarProps, body func(fg ui.Color)) ui.Element {
	return messageBar(c, p, body, nil)
}

// messageBar is MessageBar with trailing drawn after body in the same row, for
// a control that puts an action of its own at the bar's edge.
func messageBar(c *ui.Context, p MessageBarProps, body, trailing func(fg ui.Color)) ui.Element {
	tk := theme.Of(c)
	tone := messageToneOf(tk, p.Tone)
	// Win11's InfoBar: a tinted fill inside a one-pixel edge of the same tone,
	// with the small control corner. The edge is what keeps a tinted strip
	// from dissolving into a card of a similar tone.
	bar := ui.Row(c).Shrink(0).FillWidth().Gap(messageBarGap).
		Padding(p.PadY, p.PadX).Background(tone.BG).Border(1, tone.Edge)
	if p.Height > 0 {
		bar.Height(p.Height)
	}
	radius := p.Radius
	if radius <= 0 {
		radius = tk.RadiusSM
	}
	bar.Radius(radius)
	if p.Center {
		bar.AlignItems(ui.Center)
	} else {
		bar.AlignItems(ui.Start)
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
			ui.Icon(c, icon).FontSize(size).TextColor(tone.FG).Shrink(0)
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
func EllipsisText(c *ui.Context, text string, width float32) ui.Element {
	e := ui.Text(c, text).MaxLines(1).TruncateMiddle()
	Tooltip(c, e, text)
	if width > 0 {
		e.MaxWidth(width)
	}
	return e
}

// PrimaryButton is the single main action of a region.
func PrimaryButton(c *ui.Context, label string) ui.Element {
	return Button(c, label, ButtonProps{
		Variant: Primary,
		Size:    Middle,
	})
}

// SecondaryButton is a normal action.
func SecondaryButton(c *ui.Context, label string) ui.Element {
	return Button(c, label, ButtonProps{
		Variant: Default,
		Size:    Middle,
	})
}

// PickerButton opens a list of choices. It carries a chevron so the button
// reads as a menu, not as an action that does something on its own.
func PickerButton(c *ui.Context, label string) ui.Element {
	return PickerButtonMarked(c, label, false, "")
}

// PickerButtonMarked is PickerButton with a small dot when the choice behind it
// changes what the page shows. The dot survives at a glance; markedName carries
// the same fact for a reader, in the program's own words, and is appended to
// the accessible name only when marked.
func PickerButtonMarked(c *ui.Context, label string, marked bool, markedName string) ui.Element {
	tk := theme.Of(c)
	name := label
	if marked && markedName != "" {
		name += markedName
	}
	b := ui.ButtonBase(c).Shrink(0).Label(name)
	b.Children(func() {
		ui.Text(c, label).SingleLine()
		if marked {
			ui.Box(c).Size(pickerMarkSize, pickerMarkSize).Radius(pickerMarkSize / 2).
				Background(tk.Warning)
		}
		Lucide(c, "chevron-down", pickerGlyphSize, tk.TextTertiary)
	})
	return StyleButton(c, b, "", ButtonProps{
		Variant: Default,
		Size:    Middle,
	})
}

// GhostButton is a borderless action; only the pointer fill marks it.
func GhostButton(c *ui.Context, label string) ui.Element {
	return GhostButtonColor(c, label, theme.Of(c).TextPrimary)
}

// SmallGhostButton is GhostButton at the small size, so it sits on a section
// title's line without making the header taller.
func SmallGhostButton(c *ui.Context, label string) ui.Element {
	return Button(c, label, ButtonProps{
		Variant: Text,
		Size:    Small,
	})
}

// GhostButtonColor is GhostButton in a given text color, for destructive or
// warning actions that stay quiet until used.
func GhostButtonColor(c *ui.Context, label string, col ui.Color) ui.Element {
	return Button(c, label, ButtonProps{
		Variant: Text,
		Size:    Middle,
	}).TextColor(col)
}

// DangerButton is a destructive action that is not yet confirmed.
func DangerButton(c *ui.Context, label string) ui.Element {
	return GhostButtonColor(c, label, theme.Of(c).Error)
}

// DangerConfirmButton commits the destructive action itself. The red keeps its
// three states: the kit's primary hover would otherwise stop at one red and
// leave its light border on the dark fill.
func DangerConfirmButton(c *ui.Context, label string) ui.Element {
	tk := theme.Of(c)
	b := Button(c, label, ButtonProps{
		Variant: Primary,
		Size:    Middle,
	}).MinWidth(dangerButtonMinWidth)
	col := tk.ErrorFill
	switch {
	case b.Pressed():
		col = tk.ErrorFillActive
	case b.Hovered():
		col = tk.ErrorFillHover
	}
	return b.Background(col).Border(1, col).TextColor(tk.ErrorOnFill)
}

// IconButton is one icon action of a page head: a 32 box, a 16 glyph and the
// control corner. The kit rounds a block icon to 6, the card corner, and a head
// icon sits beside 32-high controls, so its corner follows them instead.
func IconButton(c *ui.Context, b ui.Element, svg *ui.SVG, p ActionIconProps) ui.Element {
	p.BlockSize = iconButtonSize
	p.GlyphSize = iconButtonGlyphSize
	return StyleActionIcon(c, b, svg, p).Radius(theme.Of(c).RadiusSM)
}

// mutedText is the kit's secondary copy at one type step, wrapping when wrap
// is set.
func mutedText(c *ui.Context, text string, size, line float32, wrap bool) ui.Element {
	e := ui.Text(c, text).FontSize(size).FixedLineHeight(line).
		TextColor(theme.Of(c).TextSecondary)
	if wrap {
		e.Wrap()
	}
	return e
}

// Hint is secondary explanatory text.
func Hint(c *ui.Context, text string) ui.Element {
	return mutedText(c, text, MetaSize, MetaLine, false)
}

// Keycap renders a keyboard key without relying on the system font's symbol
// coverage.
func Keycap(c *ui.Context, text string) ui.Element {
	tk := theme.Of(c)
	return ui.Text(c, text).FontSize(keycapSize).
		FontWeight(fontWeightMedium).FixedLineHeight(keycapHeight).
		TextColor(tk.TextSecondary).Background(tk.FillSubtle).
		Radius(tk.RadiusSM).
		Padding(0, keycapPadX).MinWidth(keycapMinWidth).Height(keycapHeight).
		TextAlign(ui.Center)
}
