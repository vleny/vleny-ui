package theme

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// Tokens is the Vleny dark palette and the single source every component
// draws from. The structure follows Fluent 2 (4/8 corners, a 4px grid); the
// values are the kit's own tuning: surfaces climb in small steps away from the
// canvas, text greys stay off both ends, and status colors drop their
// saturation so a tinted background stays a step away from the container.
type Tokens struct {
	Dark bool

	// Surfaces climb in small steps away from the canvas.
	BgBase               ui.Color
	BgLayout             ui.Color
	BgContainerSecondary ui.Color
	BgContainer          ui.Color
	BgElevated           ui.Color
	BgSpotlight          ui.Color

	// Fills layer over a surface for hover, pressed and selected states.
	Fill          ui.Color
	FillSecondary ui.Color
	FillTertiary  ui.Color

	// Borders carry the panel structure, so they are brighter than a
	// near-invisible rule.
	Border          ui.Color
	BorderBg        ui.Color
	BorderSecondary ui.Color
	BorderDisabled  ui.Color

	// Text runs from a heading down to a placeholder. The greys above the
	// quaternary step stay above 4.5:1 on a container; the lower steps are
	// for disabled labels and scrollbars.
	Text            ui.Color
	TextBase        ui.Color
	TextHeading     ui.Color
	TextSecondary   ui.Color
	TextTertiary    ui.Color
	TextQuaternary  ui.Color
	TextDescription ui.Color
	TextLabel       ui.Color
	TextDisabled    ui.Color
	TextPlaceholder ui.Color

	Icon      ui.Color
	IconHover ui.Color

	// The primary action is a light button on the dark page, not a white one.
	Primary            ui.Color
	PrimaryHover       ui.Color
	PrimaryActive      ui.Color
	PrimaryText        ui.Color
	PrimaryTextHover   ui.Color
	PrimaryTextActive  ui.Color
	PrimaryForeground  ui.Color
	PrimaryBg          ui.Color
	PrimaryBgHover     ui.Color
	PrimaryBorder      ui.Color
	PrimaryBorderHover ui.Color

	// Status tones keep their meaning at a lower saturation, and each tinted
	// background stays a step away from the container under it.
	Success               ui.Color
	SuccessHover          ui.Color
	SuccessActive         ui.Color
	SuccessText           ui.Color
	SuccessTextHover      ui.Color
	SuccessTextActive     ui.Color
	SuccessBg             ui.Color
	SuccessBgHover        ui.Color
	SuccessBorder         ui.Color
	SuccessBorderHover    ui.Color
	SuccessFillTertiary   ui.Color
	SuccessFillQuaternary ui.Color

	Error               ui.Color
	ErrorHover          ui.Color
	ErrorActive         ui.Color
	ErrorText           ui.Color
	ErrorTextHover      ui.Color
	ErrorTextActive     ui.Color
	ErrorAffix          ui.Color
	ErrorBg             ui.Color
	ErrorBgHover        ui.Color
	ErrorBorder         ui.Color
	ErrorBorderHover    ui.Color
	ErrorFillTertiary   ui.Color
	ErrorFillQuaternary ui.Color

	Warning               ui.Color
	WarningHover          ui.Color
	WarningActive         ui.Color
	WarningText           ui.Color
	WarningTextHover      ui.Color
	WarningTextActive     ui.Color
	WarningAffix          ui.Color
	WarningBg             ui.Color
	WarningBgHover        ui.Color
	WarningBorder         ui.Color
	WarningBorderHover    ui.Color
	WarningFillTertiary   ui.Color
	WarningFillQuaternary ui.Color

	// Info and the focus ring keep their saturated blue: they mark focus and
	// information, and a washed blue would read as disabled.
	Info       ui.Color
	InfoBg     ui.Color
	InfoBorder ui.Color

	// Geometry.
	BorderRadius   float32
	BorderRadiusSM float32
	// BorderRadiusMD is the step between a control's 4 and a panel's 8: a
	// block-sized icon button takes it.
	BorderRadiusMD float32
	BorderRadiusLG float32
	BorderRadiusXS float32
	FontSize       float32
	FontSizeSM     float32

	// The compiled theme's own settings. A palette that leaves one zero takes
	// the kit's default in Compile, so a hand-built Tokens still compiles.
	Font            string
	FocusRingWidth  float32
	FocusRingOffset float32
	ScrollbarWidth  float32
	Spacing         float32
	TooltipDelay    time.Duration
}

// The compiled theme's defaults, used when a palette leaves a field zero.
const (
	defaultFont                    = "Microsoft YaHei UI"
	defaultFocusRingWidth  float32 = 2
	defaultFocusRingOffset float32 = 2
	defaultScrollbarWidth  float32 = 6
	defaultSpacing         float32 = 4
	defaultTooltipDelay            = 400 * time.Millisecond
)

