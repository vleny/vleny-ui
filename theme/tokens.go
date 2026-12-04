package theme

import (
	"time"

	"github.com/egoist/mygo/ui"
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
	Canvas         ui.Color
	Surface        ui.Color
	SurfaceRaised  ui.Color
	SurfaceOverlay ui.Color
	// SurfaceInput is a text field's fill. It is translucent, so a field sits
	// in the same layer as the card or canvas behind it.
	SurfaceInput ui.Color

	// Control surfaces. A button, a field or a trigger is the same translucent
	// fill WinUI calls the control fill; pressed is quieter than rest, as on
	// Windows 11.
	ControlFill        ui.Color
	ControlFillHover   ui.Color
	ControlFillPressed ui.Color
	// ControlStroke and ControlStrokeStrong are the two ends of the one-pixel
	// control edge: a raised button gathers the stronger end at its top, a
	// text field at its bottom.
	ControlStroke       ui.Color
	ControlStrokeStrong ui.Color

	// Fills layer over a surface for hover, selected and pressed states.
	FillSubtle ui.Color
	Fill       ui.Color
	FillStrong ui.Color

	// Borders carry one of three weights: a rule, a control's edge, and the
	// stronger edge a hover or a selection takes.
	BorderHairline ui.Color
	Border         ui.Color
	BorderStrong   ui.Color
	BorderDisabled ui.Color

	// Text runs from a heading down to a placeholder.
	TextPrimary     ui.Color
	TextSecondary   ui.Color
	TextTertiary    ui.Color
	TextDescription ui.Color
	TextLabel       ui.Color
	TextPlaceholder ui.Color
	TextDisabled    ui.Color

	Icon      ui.Color
	IconHover ui.Color

	// The accent marks the primary action and state: focus, selection, a
	// checked control. It is Win11's accent, so a primary button takes it.
	Accent           ui.Color
	AccentHover      ui.Color
	AccentActive     ui.Color
	AccentForeground ui.Color
	AccentSubtle     ui.Color
	AccentBorder     ui.Color

	// The primary action fills with the accent ramp. The fields stay separate
	// so a palette can tune a commit apart from a state without forking the
	// accent.
	Primary           ui.Color
	PrimaryHover      ui.Color
	PrimaryActive     ui.Color
	PrimaryForeground ui.Color

	// Status tones keep their meaning at a lower saturation. The tinted
	// backgrounds are alpha, so they sit on any surface.
	Success           ui.Color
	SuccessHover      ui.Color
	SuccessActive     ui.Color
	SuccessForeground ui.Color
	SuccessSubtle     ui.Color
	SuccessBorder     ui.Color

	Warning           ui.Color
	WarningHover      ui.Color
	WarningActive     ui.Color
	WarningForeground ui.Color
	WarningSubtle     ui.Color
	WarningBorder     ui.Color

	Error           ui.Color
	ErrorHover      ui.Color
	ErrorActive     ui.Color
	ErrorForeground ui.Color
	ErrorSubtle     ui.Color
	ErrorBorder     ui.Color
	// ErrorFill is the solid surface of a destructive commit, with its own
	// three states so the fill stays readable under white text.
	ErrorFill       ui.Color
	ErrorFillHover  ui.Color
	ErrorFillActive ui.Color
	ErrorOnFill     ui.Color

	// Info is the accent; a separate information hue would add a second
	// saturated color for no new meaning.
	Info           ui.Color
	InfoHover      ui.Color
	InfoActive     ui.Color
	InfoForeground ui.Color
	InfoSubtle     ui.Color
	InfoBorder     ui.Color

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
	defaultSpacing         float32 = 4
	defaultTooltipDelay            = 400 * time.Millisecond
)

