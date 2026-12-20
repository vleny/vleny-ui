package vlenyui

import (
	"math"

	s "github.com/egoist/mygo/style"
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

// buttonTransition fades a button's fill and border between pointer states.
// WinUI 3 gives a button's background a brush transition of 83 ms, so the
// surface answers the pointer faster than a row or a field does.
var buttonTransition = ui.Animate(&ui.Transition{
	Animation: ui.Animation{Duration: MotionFaster, Ease: EaseStandard},
	Colors:    true,
})

// Button is a button showing label. Register a handler with OnClick; give it
// other content with Children and an empty label. label may be a string, a
// function, a signal, a memo or an async: the text follows it.
func Button[V ui.StringValue](label V, p ButtonProps) ui.Element {
	return StyleButton(ui.ButtonBase(), label, p)
}

// StyleButton gives b, a button of any kind such as a menu trigger, the look
// of Button with label.
func StyleButton[V ui.StringValue](b ui.Element, label V, p ButtonProps) ui.Element {
	m, radius := buttonSize(p.Size)

	b.Style(
		s.Height(m.height), s.PaddingX(m.paddingX), s.Gap(buttonGap), s.Radius(radius),
		s.FontSize(m.fontSize), s.FontWeight(fontWeightMedium),
		buttonTransition,
	)
	b.Style(buttonLook(p.Variant))
	if p.Variant == Link {
		b.Style(s.PaddingX(0), s.Cursor(s.CursorPointer))
	}

	if !stringIsEmpty(label) {
		b.Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
	}
	return hitRounded(doubleFocusRing(b, radius), radius)
}

// buttonLook is a button's fill, ink and edge in every pointer state. The
// colors are package roles: Palette tokens or LightDark pairs, so the bundle
// stays constant and resolves as the theme paints.
func buttonLook(v ButtonVariant) s.Attr {
	restBG, restBorder, restFG := buttonColors(v, buttonRest)
	hoverBG, hoverBorder, hoverFG := buttonColors(v, buttonHover)
	activeBG, activeBorder, activeFG := buttonColors(v, buttonActive)
	attrs := []s.Attr{
		s.Background(restBG), s.TextColor(restFG), s.BorderColor(restBorder),
		s.Hover(s.Background(hoverBG), s.TextColor(hoverFG), s.BorderColor(hoverBorder)),
		s.Pressed(s.Background(activeBG), s.TextColor(activeFG), s.BorderColor(activeBorder)),
	}
	switch v {
	case Dashed:
		attrs = append(attrs, s.BorderWidth(1), s.BorderStyle(s.Dashed))
	case Default:
		attrs = append(attrs,
			s.BorderWidth(1),
			ui.BorderGradient(edgeGradient(theme.ControlStrokeStrong, theme.ControlStroke, 0, buttonEdgeFade)),
			s.Pressed(ui.BorderGradient(edgeGradient(theme.ControlStroke, theme.ControlStroke, 0, 1))),
		)
	default:
		attrs = append(attrs, s.BorderWidth(1))
	}
	return s.Of(attrs...)
}

func buttonSize(size Size) (buttonMetrics, float32) {
	switch size {
	case Small:
		return buttonMetrics{buttonHeightSmall, buttonPadXSmall, buttonTextSmall}, theme.RadiusSM
	case Large:
		return buttonMetrics{buttonHeightLarge, buttonPadXLarge, buttonTextLarge}, theme.RadiusSM
	default:
		return buttonMetrics{buttonHeightMiddle, buttonPadXMiddle, buttonTextMiddle}, theme.RadiusSM
	}
}

type buttonState int

const (
	buttonRest buttonState = iota
	buttonHover
	buttonActive
)

func buttonColors(v ButtonVariant, state buttonState) (bg, border, fg s.Color) {
	pick := func(rest, hover, active s.Color) s.Color {
		switch state {
		case buttonActive:
			return active
		case buttonHover:
			return hover
		}
		return rest
	}
	switch v {
	case Primary:
		col := pick(theme.Primary, theme.PrimaryHover, theme.PrimaryActive)
		return col, col, theme.PrimaryForeground
	case Filled:
		return pick(theme.FillSubtle, theme.Fill, theme.FillStrong), s.Transparent, theme.TextPrimary
	case Text:
		return pick(s.Transparent, theme.Fill, theme.FillStrong), s.Transparent, theme.TextPrimary
	case Link:
		// A link keeps the accent ink in every state and answers the pointer
		// with the same fill ladder as Text, so the hover and press read as a
		// link being touched, not as a surface appearing.
		return pick(s.Transparent, theme.Fill, theme.FillStrong), s.Transparent,
			pick(theme.Primary, theme.PrimaryHover, theme.PrimaryActive)
	default:
		return pick(theme.ControlFill, theme.ControlFillHover, theme.ControlFillPressed),
			theme.ControlStroke, theme.TextPrimary
	}
}

// buttonEdgeFade is how far down a button the stronger stroke reaches before
// the default stroke takes over: about three DIPs of a 32-high button, the
// span WinUI's ControlElevationBorderBrush paints.
const buttonEdgeFade float32 = 0.1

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
	// HitSlop grows the pointer target past the box by this many DIPs on every
	// side, so a small button is easier to hit; layout and paint stay the box's.
	HitSlop float32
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
	box, radius, glyph := actionIconSize(p.Size)
	if p.GlyphSize > 0 {
		glyph = p.GlyphSize
		box = p.GlyphSize * actionIconBoxRatio
		radius = float32(math.Floor(float64(box / actionIconRadiusDivisor)))
	}
	if p.BlockSize > 0 {
		box, radius = p.BlockSize, theme.RadiusMD
	}

	b.Style(s.Width(box), s.Height(box), s.Radius(radius),
		buttonTransition)
	if p.HitSlop > 0 {
		b.Style(s.HitSlop(p.HitSlop))
	}
	if p.Title != "" {
		b.Label(p.Title)
		Tooltip(b, p.Title)
	}

	b.Style(actionIconLook(p))

	b.Children(func() {
		ui.Icon(svg).Style(s.FontSize(glyph))
	})
	return hitRoundedSlop(doubleFocusRing(b, radius), radius, p.HitSlop)
}

