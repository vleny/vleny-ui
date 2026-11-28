package uikit

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	lobeicon "github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/motion"
	"github.com/lobehub/lobe-mygo/pkg/overlay"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

// Divider draws a one pixel rule across the available width.
func Divider(c *ui.Context) {
	ui.Box(c).Height(1).Shrink(0).FillWidth().Background(c.Theme().Border)
}

// ColumnRule separates two groups of actions in a row: a short vertical rule
// with 12px of air on each side, so the groups read as blocks without adding a
// second gap.
func ColumnRule(c *ui.Context) {
	ui.Box(c).Width(1).Height(18).Shrink(0).
		Margin(0, 12, 0, 12).Background(c.Theme().Border)
}

// RowTone is the fill of a row a pointer or a choice can mark: the chosen row
// takes the stronger fill, so it always reads above the hovered one.
func RowTone(tk *theme.Tokens, selected, hovered bool) ui.Color {
	switch {
	case selected:
		return tk.FillSecondary
	case hovered:
		return tk.FillTertiary
	}
	return ui.Transparent
}

// RowIndicator is the 3px bar at the leading edge inside a chosen row. It is
// attached, so marking a row never moves the row's content, and it stays inside
// the row: the row padding keeps it off the icon.
func RowIndicator(c *ui.Context, tk *theme.Tokens) ui.Element {
	return ui.Box(c).Size(3, 16).Radius(tk.BorderRadiusXS).
		Attach(ui.AnchorLeft, ui.AnchorLeft).Background(tk.TextTertiary).
		IgnoreInput(true)
}

// RowTransition fades a row's fill as the pointer moves or the choice changes:
// quick enough to read at once, slow enough not to flash.
var RowTransition = ui.ElementTransition{
	Duration: 150 * time.Millisecond,
	Ease:     motion.EaseOut,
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
	overlay.Tooltip(c, wrap, tip, overlay.TooltipProps{})
	return el
}

// MessageKind is how loud a message bar is: its surface, text, edge and icon
// come from the theme tokens, so the same level reads the same on every page.
type MessageKind int

const (
	MessageInfo MessageKind = iota
	MessageSuccess
	MessageWarning
	MessageError
)

// MessageTone is the look of one message kind.
type MessageTone struct {
	BG, FG, Edge ui.Color
	icon         func() *ui.SVG
}

// MessageToneOf reads a message kind's look from the tokens.
func MessageToneOf(tk *theme.Tokens, kind MessageKind) MessageTone {
	switch kind {
	case MessageSuccess:
		return MessageTone{tk.SuccessBg, tk.Success, tk.SuccessBorder, lobeicon.CircleCheck}
	case MessageWarning:
		return MessageTone{tk.WarningBg, tk.Warning, tk.WarningBorder, lobeicon.TriangleAlert}
	case MessageError:
		return MessageTone{tk.ErrorBg, tk.Error, tk.ErrorBorder, lobeicon.CircleAlert}
	}
	return MessageTone{tk.InfoBg, tk.Info, tk.InfoBorder, lobeicon.Info}
}

