package theme

import (
	"math"
	"sync"
	"sync/atomic"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Mix blends a to b by t, weighted by alpha, as the kit's hover and pressed
// states do.
func Mix(a, b s.Color, t float32) s.Color {
	t = max(0, min(t, 1))
	ca, oa := float64(a.A)/255, float64(b.A)/255
	alpha := ca*(1-float64(t)) + oa*float64(t)
	if alpha == 0 {
		return s.Transparent
	}
	ch := func(x, y uint8) uint8 {
		v := (float64(x)*ca*(1-float64(t)) + float64(y)*oa*float64(t)) / alpha
		return uint8(math.Round(v))
	}
	return s.RGBA(ch(a.R, b.R), ch(a.G, b.G), ch(a.B, b.B), float32(alpha))
}

// BorderHover lifts a border toward the text color by lift, as a control's
// hover state does.
func (t *Tokens) BorderHover(lift float32) s.Color {
	return Mix(t.Border, t.TextPrimary, lift)
}

// WithAccent returns t with its whole accent ramp derived from c: the hover and
// pressed steps, the state tint and border, and the text drawn on top. A
// palette taking an application's brand color calls this instead of filling
// the sixteen accent, primary and info fields by hand, where one missed field
// leaves a button and a message bar in different colors.
//
// A transparent color leaves the palette alone: there is no hue to derive a
// ramp from.
func WithAccent(t Tokens, c s.Color) Tokens {
	if c.A == 0 {
		return t
	}
	subtle, border := accentAlphas(t)
	t.Accent = c
	t.AccentHover = accentStep(c, t, 0.10)
	t.AccentActive = accentStep(c, t, 0.18)
	t.AccentForeground = accentText(c)
	t.AccentSubtle = c.Alpha(subtle)
	t.AccentBorder = c.Alpha(border)

	t.Primary = t.Accent
	t.PrimaryHover = t.AccentHover
	t.PrimaryActive = t.AccentActive
	t.PrimaryForeground = t.AccentForeground

	t.Info = t.Accent
	t.InfoHover = t.AccentHover
	t.InfoActive = t.AccentActive
	t.InfoForeground = t.AccentForeground
	t.InfoSubtle = t.AccentSubtle
	t.InfoBorder = t.AccentBorder
	return t
}

// accentStep moves an accent toward the palette's backdrop by amount, which is
// what WinUI's translucent accent brushes do to a filled button: darker on the
// dark palette, paler on the light one.
func accentStep(c s.Color, t Tokens, amount float32) s.Color {
	if t.Dark {
		return Mix(c, s.RGB(t.Canvas.R, t.Canvas.G, t.Canvas.B), amount)
	}
	return Mix(c, s.RGB(255, 255, 255), amount)
}

// accentText picks the text color with the better contrast on c. The palette's
// own foreground stays right for its own accent; a brand color may be light on
// a dark palette or dark on a light one, so the choice follows the color rather
// than the theme.
func accentText(c s.Color) s.Color {
	black, white := s.RGB(0, 0, 0), s.RGB(255, 255, 255)
	if contrast(black, c) >= contrast(white, c) {
		return black
	}
	return white
}

// accentAlphas keeps the palette's own tint and border alphas, so a variant
// that tuned them keeps that tuning; a palette with an opaque tint falls back
// to the kit's step, which a solid tint would otherwise erase.
func accentAlphas(t Tokens) (subtle, border float32) {
	subtle, border = 0.12, 0.40
	if !t.Dark {
		subtle, border = 0.10, 0.32
	}
	if a := float32(t.AccentSubtle.A) / 255; a > 0 && a < 1 {
		subtle = a
	}
	if a := float32(t.AccentBorder.A) / 255; a > 0 && a < 1 {
		border = a
	}
	return subtle, border
}

// luminance is the relative luminance WCAG contrast is measured against.
func luminance(c s.Color) float64 {
	ch := func(v uint8) float64 {
		f := float64(v) / 255
		if f <= 0.03928 {
			return f / 12.92
		}
		return math.Pow((f+0.055)/1.055, 2.4)
	}
	return 0.2126*ch(c.R) + 0.7152*ch(c.G) + 0.0722*ch(c.B)
}

// contrast is the WCAG contrast ratio between two opaque colors.
func contrast(a, b s.Color) float64 {
	la, lb := luminance(a), luminance(b)
	hi, lo := max(la, lb), min(la, lb)
	return (hi + 0.05) / (lo + 0.05)
}

// themeEntry is one compiled theme with the tokens it came from.
type themeEntry struct {
	theme  *ui.Theme
	tokens *Tokens
}

// themes maps each compiled theme to the tokens it came from, so Of follows
// whichever theme the widgets being built take: the window's, or that of a
// Themed around them.
var themes sync.Map // *ui.Theme -> *themeEntry

// lastTheme is the pair Of read last. A frame builds every widget from one
// theme, so the common lookup is one atomic load and a pointer compare
// instead of a map probe; a frame that mixes palettes, as a Themed subtree
// does, falls back to the map and swaps the cached pair. A miss never
// allocates: every entry is made once, in Compile.
var lastTheme atomic.Pointer[themeEntry]

// Compile turns tokens into the MyGo theme that native widgets draw with, and
// remembers the tokens so Of can find them. Compile once per palette and keep
// the result: the returned theme is shared by every caller.
//
// Every field takes the token of the WinUI role it plays, so a native MyGo
// widget that a wrapper passes through reads the same ramp as the wrappers
// draw with: Surface is the control fill, Border the control stroke, Focus
// the focus stroke and Inverse the tooltip surface. The values stay the kit's
// own palette. SurfaceHover and SurfacePressed keep the subtle fill ramp
// instead: MyGo also reads them as the hover of every list, table, sidebar
// and calendar row and as the fill of a row chosen without the focus and of a
// token field's chips, none of which the kit can restyle, and WinUI has no
// control-fill step that fits them.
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
		Surface:         t.ControlFill,
		SurfaceHover:    t.Fill,
		SurfacePressed:  t.FillStrong,
		Border:          t.ControlStroke,
		BorderStrong:    t.ControlStrokeStrong,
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
		Focus:           t.TextPrimary,
		FocusRingWidth:  focusRingWidth,
		FocusRingOffset: focusRingOffset,
		Scrollbar:       t.TextTertiary,
		ScrollbarWidth:  scrollbarWidth,
		Radius:          t.RadiusSM,
		Spacing:         spacing,
		FontSize:        t.FontSize,
		Inverse:         t.SurfaceRaised,
		InverseText:     t.TextPrimary,
		Font:            font,
		TooltipDelay:    tooltipDelay,
	}
	// Disabled elements dim by the kit's own rule; the tokens already carry
	// the disabled colors.
	th.DisableAutoDimming = false
	e := &themeEntry{theme: th, tokens: &t}
	themes.Store(th, e)
	lastTheme.Store(e)
	return th
}

