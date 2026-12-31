package theme

import (
	s "github.com/egoist/mygo/style"
)

// The kit's role colors. Each value resolves while a frame paints, so a
// light/dark switch needs no binding or rebuild:
//
//   - A native role is a style.Palette token: the twenty-two colors MyGo resolves
//     against the window's (or a Themed subtree's) theme.
//   - A kit role is a style.LightDark pair built from the kit's own palettes.
//     Its sides may themselves be Palette tokens, so an accent-derived tint
//     follows a custom accent as well as the appearance.
//
// Components should read these instead of a theme.Of() snapshot. theme.Of and
// theme.Dynamic remain for custom palettes and for color math in Draw.
//
// Native roles follow whichever theme paints, so a custom palette's fields
// reach them like any other native widget. A kit role is built from the two
// shipped palettes and follows only the appearance: a custom non-accent field
// does not change it. Accent-derived roles do follow a custom accent, because
// they name Palette.Accent and resolve it at paint.
var (
	// The native twenty-two roles, named as the kit names them.
	Canvas              = s.Palette.Background
	Background          = s.Palette.Background
	ControlFill         = s.Palette.Surface
	Fill                = s.Palette.SurfaceHover
	FillStrong          = s.Palette.SurfacePressed
	ControlStroke       = s.Palette.Border
	ControlStrokeStrong = s.Palette.BorderStrong
	TextPrimary         = s.Palette.Text
	TextSecondary       = s.Palette.TextMuted
	Accent              = s.Palette.Accent
	AccentHover         = s.Palette.AccentHover
	AccentActive        = s.Palette.AccentPressed
	AccentForeground    = s.Palette.AccentText
	Primary             = s.Palette.Accent
	PrimaryHover        = s.Palette.AccentHover
	PrimaryActive       = s.Palette.AccentPressed
	PrimaryForeground   = s.Palette.AccentText
	Error               = s.Palette.Danger
	Warning             = s.Palette.Warning
	Success             = s.Palette.Success
	Info                = s.Palette.Accent
	InfoHover           = s.Palette.AccentHover
	InfoActive          = s.Palette.AccentPressed
	InfoForeground      = s.Palette.AccentText

	// Kit-only neutrals and tones, paired by appearance.
	Surface              s.Color
	SurfaceRaised        s.Color
	SurfaceRaisedHover   s.Color
	SurfaceRaisedPressed s.Color
	SurfaceOverlay       s.Color
	SurfaceInput         s.Color
	ControlFillHover     s.Color
	ControlFillPressed   s.Color
	FillSubtle           s.Color
	Border               s.Color
	BorderHairline       s.Color
	BorderStrong         s.Color
	BorderDisabled       s.Color
	TextTertiary         s.Color
	TextDescription      s.Color
	TextLabel            s.Color
	TextPlaceholder      s.Color
	TextDisabled         s.Color
	Icon                 s.Color
	IconHover            s.Color
	AccentSubtle         s.Color
	AccentBorder         s.Color
	InfoSubtle           s.Color
	InfoBorder           s.Color
	SuccessHover         s.Color
	SuccessActive        s.Color
	SuccessForeground    s.Color
	SuccessSubtle        s.Color
	SuccessBorder        s.Color
	WarningHover         s.Color
	WarningActive        s.Color
	WarningForeground    s.Color
	WarningSubtle        s.Color
	WarningBorder        s.Color
	ErrorHover           s.Color
	ErrorActive          s.Color
	ErrorForeground      s.Color
	ErrorSubtle          s.Color
	ErrorBorder          s.Color
	ErrorFill            s.Color
	ErrorFillHover       s.Color
	ErrorFillActive      s.Color
	ErrorOnFill          s.Color
	DialogScrim          s.Color

	// MaterialCanvas and MaterialSurface are the chrome's tint while the
	// window shows a material (MyGo's Vibrancy): the bands keep the canvas at
	// Mica's opacity, and a pane keeps its surface at Acrylic's, so what
	// shows through never washes the text out.
	MaterialCanvas  s.Color
	MaterialSurface s.Color
)

