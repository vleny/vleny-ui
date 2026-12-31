package theme

import (
	"time"

	s "github.com/egoist/mygo/style"
)

// Tokens is one palette and the single source every component draws from.
//
// The model is semantic, not a copy of the raw ramp: surfaces say where an
// element sits, borders carry one of three weights, and the accent marks the
// primary action and state. The structure follows Windows 11 and WinUI 3
// (4/8 corners, a 4px grid); the cool cast of the neutrals is the kit's own
// tuning. See docs/DESIGN.md for the budget.
type Tokens struct {
	Dark bool

	// Surfaces. A window climbs from the canvas to a raised card and an
	// overlay, as Win11's solid background layers do.
	Canvas         s.Color
	Surface        s.Color
	SurfaceRaised  s.Color
	SurfaceOverlay s.Color
	// SurfaceInput is a text field's fill. It is translucent, so a field sits
	// in the same layer as the card or canvas behind it.
	SurfaceInput s.Color

	// Control surfaces. A button, a field or a trigger is the same translucent
	// fill WinUI calls the control fill; pressed is quieter than rest, as on
	// Windows 11.
	ControlFill        s.Color
	ControlFillHover   s.Color
	ControlFillPressed s.Color
	// ControlStroke and ControlStrokeStrong are the two ends of the one-pixel
	// control edge: a raised button gathers the stronger end at its top, a
	// text field at its bottom.
	ControlStroke       s.Color
	ControlStrokeStrong s.Color

	// Fills layer over a surface for hover, selected and pressed states.
	FillSubtle s.Color
	Fill       s.Color
	FillStrong s.Color

	// Borders carry one of three weights: a rule, a control's edge, and the
	// stronger edge a hover or a selection takes.
	BorderHairline s.Color
	Border         s.Color
	BorderStrong   s.Color
	BorderDisabled s.Color

	// Text runs from a heading down to a placeholder.
	TextPrimary     s.Color
	TextSecondary   s.Color
	TextTertiary    s.Color
	TextDescription s.Color
	TextLabel       s.Color
	TextPlaceholder s.Color
	TextDisabled    s.Color

	Icon      s.Color
	IconHover s.Color

	// The accent marks the primary action and state: focus, selection, a
	// checked control. It is Win11's accent, so a primary button takes it.
	Accent           s.Color
	AccentHover      s.Color
	AccentActive     s.Color
	AccentForeground s.Color
	AccentSubtle     s.Color
	AccentBorder     s.Color

	// The primary action fills with the accent ramp. The fields stay separate
	// so a palette can tune a commit apart from a state without forking the
	// accent.
	Primary           s.Color
	PrimaryHover      s.Color
	PrimaryActive     s.Color
	PrimaryForeground s.Color

	// Status tones keep their meaning at a lower saturation. The tinted
	// backgrounds are alpha, so they sit on any surface.
	Success           s.Color
	SuccessHover      s.Color
	SuccessActive     s.Color
	SuccessForeground s.Color
	SuccessSubtle     s.Color
	SuccessBorder     s.Color

	Warning           s.Color
	WarningHover      s.Color
	WarningActive     s.Color
	WarningForeground s.Color
	WarningSubtle     s.Color
	WarningBorder     s.Color

	Error           s.Color
	ErrorHover      s.Color
	ErrorActive     s.Color
	ErrorForeground s.Color
	ErrorSubtle     s.Color
	ErrorBorder     s.Color
	// ErrorFill is the solid surface of a destructive commit, with its own
	// three states so the fill stays readable under white text.
	ErrorFill       s.Color
	ErrorFillHover  s.Color
	ErrorFillActive s.Color
	ErrorOnFill     s.Color

	// Info is the accent; a separate information hue would add a second
	// saturated color for no new meaning.
	Info           s.Color
	InfoHover      s.Color
	InfoActive     s.Color
	InfoForeground s.Color
	InfoSubtle     s.Color
	InfoBorder     s.Color

	// Geometry.
	RadiusXS float32
	RadiusSM float32
	// RadiusMD is the icon button's corner; it shares the control step.
	RadiusMD float32
	RadiusLG float32
	// RadiusXL is the largest floating container, such as a dock window.
	RadiusXL float32

	FontSize   float32
	FontSizeSM float32

	// The compiled theme's own settings.
	Font            string
	FocusRingWidth  float32
	FocusRingOffset float32
	ScrollbarWidth  float32
	Spacing         float32
	TooltipDelay    time.Duration
}

