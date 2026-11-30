package vlenyui

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// Divider draws a one pixel rule across the available width.
func Divider(c *ui.Context) {
	ui.Box(c).Height(RuleHeight).Shrink(0).FillWidth().Background(theme.Of(c).Border)
}

// ColumnRule separates two groups of actions in a row: a short vertical rule
// with 12px of air on each side, so the groups read as blocks without adding a
// second gap.
func ColumnRule(c *ui.Context) {
	ui.Box(c).Width(ColumnRuleWidth).Height(ColumnRuleHeight).Shrink(0).
		Margin(0, ColumnRuleGap, 0, ColumnRuleGap).Background(theme.Of(c).Border)
}

// RowTone is the fill of a row a pointer or a choice can mark: the chosen row
// takes the stronger fill, so it always reads above the hovered one.
func RowTone(tk *theme.Tokens, selected, hovered bool) ui.Color {
	switch {
	case selected:
		return tk.AccentSubtle
	case hovered:
		return tk.FillSubtle
	}
	return ui.Transparent
}

// RowIndicator is the short accent pill at the leading edge inside a chosen
// row, as Win11's navigation view draws its selection.
// It is attached, so marking a row never moves the row's content, and it stays
// inside the row: the row padding keeps it off the icon.
func RowIndicator(c *ui.Context, tk *theme.Tokens) ui.Element {
	return ui.Box(c).Size(RowIndicatorWidth, RowIndicatorHeight).Radius(tk.RadiusXS).
		Attach(ui.AnchorLeft, ui.AnchorLeft).Background(tk.Accent).
		IgnoreInput(true)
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
	icon         *ui.SVG
}

// MessageToneOf reads a message kind's look from the tokens.
func MessageToneOf(tk *theme.Tokens, kind MessageKind) MessageTone {
	switch kind {
	case MessageSuccess:
		return MessageTone{tk.SuccessSubtle, tk.Success, tk.SuccessBorder, Icon("circle-check")}
	case MessageWarning:
		return MessageTone{tk.WarningSubtle, tk.Warning, tk.WarningBorder, Icon("triangle-alert")}
	case MessageError:
		return MessageTone{tk.ErrorSubtle, tk.Error, tk.ErrorBorder, Icon("circle-alert")}
	}
	return MessageTone{tk.InfoSubtle, tk.Info, tk.InfoBorder, Icon("info")}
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
	tk := theme.Of(c)
	tone := MessageToneOf(tk, p.Kind)
	// Win11's InfoBar: a tinted fill inside a one-pixel edge of the same tone,
	// with the small control corner. The edge is what keeps a tinted strip
	// from dissolving into a card of a similar tone.
	bar := ui.Row(c).Shrink(0).FillWidth().Gap(MessageBarGap).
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
				size = MessageIconSize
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

// PageHeader is the one title row of a page: the title, an optional guidance
// line, and the air below it. It draws no rule, as Win11's page headers do not;
// the page's spacing groups the header with its body. width is the body column
// the title lines up with; PageFullWidth follows a full-bleed body.
func PageHeader(c *ui.Context, width float32, title, subtitle string, actions func()) {
	tk := theme.Of(c)
	head := func() {
		ui.Row(c).FillWidth().Gap(PageHeaderGap).AlignItems(ui.Center).Children(func() {
			ui.Text(c, title).FontSize(PageTitleSize).FixedLineHeight(PageTitleLine).
				FontWeight(FontWeightSemibold).TextColor(tk.TextPrimary).SingleLine()
			ui.Box(c).Grow(1)
			if actions != nil {
				actions()
			}
		})
		if subtitle != "" {
			ui.Text(c, subtitle).FontSize(BodySize).FixedLineHeight(BodyLine).
				TextColor(tk.TextSecondary).MaxLines(1)
		}
	}
	if width == PageFullWidth {
		ui.Column(c).Height(PageHeaderHeight).Shrink(0).FillWidth().
			PaddingX(PageSidePadding).Justify(ui.Center).Gap(PageHeaderStackGap).Children(head)
	} else {
		ui.Row(c).Height(PageHeaderHeight).Shrink(0).FillWidth().
			Justify(ui.Center).Children(func() {
			ui.Column(c).Width(width).MaxWidthPercent(100).Height(PageHeaderHeight).
				PaddingX(PageSidePadding).Justify(ui.Center).Gap(PageHeaderStackGap).Children(head)
		})
	}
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
			ui.Box(c).Size(PickerMarkSize, PickerMarkSize).Radius(PickerMarkSize / 2).
				Background(tk.Warning)
		}
		Lucide(c, "chevron-down", PickerGlyphSize, tk.TextTertiary)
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
	}).MinWidth(DangerButtonMinWidth)
	col := tk.ErrorFill
	switch {
	case b.Pressed():
		col = tk.ErrorFillActive
	case b.Hovered():
		col = tk.ErrorFillHover
	}
	return b.Background(col).Border(1, col).TextColor(tk.ErrorOnFill)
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
	tk := theme.Of(c)
	if onClick == nil {
		ui.Column(c).Grow(1).MinWidth(0).Height(MetricCardHeight).
			Padding(MetricCardPadding).Gap(MetricCardGap).
			Radius(tk.RadiusLG).Background(tk.SurfaceRaised).
			Border(1, tk.BorderHairline).Children(func() {
			metricCardText(c, value, label, note)
		})
		return
	}
	card := ui.ButtonBase(c).Grow(1).Shrink(1).MinWidth(0).Height(MetricCardHeight).Column().
		AlignItems(ui.Stretch).Justify(ui.Start).
		Padding(MetricCardPadding).Gap(MetricCardGap).
		Radius(tk.RadiusLG).Background(tk.SurfaceRaised).
		Border(1, tk.BorderHairline).Cursor(ui.CursorPointer).
		Transition(RowTransition)
	// A button is a leaf role, so its text children never reach assistive
	// technology: the name carries the figure and its context instead.
	name := value + " " + label
	if note != "" {
		name += " " + note
	}
	card.Label(name)
	Tooltip(c, card, tooltip)
	if card.Hovered() {
		card.Background(layer(tk.SurfaceRaised, tk.Fill))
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
	tk := theme.Of(c)
	ui.Text(c, value).FontSize(MetricSize).FixedLineHeight(MetricLine).
		FontWeight(FontWeightSemibold).FontFeatures("tnum").TextColor(tk.TextPrimary).SingleLine()
	ui.Text(c, label).FontSize(ControlTextSize).FixedLineHeight(ControlTextLine).
		TextColor(tk.TextPrimary)
	// A figure without context draws no note line, so the card carries only
	// what it has to say.
	if note != "" {
		ui.Text(c, note).FontSize(MetaSize).FixedLineHeight(MetaLine).
			TextColor(tk.TextSecondary).SingleLine()
	}
}