// actionIconLook is the icon button's fill, edge and ink in every pointer
// state, held or not.
func actionIconLook(p ActionIconProps) s.Attr {
	surface := actionIconSurface(p.Variant)
	fill := func(state buttonState) s.Color {
		return actionIconFill(p.Variant, p.Active, state)
	}
	border := func(state buttonState) s.Color {
		_, edge, _ := buttonColors(surface, state)
		return edge
	}
	return s.Of(
		s.Background(fill(buttonRest)), s.BorderColor(border(buttonRest)),
		s.TextColor(actionIconGlyphColor(p.Danger, buttonRest)),
		s.BorderWidth(1),
		s.Hover(
			s.Background(fill(buttonHover)),
			s.BorderColor(border(buttonHover)),
			s.TextColor(actionIconGlyphColor(p.Danger, buttonHover)),
		),
		s.Pressed(
			s.Background(fill(buttonActive)),
			s.BorderColor(border(buttonActive)),
			s.TextColor(actionIconGlyphColor(p.Danger, buttonActive)),
		),
	)
}

func actionIconSize(size Size) (box, radius, glyph float32) {
	switch size {
	case Small:
		return actionIconBoxSmall, theme.RadiusSM, actionIconGlyphSmall
	case Large:
		return actionIconBoxLarge, theme.RadiusLG, actionIconGlyphLarge
	default:
		return actionIconBoxMiddle, theme.RadiusMD, actionIconGlyphMiddle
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

// actionIconFill is an icon button's fill in one pointer state, held on when
// active. A dynamic active state outside ActionIconProps uses it too.
func actionIconFill(v ActionIconVariant, active bool, state buttonState) s.Color {
	bg, _, _ := buttonColors(actionIconSurface(v), state)
	if active {
		bg = actionIconActiveFill(state)
	}
	return bg
}

// actionIconActiveFill is the fill of a toggled or open action: it holds the
// hover step while at rest, and presses one step further.
func actionIconActiveFill(state buttonState) s.Color {
	if state == buttonActive {
		return theme.FillStrong
	}
	return theme.Fill
}

func actionIconGlyphColor(danger bool, state buttonState) s.Color {
	if danger {
		switch state {
		case buttonActive:
			return theme.ErrorActive
		case buttonHover:
			return theme.Error
		}
		return theme.Error.Alpha(dangerGlyphRestAlpha)
	}
	switch state {
	case buttonActive:
		return theme.TextPrimary
	case buttonHover:
		return theme.TextSecondary
	}
	return theme.TextTertiary
}