// The compiled theme's defaults, used when a palette leaves a field zero.
const (
	defaultFont                   = "Segoe UI Variable, Segoe UI, Microsoft YaHei UI"
	defaultFocusRingWidth float32 = 2
	// The ring starts one DIP outside the control's edge, where WinUI's
	// outer stroke starts; its two DIPs end three out, which is what the
	// layout leaves room for.
	defaultFocusRingOffset float32 = 1
	defaultScrollbarWidth  float32 = 6
	defaultSpacing                 = Spacing
	defaultTooltipDelay            = 400 * time.Millisecond
)

var darkTokens = Tokens{
	Dark: true,

	// #1F2124, Win11's #202020 with the kit's cool cast.
	Canvas:         s.RGB(31, 33, 36),
	Surface:        s.RGB(37, 40, 44),
	SurfaceRaised:  s.RGB(43, 46, 51),
	SurfaceOverlay: s.RGB(52, 55, 61),
	SurfaceInput:   s.RGBA(255, 255, 255, 0.059),

	ControlFill:         s.RGBA(255, 255, 255, 0.059),
	ControlFillHover:    s.RGBA(255, 255, 255, 0.082),
	ControlFillPressed:  s.RGBA(255, 255, 255, 0.031),
	ControlStroke:       s.RGBA(255, 255, 255, 0.07),
	ControlStrokeStrong: s.RGBA(255, 255, 255, 0.10),

	FillSubtle: s.RGBA(255, 255, 255, 0.04),
	Fill:       s.RGBA(255, 255, 255, 0.07),
	FillStrong: s.RGBA(255, 255, 255, 0.11),

	BorderHairline: s.RGBA(255, 255, 255, 0.06),
	Border:         s.RGBA(255, 255, 255, 0.08),
	BorderStrong:   s.RGBA(255, 255, 255, 0.14),
	BorderDisabled: s.RGBA(255, 255, 255, 0.05),

	TextPrimary:     s.RGB(255, 255, 255),
	TextSecondary:   s.RGB(195, 199, 205),
	TextTertiary:    s.RGB(150, 156, 164),
	TextDescription: s.RGB(173, 179, 187),
	TextLabel:       s.RGB(214, 218, 224),
	// The placeholder has to stay readable on the input fill, which is one
	// step lighter than the surface under it: at 4.7 on that fill it keeps the
	// kit's reading-contrast rule inside a field, not only on the canvas.
	TextPlaceholder: s.RGB(154, 160, 168),
	TextDisabled:    s.RGB(113, 119, 127),

	Icon:      s.RGB(170, 176, 184),
	IconHover: s.RGB(255, 255, 255),

	Accent:           s.RGB(96, 205, 255),
	AccentHover:      s.RGB(90, 188, 233),
	AccentActive:     s.RGB(83, 170, 210),
	AccentForeground: s.RGB(0, 0, 0),
	AccentSubtle:     s.RGBA(96, 205, 255, 0.12),
	AccentBorder:     s.RGBA(96, 205, 255, 0.40),

	Primary:           s.RGB(96, 205, 255),
	PrimaryHover:      s.RGB(90, 188, 233),
	PrimaryActive:     s.RGB(83, 170, 210),
	PrimaryForeground: s.RGB(0, 0, 0),

	Success:           s.RGB(108, 203, 95),
	SuccessHover:      s.RGB(125, 214, 113),
	SuccessActive:     s.RGB(92, 184, 79),
	SuccessForeground: s.RGB(4, 21, 5),
	SuccessSubtle:     s.RGBA(108, 203, 95, 0.10),
	SuccessBorder:     s.RGBA(108, 203, 95, 0.35),

	Warning:           s.RGB(252, 225, 0),
	WarningHover:      s.RGB(255, 235, 77),
	WarningActive:     s.RGB(224, 200, 0),
	WarningForeground: s.RGB(26, 22, 0),
	WarningSubtle:     s.RGBA(252, 225, 0, 0.10),
	WarningBorder:     s.RGBA(252, 225, 0, 0.35),

	Error:           s.RGB(255, 153, 164),
	ErrorHover:      s.RGB(255, 179, 188),
	ErrorActive:     s.RGB(230, 130, 142),
	ErrorForeground: s.RGB(42, 0, 3),
	ErrorSubtle:     s.RGBA(255, 153, 164, 0.10),
	ErrorBorder:     s.RGBA(255, 153, 164, 0.35),
	ErrorFill:       s.RGB(196, 43, 28),
	ErrorFillHover:  s.RGB(217, 58, 42),
	ErrorFillActive: s.RGB(164, 34, 21),
	ErrorOnFill:     s.RGB(255, 255, 255),

	Info:           s.RGB(96, 205, 255),
	InfoHover:      s.RGB(90, 188, 233),
	InfoActive:     s.RGB(83, 170, 210),
	InfoForeground: s.RGB(0, 0, 0),
	InfoSubtle:     s.RGBA(96, 205, 255, 0.12),
	InfoBorder:     s.RGBA(96, 205, 255, 0.40),

	RadiusXS: RadiusXS,
	RadiusSM: RadiusSM,
	RadiusMD: RadiusMD,
	RadiusLG: RadiusLG,
	RadiusXL: RadiusXL,

	FontSize:   FontSize,
	FontSizeSM: FontSizeSM,

	Font:            defaultFont,
	FocusRingWidth:  defaultFocusRingWidth,
	FocusRingOffset: defaultFocusRingOffset,
	ScrollbarWidth:  defaultScrollbarWidth,
	Spacing:         defaultSpacing,
	TooltipDelay:    defaultTooltipDelay,
}

