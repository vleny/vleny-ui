package theme

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// Tokens is one palette and the single source every component draws from.
//
// The model is semantic, not a copy of the raw ramp: surfaces say where an
// element sits, borders carry one of three weights, and the accent is reserved
// for state. The structure follows Fluent 2 (4/8 corners, a 4px grid); the
// values are the kit's own tuning. See docs/DESIGN.md for the budget.
type Tokens struct {
	Dark bool

	// Surfaces. A window climbs from the canvas to a raised panel and an
	// overlay; the input well sits below its surface.
	Canvas         ui.Color
	Surface        ui.Color
	SurfaceRaised  ui.Color
	SurfaceOverlay ui.Color
	SurfaceInput   ui.Color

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

	// The accent marks state: focus, selection, a checked control. It never
	// fills a primary button.
	Accent           ui.Color
	AccentHover      ui.Color
	AccentActive     ui.Color
	AccentForeground ui.Color
	AccentSubtle     ui.Color
	AccentBorder     ui.Color

	// The primary action is a high-contrast neutral: near white on the dark
	// palette, near black on the light one.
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
	defaultFont                    = "Segoe UI Variable, Segoe UI, Microsoft YaHei UI"
	defaultFocusRingWidth  float32 = 2
	defaultFocusRingOffset float32 = 2
	defaultScrollbarWidth  float32 = 6
	defaultSpacing         float32 = 4
	defaultTooltipDelay            = 400 * time.Millisecond
)

