package theme

import (
	"math"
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
	if ContrastRatio(black, c) >= ContrastRatio(white, c) {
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

// RelativeLuminance is the relative luminance WCAG contrast is measured
// against.
func RelativeLuminance(c s.Color) float64 {
	ch := func(v uint8) float64 {
		f := float64(v) / 255
		if f <= 0.04045 {
			return f / 12.92
		}
		return math.Pow((f+0.055)/1.055, 2.4)
	}
	return 0.2126*ch(c.R) + 0.7152*ch(c.G) + 0.0722*ch(c.B)
}

// ContrastRatio is the WCAG contrast ratio between two opaque colors.
func ContrastRatio(a, b s.Color) float64 {
	la, lb := RelativeLuminance(a), RelativeLuminance(b)
	hi, lo := max(la, lb), min(la, lb)
	return (hi + 0.05) / (lo + 0.05)
}

// themeEntry is one compiled theme with the tokens it came from.
type themeEntry struct {
	theme  *ui.Theme
	tokens *Tokens
}

// tokensKey carries a theme's palette through MyGo's own theme copies, so
// WithAccent, WithPreferences and an inactive window's dimmed copy keep the
// tokens the theme was compiled from rather than being derived again from
// their native roles.
var tokensKey = ui.NewThemeKey[*Tokens]()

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
//
// Compile only reads the tokens. Native MyGo roles and the s.Palette roles in
// roles.go follow this theme, so a custom field reaches them. The kit-only
// s.LightDark roles in roles.go are built once from the shipped Dark and Light
// palettes at package initialization, so a custom non-accent field does not
// change them; accent-derived roles are the exception, as they read the active
// accent at paint.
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
	th := tokensKey.With(&ui.Theme{
		Dark:           t.Dark,
		Background:     t.Canvas,
		Surface:        t.ControlFill,
		SurfaceHover:   t.Fill,
		SurfacePressed: t.FillStrong,
		Border:         t.ControlStroke,
		BorderStrong:   t.ControlStrokeStrong,
		Text:           t.TextPrimary,
		TextMuted:      t.TextSecondary,
		Accent:         t.Accent,
		AccentHover:    t.AccentHover,
		AccentPressed:  t.AccentActive,
		AccentText:     t.AccentForeground,
		// Menus, selects and comboboxes drawn by MyGo highlight with the kit's
		// subtle row fill and body text, as the kit's own popup rows do,
		// rather than the system's accent highlight.
		MenuHighlight:     t.FillSubtle,
		MenuHighlightText: t.TextPrimary,
		Danger:            t.Error,
		Warning:           t.Warning,
		Success:           t.Success,
		Selection:         t.Accent.Alpha(0.25),
		Focus:             t.TextPrimary,
		FocusRingWidth:    focusRingWidth,
		FocusRingOffset:   focusRingOffset,
		Scrollbar:         t.TextTertiary,
		ScrollbarWidth:    scrollbarWidth,
		Radius:            t.RadiusSM,
		Spacing:           spacing,
		FontSize:          t.FontSize,
		Inverse:           t.SurfaceRaised,
		InverseText:       t.TextPrimary,
		Font:              font,
		TooltipDelay:      tooltipDelay,
	}, &t)
	remember(th, t)
	return th
}

// remember stores t on th and as the pair Of read last.
func remember(th *ui.Theme, t Tokens) *themeEntry {
	e := &themeEntry{theme: th, tokens: &t}
	lastTheme.Store(e)
	return e
}

// Of returns the tokens of the theme the widget being built takes. A binding,
// memo or effect reading it runs again when the window's theme changes; a
// view body reads it once. A constructor that fixes what it reads as it makes
// the element should use Snapshot instead.
//
// The tokens are shared, as Theme's are: callers must not modify them. A
// variant is a new palette compiled with Compile, not an edit of this one.
// Draw and DrawOver callbacks should use OfPainter, which resolves the theme
// the painter actually draws with, including a Themed subtree and the dimmed
// accent of an inactive window.
func Of() *Tokens {
	return OfTheme(ui.Current().Theme())
}

// Snapshot returns the tokens of the theme the widget being built takes, read
// without following the window's theme. A constructor reads it: what it
// captures is fixed as the element is made, and the view that chose to make
// the element remakes it. So a read through Snapshot in a view's body is not
// reported as a signal read no binding follows, as a read through Of is.
//
// Use Of in a binding, memo or effect that must run again when the theme
// changes, and OfPainter in a Draw or DrawOver callback.
func Snapshot() *Tokens {
	return ui.Untrack(func() *Tokens { return OfTheme(ui.Current().Theme()) })
}

// OfTheme returns the tokens of th. A theme Compile made keeps the palette it
// came from. Any other theme (a foreign one, a Themed variant, the dimmed
// copy of an inactive window, or one Theme.WithAccent or Theme.WithPreferences
// made) starts from the palette stored on it through MyGo's ThemeKey, or from
// the kit palette of the same appearance when it carries none, and reads the
// twenty-two native roles back from th. That keeps a light native theme from
// mixing with dark kit roles, lets an inactive or high-contrast theme reach
// the kit's colors, and keeps the kit-only palette of a custom theme across
// MyGo's copies.
func OfTheme(th *ui.Theme) *Tokens {
	if th == nil {
		return &darkTokens
	}
	if e := lastTheme.Load(); e != nil && e.theme == th {
		return e.tokens
	}
	t := Light()
	if th.Dark {
		t = Dark()
	}
	if base, ok := tokensKey.Lookup(th); ok && base != nil {
		t = *base
	}
	derive(&t, th)
	return remember(th, t).tokens
}

// OfPainter returns the tokens of the theme p paints with. Use it in a Draw
// or DrawOver callback instead of Of: p.Theme() is the scoped theme of a
// Themed subtree and, in a window not drawn active, the copy with the accent
// faded to InactiveAccent.
func OfPainter(p *ui.Painter) *Tokens {
	return OfTheme(p.Theme())
}

// derive writes the roles a foreign theme can carry back into t. The kit-only
// neutrals keep the appearance's values; the twenty-two native roles and the
// metrics follow th.
func derive(t *Tokens, th *ui.Theme) {
	t.Dark = th.Dark
	t.Canvas = th.Resolve(th.Background)
	t.ControlFill = th.Resolve(th.Surface)
	t.Fill = th.Resolve(th.SurfaceHover)
	t.FillStrong = th.Resolve(th.SurfacePressed)
	t.ControlStroke = th.Resolve(th.Border)
	if th.BorderStrong.IsSet() {
		t.ControlStrokeStrong = th.Resolve(th.BorderStrong)
	} else {
		// MyGo falls back to a mix of the border and the text tone.
		t.ControlStrokeStrong = th.Resolve(th.Border).Mix(th.Resolve(th.Text), 0.25)
	}
	t.TextPrimary = th.Resolve(th.Text)
	t.TextSecondary = th.Resolve(th.TextMuted)
	t.Accent = th.Resolve(th.Accent)
	t.AccentHover = th.Resolve(th.AccentHover)
	t.AccentActive = th.Resolve(th.AccentPressed)
	t.AccentForeground = th.Resolve(th.AccentText)
	// The tint and edge accents keep the base palette's alphas but follow
	// the resolved accent, not the shipped palette's hue.
	subtle, border := accentAlphas(*t)
	t.AccentSubtle = t.Accent.Alpha(subtle)
	t.AccentBorder = t.Accent.Alpha(border)
	t.Primary = t.Accent
	t.PrimaryHover = t.AccentHover
	t.PrimaryActive = t.AccentActive
	t.PrimaryForeground = t.AccentForeground
	t.Error = th.Resolve(th.Danger)
	t.Warning = th.Resolve(th.Warning)
	t.Success = th.Resolve(th.Success)
	t.Info = t.Accent
	t.InfoHover = t.AccentHover
	t.InfoActive = t.AccentActive
	t.InfoForeground = t.AccentForeground
	t.InfoSubtle = t.AccentSubtle
	t.InfoBorder = t.AccentBorder
	if th.FontSize > 0 {
		scale := th.FontSize / BodySize
		t.FontSize, t.FontSizeSM = th.FontSize, MetaSize*scale
	}
	if th.Radius > 0 {
		t.RadiusSM, t.RadiusMD = th.Radius, th.Radius
	}
	if th.FocusRingWidth > 0 {
		t.FocusRingWidth = th.FocusRingWidth
	}
	if th.FocusRingOffset > 0 {
		t.FocusRingOffset = th.FocusRingOffset
	}
	if th.ScrollbarWidth > 0 {
		t.ScrollbarWidth = th.ScrollbarWidth
	}
	if th.Spacing > 0 {
		t.Spacing = th.Spacing
	}
	if th.TooltipDelay != 0 {
		t.TooltipDelay = th.TooltipDelay
	}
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
// light palette to read at all. The colors are LightDark pairs, so a shadow
// follows the window's appearance while it paints, with no rebuild.
var shadowLayers = map[Elevation][]s.BoxShadow{
	ElevationDialog: {
		{Y: 20, Blur: 48, Color: s.LightDark(s.RGBA(0, 0, 0, 0.18), s.RGBA(0, 0, 0, 0.42))},
		{Y: 4, Blur: 12, Color: s.LightDark(s.RGBA(0, 0, 0, 0.07), s.RGBA(0, 0, 0, 0.18))},
	},
	ElevationOverlay: {
		{Y: 8, Blur: 24, Color: s.LightDark(s.RGBA(0, 0, 0, 0.11), s.RGBA(0, 0, 0, 0.30))},
		{Y: 2, Blur: 6, Color: s.LightDark(s.RGBA(0, 0, 0, 0.05), s.RGBA(0, 0, 0, 0.14))},
	},
	ElevationTooltip: {
		{Y: 4, Blur: 12, Color: s.LightDark(s.RGBA(0, 0, 0, 0.08), s.RGBA(0, 0, 0, 0.24))},
		{Y: 1, Blur: 3, Color: s.LightDark(s.RGBA(0, 0, 0, 0.04), s.RGBA(0, 0, 0, 0.10))},
	},
}

// Shadow is level as a style attribute, for a surface whose look is applied as
// an attribute rather than to an Element, as a drawn menu's panel option.
func Shadow(level Elevation) s.Attr {
	return s.Shadow(shadowLayers[level])
}

// Elevate gives e the shadow of level. The panel draws its own edge, so a
// floating surface reads as a layer, not as an outline.
func Elevate(e ui.Element, level Elevation) ui.Element {
	return e.Style(Shadow(level))
}

// Elevate gives e the shadow of level, as the package function does. It keeps
// the method for callers that hold a Tokens value.
func (t *Tokens) Elevate(e ui.Element, level Elevation) ui.Element {
	return Elevate(e, level)
}