var darkTokens = Tokens{
	Dark: true,

	// #1F2124, Win11's #202020 with the kit's cool cast.
	Canvas:         ui.RGB(31, 33, 36),
	Surface:        ui.RGB(37, 40, 44),
	SurfaceRaised:  ui.RGB(43, 46, 51),
	SurfaceOverlay: ui.RGB(52, 55, 61),
	SurfaceInput:   ui.RGBA(255, 255, 255, 0.059),

	ControlFill:         ui.RGBA(255, 255, 255, 0.059),
	ControlFillHover:    ui.RGBA(255, 255, 255, 0.082),
	ControlFillPressed:  ui.RGBA(255, 255, 255, 0.031),
	ControlStroke:       ui.RGBA(255, 255, 255, 0.07),
	ControlStrokeStrong: ui.RGBA(255, 255, 255, 0.10),

	FillSubtle: ui.RGBA(255, 255, 255, 0.04),
	Fill:       ui.RGBA(255, 255, 255, 0.07),
	FillStrong: ui.RGBA(255, 255, 255, 0.11),

	BorderHairline: ui.RGBA(255, 255, 255, 0.06),
	Border:         ui.RGBA(255, 255, 255, 0.08),
	BorderStrong:   ui.RGBA(255, 255, 255, 0.14),
	BorderDisabled: ui.RGBA(255, 255, 255, 0.05),

	TextPrimary:     ui.RGB(255, 255, 255),
	TextSecondary:   ui.RGB(195, 199, 205),
	TextTertiary:    ui.RGB(150, 156, 164),
	TextDescription: ui.RGB(173, 179, 187),
	TextLabel:       ui.RGB(214, 218, 224),
	TextPlaceholder: ui.RGB(138, 144, 152),
	TextDisabled:    ui.RGB(113, 119, 127),

	Icon:      ui.RGB(170, 176, 184),
	IconHover: ui.RGB(255, 255, 255),

	Accent:           ui.RGB(96, 205, 255),
	AccentHover:      ui.RGB(90, 188, 233),
	AccentActive:     ui.RGB(83, 170, 210),
	AccentForeground: ui.RGB(0, 0, 0),
	AccentSubtle:     ui.RGBA(96, 205, 255, 0.12),
	AccentBorder:     ui.RGBA(96, 205, 255, 0.40),

	Primary:           ui.RGB(96, 205, 255),
	PrimaryHover:      ui.RGB(90, 188, 233),
	PrimaryActive:     ui.RGB(83, 170, 210),
	PrimaryForeground: ui.RGB(0, 0, 0),

	Success:           ui.RGB(108, 203, 95),
	SuccessHover:      ui.RGB(125, 214, 113),
	SuccessActive:     ui.RGB(92, 184, 79),
	SuccessForeground: ui.RGB(4, 21, 5),
	SuccessSubtle:     ui.RGBA(108, 203, 95, 0.10),
	SuccessBorder:     ui.RGBA(108, 203, 95, 0.35),

	Warning:           ui.RGB(252, 225, 0),
	WarningHover:      ui.RGB(255, 235, 77),
	WarningActive:     ui.RGB(224, 200, 0),
	WarningForeground: ui.RGB(26, 22, 0),
	WarningSubtle:     ui.RGBA(252, 225, 0, 0.10),
	WarningBorder:     ui.RGBA(252, 225, 0, 0.35),

	Error:           ui.RGB(255, 153, 164),
	ErrorHover:      ui.RGB(255, 179, 188),
	ErrorActive:     ui.RGB(230, 130, 142),
	ErrorForeground: ui.RGB(42, 0, 3),
	ErrorSubtle:     ui.RGBA(255, 153, 164, 0.10),
	ErrorBorder:     ui.RGBA(255, 153, 164, 0.35),
	ErrorFill:       ui.RGB(196, 43, 28),
	ErrorFillHover:  ui.RGB(217, 58, 42),
	ErrorFillActive: ui.RGB(164, 34, 21),
	ErrorOnFill:     ui.RGB(255, 255, 255),

	Info:           ui.RGB(96, 205, 255),
	InfoHover:      ui.RGB(90, 188, 233),
	InfoActive:     ui.RGB(83, 170, 210),
	InfoForeground: ui.RGB(0, 0, 0),
	InfoSubtle:     ui.RGBA(96, 205, 255, 0.12),
	InfoBorder:     ui.RGBA(96, 205, 255, 0.40),

	RadiusXS: 2,
	RadiusSM: 4,
	RadiusMD: 4,
	RadiusLG: 8,
	RadiusXL: 8,

	FontSize:   14,
	FontSizeSM: 12,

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
	Canvas:         ui.RGB(242, 243, 245),
	Surface:        ui.RGB(248, 249, 251),
	SurfaceRaised:  ui.RGB(255, 255, 255),
	SurfaceOverlay: ui.RGB(255, 255, 255),
	SurfaceInput:   ui.RGBA(255, 255, 255, 0.70),

	ControlFill:         ui.RGBA(255, 255, 255, 0.70),
	ControlFillHover:    ui.RGBA(249, 249, 249, 0.50),
	ControlFillPressed:  ui.RGBA(249, 249, 249, 0.30),
	ControlStroke:       ui.RGBA(0, 0, 0, 0.06),
	ControlStrokeStrong: ui.RGBA(0, 0, 0, 0.16),

	FillSubtle: ui.RGBA(0, 0, 0, 0.035),
	Fill:       ui.RGBA(0, 0, 0, 0.06),
	FillStrong: ui.RGBA(0, 0, 0, 0.09),

	BorderHairline: ui.RGBA(0, 0, 0, 0.06),
	Border:         ui.RGBA(0, 0, 0, 0.10),
	BorderStrong:   ui.RGBA(0, 0, 0, 0.20),
	BorderDisabled: ui.RGBA(0, 0, 0, 0.05),

	// The light palette's quiet tones run darker than WinUI's text-fill
	// alphas: #72000000 over white is 3.5:1, which misses the kit's own
	// reading-contrast rule. These land at 4.7 and 4.3 on the canvas, above
	// 4.5 inside a field's fill.
	TextPrimary:     ui.RGB(27, 29, 33),
	TextSecondary:   ui.RGB(93, 98, 107),
	TextTertiary:    ui.RGB(104, 109, 117),
	TextDescription: ui.RGB(102, 107, 115),
	TextLabel:       ui.RGB(61, 65, 73),
	TextPlaceholder: ui.RGB(110, 115, 123),
	TextDisabled:    ui.RGB(162, 166, 173),

	Icon:      ui.RGB(93, 98, 107),
	IconHover: ui.RGB(27, 29, 33),

	Accent:           ui.RGB(0, 95, 184),
	AccentHover:      ui.RGB(24, 109, 190),
	AccentActive:     ui.RGB(49, 124, 196),
	AccentForeground: ui.RGB(255, 255, 255),
	AccentSubtle:     ui.RGBA(0, 95, 184, 0.10),
	AccentBorder:     ui.RGBA(0, 95, 184, 0.32),

	Primary:           ui.RGB(0, 95, 184),
	PrimaryHover:      ui.RGB(24, 109, 190),
	PrimaryActive:     ui.RGB(49, 124, 196),
	PrimaryForeground: ui.RGB(255, 255, 255),

	Success:           ui.RGB(15, 123, 15),
	SuccessHover:      ui.RGB(26, 140, 26),
	SuccessActive:     ui.RGB(11, 99, 11),
	SuccessForeground: ui.RGB(255, 255, 255),
	SuccessSubtle:     ui.RGBA(15, 123, 15, 0.08),
	SuccessBorder:     ui.RGBA(15, 123, 15, 0.30),

	Warning:           ui.RGB(157, 93, 0),
	WarningHover:      ui.RGB(178, 108, 8),
	WarningActive:     ui.RGB(133, 78, 0),
	WarningForeground: ui.RGB(255, 255, 255),
	WarningSubtle:     ui.RGBA(157, 93, 0, 0.08),
	WarningBorder:     ui.RGBA(157, 93, 0, 0.30),

	Error:           ui.RGB(196, 43, 28),
	ErrorHover:      ui.RGB(217, 58, 42),
	ErrorActive:     ui.RGB(164, 34, 21),
	ErrorForeground: ui.RGB(255, 255, 255),
	ErrorSubtle:     ui.RGBA(196, 43, 28, 0.08),
	ErrorBorder:     ui.RGBA(196, 43, 28, 0.30),
	ErrorFill:       ui.RGB(196, 43, 28),
	ErrorFillHover:  ui.RGB(217, 58, 42),
	ErrorFillActive: ui.RGB(164, 34, 21),
	ErrorOnFill:     ui.RGB(255, 255, 255),

	Info:           ui.RGB(0, 95, 184),
	InfoHover:      ui.RGB(24, 109, 190),
	InfoActive:     ui.RGB(49, 124, 196),
	InfoForeground: ui.RGB(255, 255, 255),
	InfoSubtle:     ui.RGBA(0, 95, 184, 0.10),
	InfoBorder:     ui.RGBA(0, 95, 184, 0.32),

	RadiusXS: 2,
	RadiusSM: 4,
	RadiusMD: 4,
	RadiusLG: 8,
	RadiusXL: 8,

	FontSize:   14,
	FontSizeSM: 12,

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
