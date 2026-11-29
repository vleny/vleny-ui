package vlenyui

import (
	"math"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// Size is a control's step on the kit's ladder.
type Size int

const (
	Middle Size = iota
	Small
	Large
)

// ButtonVariant picks a button's surface.
type ButtonVariant int

const (
	// Default sits on the container with a border.
	Default ButtonVariant = iota
	// Primary fills with the primary color.
	Primary
	Dashed
	Filled
	// Text and Link have no surface.
	Text
	Link
)

// ButtonProps is a button's look. The zero value is a normal action at the
// middle size.
type ButtonProps struct {
	Variant ButtonVariant
	Size    Size
}

type buttonMetrics struct {
	height, paddingX, fontSize float32
}

var buttonTransition = ui.ElementTransition{
	Duration: MotionFast,
	Ease:     EaseStandard,
	Colors:   true,
}

// Button is a button showing label. Ask Clicked whether it was clicked; give
// it other content with Children and an empty label.
func Button(c *ui.Context, label string, p ButtonProps) ui.Element {
	return StyleButton(c, ui.ButtonBase(c), label, p)
}

// StyleButton gives b, a button of any kind such as a menu trigger, the look
// of Button with label.
func StyleButton(c *ui.Context, b ui.Element, label string, p ButtonProps) ui.Element {
	tk := theme.Of(c)
	m, radius := buttonSize(tk, p.Size)

	b.Height(m.height).PaddingX(m.paddingX).Gap(ButtonGap).Radius(radius).
		FontSize(m.fontSize).FontWeight(FontWeightMedium).
		Cursor(ui.CursorPointer).Transition(buttonTransition)

	bg, border, fg := buttonColors(tk, p.Variant, stateOf(b))
	b.Background(bg).Border(1, border).TextColor(fg)
	switch p.Variant {
	case Dashed:
		b.BorderStyle(ui.BorderDashed)
	case Link:
		b.PaddingX(0)
	}

	if label != "" {
		b.Children(func() { ui.Text(c, label).SingleLine() })
	}
	return b
}

func buttonSize(tk *theme.Tokens, s Size) (buttonMetrics, float32) {
	switch s {
	case Small:
		return buttonMetrics{ButtonHeightSmall, ButtonPadXSmall, ButtonTextSmall}, tk.BorderRadiusSM
	case Large:
		return buttonMetrics{ButtonHeightLarge, ButtonPadXLarge, ButtonTextLarge}, tk.BorderRadius
	default:
		return buttonMetrics{ButtonHeightMiddle, ButtonPadXMiddle, ButtonTextMiddle}, tk.BorderRadiusSM
	}
}

type buttonState int

const (
	buttonRest buttonState = iota
	buttonHover
	buttonActive
)

func stateOf(e ui.Element) buttonState {
	switch {
	case e.Pressed():
		return buttonActive
	case e.Hovered():
		return buttonHover
	}
	return buttonRest
}

func buttonColors(tk *theme.Tokens, v ButtonVariant, s buttonState) (bg, border, fg ui.Color) {
	pick := func(rest, hover, active ui.Color) ui.Color {
		switch s {
		case buttonActive:
			return active
		case buttonHover:
			return hover
		}
		return rest
	}
	switch v {
	case Primary:
		col := pick(tk.Primary, tk.PrimaryHover, tk.PrimaryActive)
		return col, col, tk.PrimaryForeground
	case Filled:
		return pick(tk.FillTertiary, tk.FillSecondary, tk.Fill), ui.Transparent, tk.Text
	case Text:
		return pick(ui.Transparent, tk.FillSecondary, tk.FillSecondary), ui.Transparent, tk.Text
	case Link:
		return ui.Transparent, ui.Transparent, pick(tk.Primary, tk.PrimaryHover, tk.PrimaryHover)
	default:
		bg = pick(tk.BgContainer, layer(tk.BgContainer, tk.FillTertiary), layer(tk.BgContainer, tk.FillSecondary))
		border = tk.Border
		if s != buttonRest {
			border = tk.BorderHover(ButtonBorderHoverLift)
		}
		return bg, border, tk.Text
	}
}

func layer(base, top ui.Color) ui.Color {
	return base.Mix(ui.RGB(top.R, top.G, top.B), float32(top.A)/255)
}

// ActionIconVariant picks an icon button's surface.
type ActionIconVariant int

const (
	ActionIconBorderless ActionIconVariant = iota
	ActionIconFilled
	ActionIconOutlined
)

// ActionIconProps is an icon button's look. The zero value is a borderless
// button whose fill shows only on hover.
type ActionIconProps struct {
	Variant ActionIconVariant
	Size    Size
	// GlyphSize sets the glyph in DIPs; the box is 1.8 times it, rounded by a
	// sixth of the box, unless BlockSize sets the box.
	GlyphSize float32
	// BlockSize sets the box in DIPs, rounded by 6.
	BlockSize float32
	// Active keeps the hover fill, for a toggled or open state.
	Active bool
	// Danger colors the glyph with the error color.
	Danger bool
	// Title names the button for assistive technology and shows as its
	// tooltip.
	Title string
}

// ActionIcon is a button showing one icon.
func ActionIcon(c *ui.Context, svg *ui.SVG, p ActionIconProps) ui.Element {
	return StyleActionIcon(c, ui.ButtonBase(c), svg, p)
}

// StyleActionIcon gives b, a button of any kind such as a menu trigger, the
// look of ActionIcon with svg.
func StyleActionIcon(c *ui.Context, b ui.Element, svg *ui.SVG, p ActionIconProps) ui.Element {
	tk := theme.Of(c)
	box, radius, glyph := actionIconSize(tk, p.Size)
	if p.GlyphSize > 0 {
		glyph = p.GlyphSize
		box = p.GlyphSize * ActionIconBoxRatio
		radius = float32(math.Floor(float64(box / ActionIconRadiusDivisor)))
	}
	if p.BlockSize > 0 {
		box, radius = p.BlockSize, tk.BorderRadiusMD
	}

	b.Size(box, box).Radius(radius).
		Cursor(ui.CursorPointer).Transition(buttonTransition)
	if p.Title != "" {
		b.Label(p.Title)
		Tooltip(c, b, p.Title)
	}

	state := stateOf(b)
	bg, border, _ := buttonColors(tk, actionIconSurface(p.Variant), state)
	if p.Active {
		bg = actionIconActiveFill(tk, p.Variant, state)
	}
	b.Background(bg).Border(1, border).TextColor(actionIconGlyphColor(tk, p.Danger, state))

	b.Children(func() { ui.Icon(c, svg).FontSize(glyph) })
	return b
}

func actionIconSize(tk *theme.Tokens, s Size) (box, radius, glyph float32) {
	switch s {
	case Small:
		return ActionIconBoxSmall, tk.BorderRadiusSM, ActionIconGlyphSmall
	case Large:
		return ActionIconBoxLarge, tk.BorderRadiusLG, ActionIconGlyphLarge
	default:
		return ActionIconBoxMiddle, tk.BorderRadiusMD, ActionIconGlyphMiddle
	}
}

func actionIconSurface(v ActionIconVariant) ButtonVariant {
	switch v {
	case ActionIconFilled:
		return Filled
	case ActionIconOutlined:
		return Default
	}
	return Text
}

func actionIconActiveFill(tk *theme.Tokens, v ActionIconVariant, s buttonState) ui.Color {
	switch {
	case v == ActionIconFilled && s == buttonActive:
		return tk.Fill
	case v == ActionIconOutlined && s != buttonRest:
		return tk.Fill
	}
	return tk.FillSecondary
}

func actionIconGlyphColor(tk *theme.Tokens, danger bool, s buttonState) ui.Color {
	if danger {
		switch s {
		case buttonActive:
			return tk.ErrorActive
		case buttonHover:
			return tk.Error
		}
		return tk.Error.Alpha(DangerGlyphRestAlpha)
	}
	switch s {
	case buttonActive:
		return tk.Text
	case buttonHover:
		return tk.TextSecondary
	}
	return tk.TextTertiary
}