// Of returns the tokens of the theme the widgets being built take. A theme the
// kit did not compile still reads the kit's dark palette, so a Themed subtree
// or an application theme keeps one look.
//
// The tokens are shared, as Theme's are: callers must not modify them. A
// variant is a new palette compiled with Compile, not an edit of this one.
func Of() *Tokens {
	c := ui.Current()
	th := c.Theme()
	if e := lastTheme.Load(); e != nil && e.theme == th {
		return e.tokens
	}
	if e, ok := themes.Load(th); ok {
		entry := e.(*themeEntry)
		lastTheme.Store(entry)
		return entry.tokens
	}
	return &darkTokens
}

// Elevation is one of the kit's shadow levels: a dialog sits highest, a
// tooltip lowest.
type Elevation int

const (
	ElevationDialog Elevation = iota
	ElevationOverlay
	ElevationTooltip
)

// The shadows are two soft layers, not a ring: the panel's own border draws
// the edge, and the shadow carries the depth. The alphas stay close to
// WinUI's flyout and dialog shadows; a dark palette needs a heavier one than a
// light palette to read at all. s.Shadow keeps its shadows by pointer, so they
// are built once here and shared.
var darkShadows = map[Elevation][]s.BoxShadow{
	ElevationDialog:  {{Y: 20, Blur: 48, Color: s.RGBA(0, 0, 0, 0.42)}, {Y: 4, Blur: 12, Color: s.RGBA(0, 0, 0, 0.18)}},
	ElevationOverlay: {{Y: 8, Blur: 24, Color: s.RGBA(0, 0, 0, 0.30)}, {Y: 2, Blur: 6, Color: s.RGBA(0, 0, 0, 0.14)}},
	ElevationTooltip: {{Y: 4, Blur: 12, Color: s.RGBA(0, 0, 0, 0.24)}, {Y: 1, Blur: 3, Color: s.RGBA(0, 0, 0, 0.10)}},
}

var lightShadows = map[Elevation][]s.BoxShadow{
	ElevationDialog:  {{Y: 20, Blur: 48, Color: s.RGBA(0, 0, 0, 0.18)}, {Y: 4, Blur: 12, Color: s.RGBA(0, 0, 0, 0.07)}},
	ElevationOverlay: {{Y: 8, Blur: 24, Color: s.RGBA(0, 0, 0, 0.11)}, {Y: 2, Blur: 6, Color: s.RGBA(0, 0, 0, 0.05)}},
	ElevationTooltip: {{Y: 4, Blur: 12, Color: s.RGBA(0, 0, 0, 0.08)}, {Y: 1, Blur: 3, Color: s.RGBA(0, 0, 0, 0.04)}},
}

// Elevate gives e the shadow of level. The panel draws its own edge, so a
// floating surface reads as a layer, not as an outline.
func (t *Tokens) Elevate(e ui.Element, level Elevation) ui.Element {
	layers := darkShadows[level]
	if !t.Dark {
		layers = lightShadows[level]
	}
	return e.Style(s.Shadow(layers))
}