var darkTokens = Tokens{
	Dark: true,

	BgBase:               ui.RGB(18, 19, 23),
	BgLayout:             ui.RGB(18, 19, 23),
	BgContainerSecondary: ui.RGB(23, 24, 29),
	BgContainer:          ui.RGB(28, 30, 35),
	BgElevated:           ui.RGB(38, 40, 46),
	BgSpotlight:          ui.RGB(48, 50, 57),

	Fill:          ui.RGBA(255, 255, 255, 0.16),
	FillSecondary: ui.RGBA(255, 255, 255, 0.10),
	FillTertiary:  ui.RGBA(255, 255, 255, 0.06),

	Border:          ui.RGB(58, 61, 68),
	BorderBg:        ui.RGB(28, 30, 35),
	BorderSecondary: ui.RGB(43, 46, 51),
	BorderDisabled:  ui.RGB(85, 90, 98),

	Text:            ui.RGB(211, 214, 220),
	TextBase:        ui.RGB(224, 227, 232),
	TextHeading:     ui.RGB(224, 227, 232),
	TextSecondary:   ui.RGB(159, 163, 171),
	TextTertiary:    ui.RGB(133, 137, 146),
	TextQuaternary:  ui.RGB(100, 104, 111),
	TextDescription: ui.RGB(143, 147, 155),
	TextLabel:       ui.RGB(180, 184, 192),
	TextDisabled:    ui.RGB(90, 94, 102),
	TextPlaceholder: ui.RGB(107, 111, 118),

	Icon:      ui.RGB(138, 142, 150),
	IconHover: ui.RGB(198, 201, 207),

	Primary:            ui.RGB(205, 209, 216),
	PrimaryHover:       ui.RGB(221, 224, 229),
	PrimaryActive:      ui.RGB(180, 184, 192),
	PrimaryText:        ui.RGB(205, 209, 216),
	PrimaryTextHover:   ui.RGB(221, 224, 229),
	PrimaryTextActive:  ui.RGB(180, 184, 192),
	PrimaryForeground:  ui.RGB(23, 24, 28),
	PrimaryBg:          ui.RGB(35, 37, 43),
	PrimaryBgHover:     ui.RGB(43, 45, 52),
	PrimaryBorder:      ui.RGB(91, 95, 103),
	PrimaryBorderHover: ui.RGB(124, 129, 137),

	Success:               ui.RGB(124, 185, 138),
	SuccessHover:          ui.RGB(156, 203, 166),
	SuccessActive:         ui.RGB(99, 161, 113),
	SuccessText:           ui.RGB(124, 185, 138),
	SuccessTextHover:      ui.RGB(156, 203, 166),
	SuccessTextActive:     ui.RGB(99, 161, 113),
	SuccessBg:             ui.RGB(24, 35, 27),
	SuccessBgHover:        ui.RGB(31, 46, 34),
	SuccessBorder:         ui.RGB(52, 84, 61),
	SuccessBorderHover:    ui.RGB(67, 106, 76),
	SuccessFillTertiary:   ui.RGBA(124, 185, 138, 0.08),
	SuccessFillQuaternary: ui.RGBA(124, 185, 138, 0.04),

	Error:               ui.RGB(220, 107, 112),
	ErrorHover:          ui.RGB(235, 146, 150),
	ErrorActive:         ui.RGB(191, 86, 93),
	ErrorText:           ui.RGB(220, 107, 112),
	ErrorTextHover:      ui.RGB(235, 146, 150),
	ErrorTextActive:     ui.RGB(191, 86, 93),
	ErrorAffix:          ui.RGB(220, 107, 112),
	ErrorBg:             ui.RGB(37, 20, 23),
	ErrorBgHover:        ui.RGB(47, 25, 28),
	ErrorBorder:         ui.RGB(96, 51, 55),
	ErrorBorderHover:    ui.RGB(122, 68, 72),
	ErrorFillTertiary:   ui.RGBA(220, 107, 112, 0.08),
	ErrorFillQuaternary: ui.RGBA(220, 107, 112, 0.04),

	Warning:               ui.RGB(216, 168, 95),
	WarningHover:          ui.RGB(234, 197, 140),
	WarningActive:         ui.RGB(185, 138, 64),
	WarningText:           ui.RGB(216, 168, 95),
	WarningTextHover:      ui.RGB(234, 197, 140),
	WarningTextActive:     ui.RGB(185, 138, 64),
	WarningAffix:          ui.RGB(216, 168, 95),
	WarningBg:             ui.RGB(37, 29, 17),
	WarningBgHover:        ui.RGB(48, 37, 23),
	WarningBorder:         ui.RGB(94, 72, 38),
	WarningBorderHover:    ui.RGB(118, 91, 49),
	WarningFillTertiary:   ui.RGBA(216, 168, 95, 0.08),
	WarningFillQuaternary: ui.RGBA(216, 168, 95, 0.04),

	Info:       ui.RGB(76, 179, 255),
	InfoBg:     ui.RGB(0, 26, 53),
	InfoBorder: ui.RGB(0, 83, 137),

	BorderRadius:   4,
	BorderRadiusSM: 4,
	BorderRadiusMD: 6,
	BorderRadiusLG: 8,
	BorderRadiusXS: 2,
	FontSize:       14,
	FontSizeSM:     12,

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