// MessageBarProps is one message bar's geometry. Zero padding and height let the
// content decide, which keeps a strip and an inset line on the same helper.
type MessageBarProps struct {
	Kind     MessageKind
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
// a different color on another page.
func MessageBar(c *ui.Context, p MessageBarProps, body func(fg ui.Color)) ui.Element {
	tone := MessageToneOf(theme.TokensOf(c), p.Kind)
	bar := ui.Row(c).Shrink(0).FillWidth().Gap(8).
		Padding(p.PadY, p.PadX).Background(tone.BG)
	if p.Height > 0 {
		bar.Height(p.Height)
	}
	if p.Radius > 0 {
		bar.Radius(p.Radius)
	}
	if p.Center {
		bar.AlignItems(ui.Center)
	} else {
		bar.AlignItems(ui.Start)
	}
	bar.Children(func() {
		if !p.NoIcon {
			icon := p.Icon
			if icon == nil {
				icon = tone.icon()
			}
			size := p.IconSize
			if size == 0 {
				size = 14
			}
			ui.Icon(c, icon).FontSize(size).TextColor(tone.FG).Shrink(0)
		}
		body(tone.FG)
	})
	return bar
}

// PageFullWidth tells PageHeader to run to the page's edges, for a body that is
// a full-bleed grid rather than a centred text column.
const PageFullWidth float32 = 0

// PageHeader is the one title row of a page: 48 high, an optional guidance line
// beside the title, then a 1px rule. width is the body column the title lines
// up with; PageFullWidth follows a full-bleed body.
func PageHeader(c *ui.Context, width float32, title, subtitle string, actions func()) {
	t := c.Theme()
	head := func() {
		ui.Text(c, title).FontSize(PageTitleSize).FixedLineHeight(PageTitleLine).
			FontWeight(600).TextColor(TextStrong)
		if subtitle != "" {
			ui.Text(c, subtitle).FontSize(BodySize).FixedLineHeight(BodyLine).
				TextColor(t.TextMuted).MaxLines(1)
		}
		ui.Box(c).Grow(1)
		if actions != nil {
			actions()
		}
	}
	if width == PageFullWidth {
		ui.Row(c).Height(PageHeaderHeight).Shrink(0).FillWidth().
			PaddingX(PageSidePadding).Gap(12).AlignItems(ui.Center).Children(head)
	} else {
		ui.Row(c).Height(PageHeaderHeight).Shrink(0).FillWidth().
			Justify(ui.Center).Children(func() {
			ui.Row(c).Width(width).MaxWidthPercent(100).Height(PageHeaderHeight).
				PaddingX(PageSidePadding).Gap(12).AlignItems(ui.Center).Children(head)
		})
	}
	Divider(c)
}

// EllipsisText is one line of text that keeps its whole value in a tooltip when
// the line is narrower than the text. A zero width leaves the cap to the
// layout, for a field that grows with its row.
func EllipsisText(c *ui.Context, text string, width float32) ui.Element {
	e := ui.Text(c, text).MaxLines(1).TruncateMiddle()
	overlay.Tooltip(c, e, text, overlay.TooltipProps{})
	if width > 0 {
		e.MaxWidth(width)
	}
	return e
}

// PrimaryButton is the single main action of a region.
func PrimaryButton(c *ui.Context, label string) ui.Element {
	return action.Button(c, label, action.ButtonProps{
		Variant: action.Primary,
		Size:    theme.Middle,
	})
}

// SecondaryButton is a normal action.
func SecondaryButton(c *ui.Context, label string) ui.Element {
	return action.Button(c, label, action.ButtonProps{
		Variant: action.Default,
		Size:    theme.Middle,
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
	tk := theme.TokensOf(c)
	name := label
	if marked && markedName != "" {
		name += markedName
	}
	b := ui.ButtonBase(c).Shrink(0).Label(name)
	b.Children(func() {
		ui.Text(c, label).SingleLine()
		if marked {
			ui.Box(c).Size(6, 6).Radius(3).Background(tk.Warning)
		}
		Lucide(c, "chevron-down", 14, tk.TextTertiary)
	})
	return action.StyleButton(c, b, "", action.ButtonProps{
		Variant: action.Default,
		Size:    theme.Middle,
	})
}

// GhostButton is a borderless action; only the pointer fill marks it.
func GhostButton(c *ui.Context, label string) ui.Element {
	return GhostButtonColor(c, label, c.Theme().Text)
}

// SmallGhostButton is GhostButton at the small size, so it sits on a section
// title's line without making the header taller.
func SmallGhostButton(c *ui.Context, label string) ui.Element {
	return action.Button(c, label, action.ButtonProps{
		Variant: action.Text,
		Size:    theme.Small,
	})
}

// GhostButtonColor is GhostButton in a given text color, for destructive or
// warning actions that stay quiet until used.
func GhostButtonColor(c *ui.Context, label string, col ui.Color) ui.Element {
	return action.Button(c, label, action.ButtonProps{
		Variant: action.Text,
		Size:    theme.Middle,
	}).TextColor(col)
}

// DangerButton is a destructive action that is not yet confirmed.
func DangerButton(c *ui.Context, label string) ui.Element {
	return GhostButtonColor(c, label, c.Theme().Danger)
}

// DangerConfirmButton commits the destructive action itself. The red keeps its
// three states: the kit's primary hover would otherwise stop at one red and
// leave its light border on the dark fill.
func DangerConfirmButton(c *ui.Context, label string) ui.Element {
	tk := theme.TokensOf(c)
	b := action.Button(c, label, action.ButtonProps{
		Variant: action.Primary,
		Size:    theme.Middle,
	}).MinWidth(80)
	col := tk.Error
	switch {
	case b.Pressed():
		col = tk.ErrorActive
	case b.Hovered():
		col = tk.ErrorHover
	}
	return b.Background(col).Border(1, tk.ErrorBorder).TextColor(ui.Hex(PrimaryInk))
}

// MetricCard is one figure of an overview page: a large number, its name and a
// line of context. A card with an onClick is a link into the view behind the
// figure: it takes the focus, points at its destination and lights up on hover.
// A nil onClick keeps the plain card.
//
// Fluent 2 (D-032): a static card separates itself by fill, not by a stroke. A
// stroke is kept for state (selection, focus) and for panels floating over the
// picture, where the fill alone cannot tell the layer apart.
func MetricCard(c *ui.Context, value, label, note, tooltip string, onClick func()) {
	tk := theme.TokensOf(c)
	if onClick == nil {
		ui.Column(c).Grow(1).MinWidth(0).Height(120).Padding(20).Gap(4).
			Radius(tk.BorderRadiusLG).Background(tk.BgElevated).Children(func() {
			metricCardText(c, value, label, note)
		})
		return
	}
	card := ui.ButtonBase(c).Grow(1).Shrink(1).MinWidth(0).Height(120).Column().
		AlignItems(ui.Stretch).Justify(ui.Start).Padding(20).Gap(4).
		Radius(tk.BorderRadiusLG).Background(tk.BgElevated).Cursor(ui.CursorPointer).
		Transition(RowTransition)
	// A button is a leaf role, so its text children never reach assistive
	// technology: the name carries the figure and its context instead.
	name := value + " " + label
	if note != "" {
		name += "，" + note
	}
	card.Label(name)
	overlay.Tooltip(c, card, tooltip, overlay.TooltipProps{})
	if card.Hovered() {
		card.Background(tk.FillSecondary)
	}
	card.Children(func() {
		metricCardText(c, value, label, note)
	})
	if card.Clicked() {
		onClick()
	}
}

// metricCardText is the figure, name and context a MetricCard shows.
func metricCardText(c *ui.Context, value, label, note string) {
	tk := theme.TokensOf(c)
	ui.Text(c, value).FontSize(MetricSize).FixedLineHeight(MetricLine).
		FontWeight(600).FontFeatures("tnum").TextColor(tk.Text).SingleLine()
	ui.Text(c, label).FontSize(ControlTextSize).FixedLineHeight(ControlTextLine).
		TextColor(tk.Text)
	// A figure without context draws no note line, so the card carries only
	// what it has to say.
	if note != "" {
		ui.Text(c, note).FontSize(MetaSize).FixedLineHeight(MetaLine).
			TextColor(tk.TextSecondary).SingleLine()
	}
}

// Section is a borderless page section: its title, an optional note beside it, a
// 1px rule after 8, then the body after 20.
func Section(c *ui.Context, title, note string, body func()) {
	ui.Column(c).FillWidth().Gap(20).Children(func() {
		ui.Column(c).FillWidth().Gap(8).Children(func() {
			ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
				ui.Text(c, title).FontSize(TitleSize).FixedLineHeight(TitleLine).
					FontWeight(600).TextColor(TextStrong).Shrink(0)
				if note != "" {
					ui.Text(c, note).FontSize(MetaSize).FixedLineHeight(MetaLine).
						TextColor(c.Theme().TextMuted).MaxLines(1)
				}
			})
			Divider(c)
		})
		body()
	})
}

// IconButton is one icon action of a page head: a 32 box, a 16 glyph and the
// control corner. The kit rounds a block icon to 6, the card corner, and a head
// icon sits beside 32-high controls, so its corner follows them instead.
func IconButton(c *ui.Context, b ui.Element, svg *ui.SVG, p action.ActionIconProps) ui.Element {
	p.BlockSize = IconButtonSize
	p.GlyphSize = 16
	return action.StyleActionIcon(c, b, svg, p).Radius(theme.TokensOf(c).BorderRadius)
}

// Hint is secondary explanatory text.
func Hint(c *ui.Context, text string) ui.Element {
	return ui.Text(c, text).FontSize(MetaSize).FixedLineHeight(MetaLine).
		TextColor(c.Theme().TextMuted)
}

// The keycap's box follows the kit's small hotkey cap: 16 high, an 11px legend,
// a 4px corner and the tertiary fill, so a key drawn by the app reads the same
// as one drawn by the palette's display.Hotkey. KeycapWidth mirrors these
// metrics; change them together.
const (
	KeycapSize     float32 = 11
	KeycapPadX     float32 = 6
	KeycapHeight   float32 = 16
	KeycapMinWidth float32 = 16
)

// Keycap renders a keyboard key without relying on the system font's symbol
// coverage.
func Keycap(c *ui.Context, text string) ui.Element {
	tk := theme.TokensOf(c)
	return ui.Text(c, text).FontSize(KeycapSize).
		FontWeight(500).FixedLineHeight(KeycapHeight).
		TextColor(tk.TextSecondary).Background(tk.FillTertiary).
		Radius(tk.BorderRadius).
		Padding(0, KeycapPadX).MinWidth(KeycapMinWidth).Height(KeycapHeight).
		TextAlign(ui.Center)
}
