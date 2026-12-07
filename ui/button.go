package vlenyui

import (
	"math"

	"github.com/egoist/mygo/style"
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

// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
// buttonTransition fades a button's fill and border between pointer states.
// WinUI 3 gives a button's background a brush transition of 83 ms, so the
// surface answers the pointer faster than a row or a field does.
var buttonTransition = ui.ElementTransition{
	Duration: MotionFaster,
	Ease:     EaseStandard,
	Colors:   true,
}

// Button is a button showing label. Ask Clicked whether it was clicked; give
// it other content with Children and an empty label.
func Button(label string, p ButtonProps) ui.Element {
	return StyleButton(ui.ButtonBase(), label, p)
}

// StyleButton gives b, a button of any kind such as a menu trigger, the look
// of Button with label.
func StyleButton(b ui.Element, label string, p ButtonProps) ui.Element {
	tk := theme.Of()
	m, radius := buttonSize(tk, p.Size)

	b.Height(m.height).PaddingX(m.paddingX).Gap(buttonGap).Radius(radius).
		FontSize(m.fontSize).FontWeight(fontWeightMedium).
		Cursor(style.CursorPointer).Transition(buttonTransition)

	state := stateOf(b)
	bg, border, fg := buttonColors(tk, p.Variant, state)
	b.Background(bg).TextColor(fg)
	switch p.Variant {
	case Dashed:
		b.Border(1, tk.ControlStroke).BorderStyle(style.Dashed)
	case Default:
		b.Border(1, tk.ControlStroke)
		buttonEdge(b, tk, state)
	default:
		b.Border(1, border)
	}
	if p.Variant == Link {
		b.PaddingX(0)
	}

	if label != "" {
		b.Children(func() { ui.Text(label).Style(style.SingleLine(true)) })
	}
	return b
}

func buttonSize(tk *theme.Tokens, s Size) (buttonMetrics, float32) {
	switch s {
	case Small:
		return buttonMetrics{buttonHeightSmall, buttonPadXSmall, buttonTextSmall}, tk.RadiusSM
	case Large:
		return buttonMetrics{buttonHeightLarge, buttonPadXLarge, buttonTextLarge}, tk.RadiusSM
	default:
		return buttonMetrics{buttonHeightMiddle, buttonPadXMiddle, buttonTextMiddle}, tk.RadiusSM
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

func buttonColors(tk *theme.Tokens, v ButtonVariant, s buttonState) (bg, border, fg style.Color) {
	pick := func(rest, hover, active style.Color) style.Color {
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
		return pick(tk.FillSubtle, tk.Fill, tk.FillStrong), style.Transparent, tk.TextPrimary
	case Text:
		return pick(style.Transparent, tk.Fill, tk.FillStrong), style.Transparent, tk.TextPrimary
	case Link:
		return style.Transparent, style.Transparent, pick(tk.Primary, tk.PrimaryHover, tk.PrimaryHover)
	default:
		return pick(tk.ControlFill, tk.ControlFillHover, tk.ControlFillPressed),
			tk.ControlStroke, tk.TextPrimary
	}
}

// buttonEdgeFade is how far down a button the stronger stroke reaches before
// the default stroke takes over: about three DIPs of a 32-high button, the
// span WinUI's ControlElevationBorderBrush paints.
const buttonEdgeFade float32 = 0.1

// buttonEdge paints the raised control edge WinUI gives a button and a text
// field: the stronger stroke at the top fades to the default one, so the
// surface reads as lit without a second outline. A pressed button drops the
// gradient for the plain stroke.
func buttonEdge(b ui.Element, tk *theme.Tokens, s buttonState) ui.Element {
	if s == buttonActive {
		return b.BorderLinearGradient(edgeGradient(tk.ControlStroke, tk.ControlStroke, 0, 1))
	}
	return b.BorderLinearGradient(
		edgeGradient(tk.ControlStrokeStrong, tk.ControlStroke, 0, buttonEdgeFade))
}

func layer(base, top style.Color) style.Color {
	return base.Mix(style.RGB(top.R, top.G, top.B), float32(top.A)/255)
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
func ActionIcon(svg *ui.SVG, p ActionIconProps) ui.Element {
	return StyleActionIcon(ui.ButtonBase(), svg, p)
}

// StyleActionIcon gives b, a button of any kind such as a menu trigger, the
// look of ActionIcon with svg.
func StyleActionIcon(b ui.Element, svg *ui.SVG, p ActionIconProps) ui.Element {
	tk := theme.Of()
	box, radius, glyph := actionIconSize(tk, p.Size)
	if p.GlyphSize > 0 {
		glyph = p.GlyphSize
		box = p.GlyphSize * actionIconBoxRatio
		radius = float32(math.Floor(float64(box / actionIconRadiusDivisor)))
	}
	if p.BlockSize > 0 {
		box, radius = p.BlockSize, tk.RadiusMD
	}

	b.Size(box, box).Radius(radius).
		Cursor(style.CursorPointer).Transition(buttonTransition)
	if p.Title != "" {
		b.Label(p.Title)
		Tooltip(b, p.Title)
	}

	state := stateOf(b)
	bg, border, _ := buttonColors(tk, actionIconSurface(p.Variant), state)
	if p.Active {
		bg = actionIconActiveFill(tk, state)
	}
	b.Background(bg).Border(1, border).TextColor(actionIconGlyphColor(tk, p.Danger, state))

	b.Children(func() {
		// TODO(mygo 1.0): .FontSize(glyph) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Icon(svg).Style(style.FontSize(glyph))
	})
	return b
}

func actionIconSize(tk *theme.Tokens, s Size) (box, radius, glyph float32) {
	switch s {
	case Small:
		return actionIconBoxSmall, tk.RadiusSM, actionIconGlyphSmall
	case Large:
		return actionIconBoxLarge, tk.RadiusLG, actionIconGlyphLarge
	default:
		return actionIconBoxMiddle, tk.RadiusMD, actionIconGlyphMiddle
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

// actionIconActiveFill is the fill of a toggled or open action: it holds the
// hover step while at rest, and presses one step further.
func actionIconActiveFill(tk *theme.Tokens, s buttonState) style.Color {
	if s == buttonActive {
		return tk.FillStrong
	}
	return tk.Fill
}

func actionIconGlyphColor(tk *theme.Tokens, danger bool, s buttonState) style.Color {
	if danger {
		switch s {
		case buttonActive:
			return tk.ErrorActive
		case buttonHover:
			return tk.Error
		}
		return tk.Error.Alpha(dangerGlyphRestAlpha)
	}
	switch s {
	case buttonActive:
		return tk.TextPrimary
	case buttonHover:
		return tk.TextSecondary
	}
	return tk.TextTertiary
}