func init() {
	l, d := Light(), Dark()
	pair := s.LightDark

	Surface = pair(l.Surface, d.Surface)
	SurfaceRaised = pair(l.SurfaceRaised, d.SurfaceRaised)
	SurfaceOverlay = pair(l.SurfaceOverlay, d.SurfaceOverlay)
	SurfaceInput = pair(l.SurfaceInput, d.SurfaceInput)
	ControlFillHover = pair(l.ControlFillHover, d.ControlFillHover)
	ControlFillPressed = pair(l.ControlFillPressed, d.ControlFillPressed)
	FillSubtle = pair(l.FillSubtle, d.FillSubtle)
	BorderHairline = pair(l.BorderHairline, d.BorderHairline)
	Border = pair(l.Border, d.Border)
	BorderStrong = pair(l.BorderStrong, d.BorderStrong)
	BorderDisabled = pair(l.BorderDisabled, d.BorderDisabled)
	TextTertiary = pair(l.TextTertiary, d.TextTertiary)
	TextDescription = pair(l.TextDescription, d.TextDescription)
	TextLabel = pair(l.TextLabel, d.TextLabel)
	TextPlaceholder = pair(l.TextPlaceholder, d.TextPlaceholder)
	TextDisabled = pair(l.TextDisabled, d.TextDisabled)
	Icon = pair(l.Icon, d.Icon)
	IconHover = pair(l.IconHover, d.IconHover)

	// The accent tint and edge keep the palette's own alphas, but take the
	// accent from the active theme, so a brand accent reaches them too.
	AccentSubtle = pair(accentAlpha(l.AccentSubtle), accentAlpha(d.AccentSubtle))
	AccentBorder = pair(accentAlpha(l.AccentBorder), accentAlpha(d.AccentBorder))
	InfoSubtle = AccentSubtle
	InfoBorder = AccentBorder

	SuccessHover = pair(l.SuccessHover, d.SuccessHover)
	SuccessActive = pair(l.SuccessActive, d.SuccessActive)
	SuccessForeground = pair(l.SuccessForeground, d.SuccessForeground)
	SuccessSubtle = pair(l.SuccessSubtle, d.SuccessSubtle)
	SuccessBorder = pair(l.SuccessBorder, d.SuccessBorder)

	WarningHover = pair(l.WarningHover, d.WarningHover)
	WarningActive = pair(l.WarningActive, d.WarningActive)
	WarningForeground = pair(l.WarningForeground, d.WarningForeground)
	WarningSubtle = pair(l.WarningSubtle, d.WarningSubtle)
	WarningBorder = pair(l.WarningBorder, d.WarningBorder)

	ErrorHover = pair(l.ErrorHover, d.ErrorHover)
	ErrorActive = pair(l.ErrorActive, d.ErrorActive)
	ErrorForeground = pair(l.ErrorForeground, d.ErrorForeground)
	ErrorSubtle = pair(l.ErrorSubtle, d.ErrorSubtle)
	ErrorBorder = pair(l.ErrorBorder, d.ErrorBorder)
	ErrorFill = pair(l.ErrorFill, d.ErrorFill)
	ErrorFillHover = pair(l.ErrorFillHover, d.ErrorFillHover)
	ErrorFillActive = pair(l.ErrorFillActive, d.ErrorFillActive)
	ErrorOnFill = pair(l.ErrorOnFill, d.ErrorOnFill)

	// A raised surface takes a fill layer as its hover and press, as the card
	// and settings recipes do. The pair is built once and resolves at paint.
	SurfaceRaisedHover = pair(Layer(l.SurfaceRaised, l.Fill), Layer(d.SurfaceRaised, d.Fill))
	SurfaceRaisedPressed = pair(Layer(l.SurfaceRaised, l.FillStrong), Layer(d.SurfaceRaised, d.FillStrong))

	DialogScrim = s.Palette.Background.Alpha(DialogScrimAlpha)

	// A window's material shows through the chrome at Mica's share, 50% in
	// light and 80% in dark, as Windows 11 draws its base layer; a pane
	// keeps its surface at Acrylic's 85%, which keeps text on it readable.
	// Without a material the bands paint the solid role instead, so the
	// same tint lands on the canvas and changes nothing.
	MaterialCanvas = pair(
		s.Palette.Background.Alpha(micaLightAlpha),
		s.Palette.Background.Alpha(micaDarkAlpha),
	)
	MaterialSurface = Surface.Alpha(acrylicAlpha)

	chartSeriesRoles[0] = s.Palette.Accent
	for i := range chartSeriesHuesLight {
		chartSeriesRoles[i+1] = pair(chartSeriesHuesLight[i], chartSeriesHuesDark[i])
	}
}

// The tint shares the chrome keeps over a window material.
const (
	micaLightAlpha float32 = 0.5
	micaDarkAlpha  float32 = 0.8
	acrylicAlpha   float32 = 0.85
)

// accentAlpha returns c with its alpha applied to the active accent: c is a
// palette token, so the result follows a custom accent at paint.
func accentAlpha(c s.Color) s.Color {
	return s.Palette.Accent.Alpha(float32(c.A) / 255)
}

// Layer paints top over base, as the kit's translucent fill layers do: base
// mixed toward top's channels by top's alpha. It matches the recipe the
// button, card and settings surfaces used before the roles were centralized.
func Layer(base, top s.Color) s.Color {
	return base.Mix(s.RGB(top.R, top.G, top.B), float32(top.A)/255)
}

var chartSeriesRoles [8]s.Color

// ChartSeries returns the categorical color role for a series index: the
// active accent for index 0, then seven distinct hues, cycling once the
// index passes the palette. The color resolves while a style paints, or
// through Theme.Resolve in Draw, so it follows light/dark and a custom accent.
func ChartSeries(i int) s.Color {
	n := len(chartSeriesRoles)
	return chartSeriesRoles[((i%n)+n)%n]
}