var darkTokens = Tokens{
	Dark: true,

	Canvas:         ui.RGB(14, 16, 21),
	Surface:        ui.RGB(22, 25, 31),
	SurfaceRaised:  ui.RGB(31, 35, 43),
	SurfaceOverlay: ui.RGB(42, 47, 56),
	SurfaceInput:   ui.RGB(18, 21, 27),

	FillSubtle: ui.RGBA(255, 255, 255, 0.05),
	Fill:       ui.RGBA(255, 255, 255, 0.08),
	FillStrong: ui.RGBA(255, 255, 255, 0.12),

	BorderHairline: ui.RGBA(255, 255, 255, 0.06),
	Border:         ui.RGBA(255, 255, 255, 0.10),
	BorderStrong:   ui.RGBA(255, 255, 255, 0.16),
	BorderDisabled: ui.RGBA(255, 255, 255, 0.07),

	TextPrimary:     ui.RGB(230, 232, 237),
	TextSecondary:   ui.RGB(167, 172, 182),
	TextTertiary:    ui.RGB(124, 130, 141),
	TextDescription: ui.RGB(154, 160, 170),
	TextLabel:       ui.RGB(195, 199, 207),
	TextPlaceholder: ui.RGB(110, 116, 126),
	TextDisabled:    ui.RGB(86, 92, 102),

	Icon:      ui.RGB(154, 160, 170),
	IconHover: ui.RGB(230, 232, 237),

	Accent:           ui.RGB(76, 194, 255),
	AccentHover:      ui.RGB(107, 210, 255),
	AccentActive:     ui.RGB(47, 168, 224),
	AccentForeground: ui.RGB(6, 23, 36),
	AccentSubtle:     ui.RGBA(76, 194, 255, 0.12),
	AccentBorder:     ui.RGBA(76, 194, 255, 0.45),

	Primary:           ui.RGB(232, 234, 238),
	PrimaryHover:      ui.RGB(242, 243, 246),
	PrimaryActive:     ui.RGB(210, 213, 219),
	PrimaryForeground: ui.RGB(14, 16, 21),

	Success:           ui.RGB(87, 201, 138),
	SuccessHover:      ui.RGB(116, 214, 160),
	SuccessActive:     ui.RGB(67, 172, 111),
	SuccessForeground: ui.RGB(6, 20, 11),
	SuccessSubtle:     ui.RGBA(87, 201, 138, 0.10),
	SuccessBorder:     ui.RGBA(87, 201, 138, 0.35),

	Warning:           ui.RGB(227, 178, 92),
	WarningHover:      ui.RGB(240, 199, 124),
	WarningActive:     ui.RGB(201, 149, 68),
	WarningForeground: ui.RGB(26, 17, 3),
	WarningSubtle:     ui.RGBA(227, 178, 92, 0.10),
	WarningBorder:     ui.RGBA(227, 178, 92, 0.35),

	Error:           ui.RGB(236, 106, 112),
	ErrorHover:      ui.RGB(244, 138, 143),
	ErrorActive:     ui.RGB(213, 82, 90),
	ErrorForeground: ui.RGB(26, 5, 7),
	ErrorSubtle:     ui.RGBA(236, 106, 112, 0.10),
	ErrorBorder:     ui.RGBA(236, 106, 112, 0.35),
	ErrorFill:       ui.RGB(196, 58, 67),
	ErrorFillHover:  ui.RGB(213, 82, 90),
	ErrorFillActive: ui.RGB(168, 43, 51),
	ErrorOnFill:     ui.RGB(255, 255, 255),

	Info:           ui.RGB(76, 194, 255),
	InfoHover:      ui.RGB(107, 210, 255),
	InfoActive:     ui.RGB(47, 168, 224),
	InfoForeground: ui.RGB(6, 23, 36),
	InfoSubtle:     ui.RGBA(76, 194, 255, 0.12),
	InfoBorder:     ui.RGBA(76, 194, 255, 0.45),

	RadiusXS: 2,
	RadiusSM: 4,
	RadiusMD: 4,
	RadiusLG: 8,
	RadiusXL: 12,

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

	Canvas:         ui.RGB(240, 242, 245),
	Surface:        ui.RGB(255, 255, 255),
	SurfaceRaised:  ui.RGB(255, 255, 255),
	SurfaceOverlay: ui.RGB(255, 255, 255),
	SurfaceInput:   ui.RGB(255, 255, 255),

	FillSubtle: ui.RGBA(0, 0, 0, 0.04),
	Fill:       ui.RGBA(0, 0, 0, 0.06),
	FillStrong: ui.RGBA(0, 0, 0, 0.09),

	BorderHairline: ui.RGBA(0, 0, 0, 0.07),
	Border:         ui.RGBA(0, 0, 0, 0.14),
	BorderStrong:   ui.RGBA(0, 0, 0, 0.24),
	BorderDisabled: ui.RGBA(0, 0, 0, 0.08),

	TextPrimary:     ui.RGB(23, 26, 31),
	TextSecondary:   ui.RGB(91, 97, 107),
	TextTertiary:    ui.RGB(126, 132, 142),
	TextDescription: ui.RGB(102, 108, 118),
	TextLabel:       ui.RGB(60, 66, 75),
	TextPlaceholder: ui.RGB(138, 144, 153),
	TextDisabled:    ui.RGB(166, 171, 179),

	Icon:      ui.RGB(91, 97, 107),
	IconHover: ui.RGB(23, 26, 31),

	Accent:           ui.RGB(15, 108, 189),
	AccentHover:      ui.RGB(17, 94, 163),
	AccentActive:     ui.RGB(12, 74, 130),
	AccentForeground: ui.RGB(255, 255, 255),
	AccentSubtle:     ui.RGBA(15, 108, 189, 0.08),
	AccentBorder:     ui.RGBA(15, 108, 189, 0.32),

	Primary:           ui.RGB(26, 29, 35),
	PrimaryHover:      ui.RGB(42, 46, 53),
	PrimaryActive:     ui.RGB(14, 16, 21),
	PrimaryForeground: ui.RGB(255, 255, 255),

	Success:           ui.RGB(31, 122, 70),
	SuccessHover:      ui.RGB(42, 143, 85),
	SuccessActive:     ui.RGB(23, 96, 56),
	SuccessForeground: ui.RGB(255, 255, 255),
	SuccessSubtle:     ui.RGBA(31, 122, 70, 0.08),
	SuccessBorder:     ui.RGBA(31, 122, 70, 0.30),

	Warning:           ui.RGB(138, 90, 18),
	WarningHover:      ui.RGB(160, 106, 28),
	WarningActive:     ui.RGB(112, 72, 13),
	WarningForeground: ui.RGB(255, 255, 255),
	WarningSubtle:     ui.RGBA(138, 90, 18, 0.08),
	WarningBorder:     ui.RGBA(138, 90, 18, 0.30),

	Error:           ui.RGB(176, 42, 51),
	ErrorHover:      ui.RGB(196, 58, 67),
	ErrorActive:     ui.RGB(143, 31, 39),
	ErrorForeground: ui.RGB(255, 255, 255),
	ErrorSubtle:     ui.RGBA(176, 42, 51, 0.08),
	ErrorBorder:     ui.RGBA(176, 42, 51, 0.30),
	ErrorFill:       ui.RGB(176, 42, 51),
	ErrorFillHover:  ui.RGB(196, 58, 67),
	ErrorFillActive: ui.RGB(143, 31, 39),
	ErrorOnFill:     ui.RGB(255, 255, 255),

	Info:           ui.RGB(15, 108, 189),
	InfoHover:      ui.RGB(17, 94, 163),
	InfoActive:     ui.RGB(12, 74, 130),
	InfoForeground: ui.RGB(255, 255, 255),
	InfoSubtle:     ui.RGBA(15, 108, 189, 0.08),
	InfoBorder:     ui.RGBA(15, 108, 189, 0.32),

	RadiusXS: 2,
	RadiusSM: 4,
	RadiusMD: 4,
	RadiusLG: 8,
	RadiusXL: 12,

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
