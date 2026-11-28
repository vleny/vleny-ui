package theme

import (
	"math"
	"sync"

	"github.com/egoist/mygo/ui"
)

// Mix blends a to b by t, weighted by alpha, as the kit's hover and pressed
// states do.
func Mix(a, b ui.Color, t float32) ui.Color {
	t = max(0, min(t, 1))
	ca, oa := float64(a.A)/255, float64(b.A)/255
	alpha := ca*(1-float64(t)) + oa*float64(t)
	if alpha == 0 {
		return ui.Transparent
	}
	ch := func(x, y uint8) uint8 {
		v := (float64(x)*ca*(1-float64(t)) + float64(y)*oa*float64(t)) / alpha
		return uint8(math.Round(v))
	}
	return ui.Color{R: ch(a.R, b.R), G: ch(a.G, b.G), B: ch(a.B, b.B), A: uint8(math.Round(alpha * 255))}
}

// BorderHover lifts a border toward the text color by lift, as a control's
// hover state does.
func (t *Tokens) BorderHover(lift float32) ui.Color {
	return Mix(t.Border, t.Text, lift)
}

// themes maps each compiled theme to the tokens it came from, so Of follows
// whichever theme the widgets being built take: the window's, or that of a
// Themed around them.
var themes sync.Map // *ui.Theme -> *Tokens

// Compile turns tokens into the MyGo theme that native widgets draw with, and
// remembers the tokens so Of can find them. Compile once per palette and keep
// the result: the returned theme is shared by every caller.
func Compile(t Tokens) *ui.Theme {
	font := t.Font
	if font == "" {
		font = defaultFont
	}
	focusRingWidth := t.FocusRingWidth
	if focusRingWidth <= 0 {
		focusRingWidth = defaultFocusRingWidth
	}
	focusRingOffset := t.FocusRingOffset
	if focusRingOffset <= 0 {
		focusRingOffset = defaultFocusRingOffset
	}
	scrollbarWidth := t.ScrollbarWidth
	if scrollbarWidth <= 0 {
		scrollbarWidth = defaultScrollbarWidth
	}
	spacing := t.Spacing
	if spacing <= 0 {
		spacing = defaultSpacing
	}
	tooltipDelay := t.TooltipDelay
	if tooltipDelay <= 0 {
		tooltipDelay = defaultTooltipDelay
	}
	th := &ui.Theme{
		Dark:            t.Dark,
		Background:      t.BgLayout,
		Surface:         t.FillTertiary,
		SurfaceHover:    t.FillSecondary,
		SurfacePressed:  t.Fill,
		Border:          t.Border,
		Text:            t.Text,
		TextMuted:       t.TextSecondary,
		Accent:          t.Primary,
		AccentHover:     t.PrimaryHover,
		AccentPressed:   t.PrimaryActive,
		AccentText:      t.PrimaryForeground,
		InactiveAccent:  t.Primary,
		Danger:          t.Error,
		Warning:         t.Warning,
		Success:         t.Success,
		Selection:       t.Info.Alpha(0.35),
		Focus:           t.Info.Alpha(0.9),
		FocusRingWidth:  focusRingWidth,
		FocusRingOffset: focusRingOffset,
		Scrollbar:       t.TextQuaternary,
		ScrollbarWidth:  scrollbarWidth,
		Radius:          t.BorderRadius,
		Spacing:         spacing,
		FontSize:        t.FontSize,
		Inverse:         t.BgElevated,
		InverseText:     t.Text,
		Font:            font,
		TooltipDelay:    tooltipDelay,
	}
	// Disabled elements dim by the kit's own rule; the tokens already carry
	// the disabled colors.
	th.DisableAutoDimming = false
	themes.Store(th, &t)
	return th
}

// Of returns a copy of the tokens of the theme the widgets being built take.
// A theme the kit did not compile still reads the kit's palette, so a Themed
// subtree or an application theme keeps one look.
func Of(c *ui.Context) *Tokens {
	if tk, ok := themes.Load(c.Theme()); ok {
		t := *tk.(*Tokens)
		return &t
	}
	t := Dark()
	return &t
}

// Elevation is one of the kit's shadow levels: a dialog sits highest, a
// tooltip lowest.
type Elevation int

const (
	ElevationDialog Elevation = iota
	ElevationOverlay
	ElevationTooltip
)

type shadowLayer struct{ y, blur, spread, light, dark float32 }

var shadowLayers = map[Elevation][]shadowLayer{
	ElevationDialog: {
		{40, 80, 0, 0.06, 0.09}, {20, 40, 0, 0.05, 0.08}, {10, 20, 0, 0.04, 0.06},
		{5, 10, 0, 0.03, 0.05}, {2, 4, 0, 0.02, 0.03},
	},
	ElevationOverlay: {
		{17.5, 23.4, 0, 0.04, 0.06}, {9.4, 12.5, 0, 0.03, 0.05}, {5.25, 7, 0, 0.02, 0.03},
		{2.8, 3.7, -2, 0.01, 0.02}, {1.2, 1.5, 0, 0.01, 0.02},
	},
	ElevationTooltip: {{1, 2, 0, 0.04, 0.06}, {2, 4, 0, 0.02, 0.03}},
}

// Elevate gives e the shadow of level and a one-pixel ring around it: light
// on dark, so a floating panel reads over the page.
func (t *Tokens) Elevate(e ui.Element, level Elevation) ui.Element {
	for _, l := range shadowLayers[level] {
		alpha := l.light
		if t.Dark {
			alpha = l.dark
		}
		e.Shadow(0, l.y, l.blur, l.spread, ui.RGBA(0, 0, 0, alpha))
	}
	if t.Dark {
		return e.Shadow(0, 0, 0, 1, ui.RGBA(255, 255, 255, 0.18))
	}
	return e.Shadow(0, 0, 0, 1, ui.RGBA(0, 0, 0, 0.05))
}