var lightTokens = Tokens{
	Dark: false,

	// #F2F3F5, Win11's #F3F3F3 with the kit's cool cast.
	Canvas:         s.RGB(242, 243, 245),
	Surface:        s.RGB(248, 249, 251),
	SurfaceRaised:  s.RGB(255, 255, 255),
	SurfaceOverlay: s.RGB(255, 255, 255),
	SurfaceInput:   s.RGBA(255, 255, 255, 0.70),

	ControlFill:         s.RGBA(255, 255, 255, 0.70),
	ControlFillHover:    s.RGBA(249, 249, 249, 0.50),
	ControlFillPressed:  s.RGBA(249, 249, 249, 0.30),
	ControlStroke:       s.RGBA(0, 0, 0, 0.06),
	ControlStrokeStrong: s.RGBA(0, 0, 0, 0.16),

	FillSubtle: s.RGBA(0, 0, 0, 0.035),
	Fill:       s.RGBA(0, 0, 0, 0.06),
	FillStrong: s.RGBA(0, 0, 0, 0.09),

	BorderHairline: s.RGBA(0, 0, 0, 0.06),
	Border:         s.RGBA(0, 0, 0, 0.10),
	BorderStrong:   s.RGBA(0, 0, 0, 0.20),
	BorderDisabled: s.RGBA(0, 0, 0, 0.05),

	// The light palette's quiet tones run darker than WinUI's text-fill
	// alphas: #72000000 over white is 3.5:1, which misses the kit's own
	// reading-contrast rule. These land at 4.7 and 4.3 on the canvas, above
	// 4.5 inside a field's fill.
	TextPrimary:     s.RGB(27, 29, 33),
	TextSecondary:   s.RGB(93, 98, 107),
	TextTertiary:    s.RGB(104, 109, 117),
	TextDescription: s.RGB(102, 107, 115),
	TextLabel:       s.RGB(61, 65, 73),
	TextPlaceholder: s.RGB(110, 115, 123),
	TextDisabled:    s.RGB(162, 166, 173),

	Icon:      s.RGB(93, 98, 107),
	IconHover: s.RGB(27, 29, 33),

	// The pressed step stays just light enough to keep white text at 4.8:1;
	// a lighter one would fade the label of a commit or a toggle held down.
	Accent:           s.RGB(0, 95, 184),
	AccentHover:      s.RGB(24, 109, 190),
	AccentActive:     s.RGB(44, 117, 188),
	AccentForeground: s.RGB(255, 255, 255),
	AccentSubtle:     s.RGBA(0, 95, 184, 0.10),
	AccentBorder:     s.RGBA(0, 95, 184, 0.32),

	Primary:           s.RGB(0, 95, 184),
	PrimaryHover:      s.RGB(24, 109, 190),
	PrimaryActive:     s.RGB(44, 117, 188),
	PrimaryForeground: s.RGB(255, 255, 255),

	Success:           s.RGB(15, 123, 15),
	SuccessHover:      s.RGB(26, 140, 26),
	SuccessActive:     s.RGB(11, 99, 11),
	SuccessForeground: s.RGB(255, 255, 255),
	SuccessSubtle:     s.RGBA(15, 123, 15, 0.08),
	SuccessBorder:     s.RGBA(15, 123, 15, 0.30),

	Warning:           s.RGB(157, 93, 0),
	WarningHover:      s.RGB(178, 108, 8),
	WarningActive:     s.RGB(133, 78, 0),
	WarningForeground: s.RGB(255, 255, 255),
	WarningSubtle:     s.RGBA(157, 93, 0, 0.08),
	WarningBorder:     s.RGBA(157, 93, 0, 0.30),

	Error:           s.RGB(196, 43, 28),
	ErrorHover:      s.RGB(217, 58, 42),
	ErrorActive:     s.RGB(164, 34, 21),
	ErrorForeground: s.RGB(255, 255, 255),
	ErrorSubtle:     s.RGBA(196, 43, 28, 0.08),
	ErrorBorder:     s.RGBA(196, 43, 28, 0.30),
	ErrorFill:       s.RGB(196, 43, 28),
	ErrorFillHover:  s.RGB(217, 58, 42),
	ErrorFillActive: s.RGB(164, 34, 21),
	ErrorOnFill:     s.RGB(255, 255, 255),

	Info:           s.RGB(0, 95, 184),
	InfoHover:      s.RGB(24, 109, 190),
	InfoActive:     s.RGB(44, 117, 188),
	InfoForeground: s.RGB(255, 255, 255),
	InfoSubtle:     s.RGBA(0, 95, 184, 0.10),
	InfoBorder:     s.RGBA(0, 95, 184, 0.32),

	RadiusXS: RadiusXS,
	RadiusSM: RadiusSM,
	RadiusMD: RadiusMD,
	RadiusLG: RadiusLG,
	RadiusXL: RadiusXL,

	FontSize:   FontSize,
	FontSizeSM: FontSizeSM,

	Font:            defaultFont,
	FocusRingWidth:  defaultFocusRingWidth,
	FocusRingOffset: defaultFocusRingOffset,
	ScrollbarWidth:  defaultScrollbarWidth,
	Spacing:         defaultSpacing,
	TooltipDelay:    defaultTooltipDelay,
}

