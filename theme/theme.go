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
	return Mix(t.Border, t.TextPrimary, lift)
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
		Background:      t.Canvas,
		Surface:         t.FillSubtle,
		SurfaceHover:    t.Fill,
		SurfacePressed:  t.FillStrong,
		Border:          t.Border,
		Text:            t.TextPrimary,
		TextMuted:       t.TextSecondary,
		Accent:          t.Accent,
		AccentHover:     t.AccentHover,
		AccentPressed:   t.AccentActive,
		AccentText:      t.AccentForeground,
		InactiveAccent:  t.Accent,
		Danger:          t.Error,
		Warning:         t.Warning,
		Success:         t.Success,
		Selection:       t.Accent.Alpha(0.25),
		Focus:           t.Accent.Alpha(0.9),
		FocusRingWidth:  focusRingWidth,
		FocusRingOffset: focusRingOffset,
		Scrollbar:       t.TextTertiary,
		ScrollbarWidth:  scrollbarWidth,
		Radius:          t.RadiusSM,
		Spacing:         spacing,
		FontSize:        t.FontSize,
		Inverse:         t.SurfaceOverlay,
		InverseText:     t.TextPrimary,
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
// A theme the kit did not compile still reads the kit's dark palette, so a
// Themed subtree or an application theme keeps one look.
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

type shadowLayer struct{ y, blur, alpha float32 }

// The shadows are two soft layers, not a ring: the panel's own border draws
// the edge, and the shadow carries the depth. The alphas stay close to
// WinUI's flyout and dialog shadows; a dark palette needs a heavier one than a
// light palette to read at all.
var darkShadows = map[Elevation][]shadowLayer{
	ElevationDialog:  {{y: 20, blur: 48, alpha: 0.42}, {y: 4, blur: 12, alpha: 0.18}},
	ElevationOverlay: {{y: 8, blur: 24, alpha: 0.30}, {y: 2, blur: 6, alpha: 0.14}},
	ElevationTooltip: {{y: 4, blur: 12, alpha: 0.24}, {y: 1, blur: 3, alpha: 0.10}},
}

var lightShadows = map[Elevation][]shadowLayer{
	ElevationDialog:  {{y: 20, blur: 48, alpha: 0.18}, {y: 4, blur: 12, alpha: 0.07}},
	ElevationOverlay: {{y: 8, blur: 24, alpha: 0.11}, {y: 2, blur: 6, alpha: 0.05}},
	ElevationTooltip: {{y: 4, blur: 12, alpha: 0.08}, {y: 1, blur: 3, alpha: 0.04}},
}

// Elevate gives e the shadow of level. The panel draws its own edge, so a
// floating surface reads as a layer, not as an outline.
func (t *Tokens) Elevate(e ui.Element, level Elevation) ui.Element {
	layers := darkShadows[level]
	if !t.Dark {
		layers = lightShadows[level]
	}
	for _, l := range layers {
		e.Shadow(0, l.y, l.blur, 0, ui.RGBA(0, 0, 0, l.alpha))
	}
	return e
}