// Section is a borderless page section: its title with an optional note beside
// it, then the body, separated by spacing alone.
func Section(c *ui.Context, title, note string, body func()) {
	tk := theme.Of(c)
	ui.Column(c).FillWidth().Gap(SectionGap).Children(func() {
		ui.Column(c).FillWidth().Gap(SectionHeaderGap).Children(func() {
			ui.Row(c).FillWidth().Gap(SectionTitleGap).AlignItems(ui.Center).Children(func() {
				ui.Text(c, title).FontSize(TitleSize).FixedLineHeight(TitleLine).
					FontWeight(FontWeightSemibold).TextColor(tk.TextPrimary).Shrink(0)
				if note != "" {
					ui.Text(c, note).FontSize(MetaSize).FixedLineHeight(MetaLine).
						TextColor(tk.TextSecondary).MaxLines(1)
				}
			})
		})
		body()
	})
}

// IconButton is one icon action of a page head: a 32 box, a 16 glyph and the
// control corner. The kit rounds a block icon to 6, the card corner, and a head
// icon sits beside 32-high controls, so its corner follows them instead.
func IconButton(c *ui.Context, b ui.Element, svg *ui.SVG, p ActionIconProps) ui.Element {
	p.BlockSize = IconButtonSize
	p.GlyphSize = IconButtonGlyphSize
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
	return ui.Text(c, text).FontSize(KeycapSize).
		FontWeight(FontWeightMedium).FixedLineHeight(KeycapHeight).
		TextColor(tk.TextSecondary).Background(tk.FillSubtle).
		Radius(tk.RadiusSM).
		Padding(0, KeycapPadX).MinWidth(KeycapMinWidth).Height(KeycapHeight).
		TextAlign(ui.Center)
}