// Dark returns the kit's dark palette.
func Dark() Tokens {
	return darkTokens
}

// Light returns the kit's light palette.
func Light() Tokens {
	return lightTokens
}

// The categorical hues after the accent, paired by appearance. They sit
// outside Tokens on purpose: they are one fixed scale of series identities,
// not surface roles a custom surface palette should reshuffle, while the
// first series' accent still follows a custom accent through Palette.Accent.
// Each hue keeps at least 4.7:1 contrast on the light surface and 5.5:1 on
// the dark surface, and none borrows a status green or red that would read
// as feedback rather than a series.
var (
	chartSeriesHuesLight = [7]s.Color{
		s.Hex("#B9500F"), // orange
		s.Hex("#0F7475"), // teal
		s.Hex("#744EC2"), // purple
		s.Hex("#B83386"), // magenta
		s.Hex("#7F7000"), // olive gold
		s.Hex("#4B51C0"), // indigo
		s.Hex("#7C4A21"), // brown
	}
	chartSeriesHuesDark = [7]s.Color{
		s.Hex("#F49A5B"),
		s.Hex("#4AC8BE"),
		s.Hex("#B39BFF"),
		s.Hex("#F07CC5"),
		s.Hex("#DFC531"),
		s.Hex("#8E97FF"),
		s.Hex("#D29A6B"),
	}
)
