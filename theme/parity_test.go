package theme

import (
	"reflect"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// The palettes are the kit's visual contract: a change here changes every
// window, so the values are frozen and a deliberate restyle has to update this
// table in the same commit.
func TestDarkPaletteIsFrozen(t *testing.T) {
	want := Tokens{
		Dark: true,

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
	checkPalette(t, Dark(), want)
}

func TestLightPaletteIsFrozen(t *testing.T) {
	want := Tokens{
		Dark: false,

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
	checkPalette(t, Light(), want)
}

// checkPalette reports the first differing field by name, so a deliberate
// restyle names the token it moved instead of printing two whole palettes.
func checkPalette(t *testing.T, got, want Tokens) {
	t.Helper()
	gv, wv := reflect.ValueOf(got), reflect.ValueOf(want)
	for i := range gv.NumField() {
		if !reflect.DeepEqual(gv.Field(i).Interface(), wv.Field(i).Interface()) {
			t.Errorf("%s = %v, want %v", gv.Type().Field(i).Name, gv.Field(i).Interface(), wv.Field(i).Interface())
		}
	}
}

// The geometry and the two settings every palette shares are the second half
// of the contract: a corner or type step change moves every control.
func TestPaletteGeometryIsFrozen(t *testing.T) {
	for _, tk := range []Tokens{Dark(), Light()} {
		cases := []struct {
			name string
			got  float32
			want float32
		}{
			{"RadiusXS", tk.RadiusXS, 2},
			{"RadiusSM", tk.RadiusSM, 4},
			{"RadiusMD", tk.RadiusMD, 4},
			{"RadiusLG", tk.RadiusLG, 8},
			{"RadiusXL", tk.RadiusXL, 8},
			{"FontSize", tk.FontSize, 14},
			{"FontSizeSM", tk.FontSizeSM, 12},
		}
		for _, tc := range cases {
			if tc.got != tc.want {
				t.Errorf("%s = %v, want %v", tc.name, tc.got, tc.want)
			}
		}
	}
	if !Dark().Dark {
		t.Error("the dark palette must mark itself dark")
	}
	if Light().Dark {
		t.Error("the light palette must not mark itself dark")
	}
}

// Compile maps the palette onto the theme native MyGo widgets draw with. A
// wrong mapping leaves the shell, the controls or the tooltip on another
// palette while the component recipes look right.
func TestCompiledThemeMatchesTheSkin(t *testing.T) {
	for _, tk := range []Tokens{Dark(), Light()} {
		th := Compile(tk)

		cases := []struct {
			name string
			got  ui.Color
			want ui.Color
		}{
			{"Background", th.Background, tk.Canvas},
			{"Surface", th.Surface, tk.ControlFill},
			{"SurfaceHover", th.SurfaceHover, tk.Fill},
			{"SurfacePressed", th.SurfacePressed, tk.FillStrong},
			{"Border", th.Border, tk.ControlStroke},
			{"Text", th.Text, tk.TextPrimary},
			{"TextMuted", th.TextMuted, tk.TextSecondary},
			{"Accent", th.Accent, tk.Accent},
			{"AccentHover", th.AccentHover, tk.AccentHover},
			{"AccentPressed", th.AccentPressed, tk.AccentActive},
			{"AccentText", th.AccentText, tk.AccentForeground},
			{"InactiveAccent", th.InactiveAccent, tk.Accent},
			{"Danger", th.Danger, tk.Error},
			{"Warning", th.Warning, tk.Warning},
			{"Success", th.Success, tk.Success},
			{"Selection", th.Selection, tk.Accent.Alpha(0.25)},
			{"Focus", th.Focus, tk.TextPrimary},
			{"Scrollbar", th.Scrollbar, tk.TextTertiary},
			{"Inverse", th.Inverse, tk.SurfaceRaised},
			{"InverseText", th.InverseText, tk.TextPrimary},
		}
		for _, tc := range cases {
			if tc.got != tc.want {
				t.Errorf("%s = %v, want %v", tc.name, tc.got, tc.want)
			}
		}

		if th.Dark != tk.Dark {
			t.Errorf("Dark = %v, want %v", th.Dark, tk.Dark)
		}
		if th.DisableAutoDimming {
			t.Error("disabled elements must dim by the kit's rule")
		}
		if got, want := th.FocusRingWidth, float32(2); got != want {
			t.Errorf("FocusRingWidth = %v, want %v", got, want)
		}
		if got, want := th.FocusRingOffset, float32(1); got != want {
			t.Errorf("FocusRingOffset = %v, want %v", got, want)
		}
		if got, want := th.ScrollbarWidth, float32(6); got != want {
			t.Errorf("ScrollbarWidth = %v, want %v", got, want)
		}
		if got, want := th.Radius, tk.RadiusSM; got != want {
			t.Errorf("Radius = %v, want %v", got, want)
		}
		if got, want := th.Spacing, float32(4); got != want {
			t.Errorf("Spacing = %v, want %v", got, want)
		}
		if got, want := th.FontSize, tk.FontSize; got != want {
			t.Errorf("FontSize = %v, want %v", got, want)
		}
		if got, want := th.Font, defaultFont; got != want {
			t.Errorf("Font = %q, want %q", got, want)
		}
		if got, want := th.TooltipDelay, 400*time.Millisecond; got != want {
			t.Errorf("TooltipDelay = %v, want %v", got, want)
		}
	}
}

// Mix keeps the color alpha-weighted, which the button's hover border and the
// tooltip's fill rely on.
func TestMixKeepsAlphaWeightedColor(t *testing.T) {
	got := Mix(ui.RGB(0, 0, 0), ui.RGB(255, 255, 255), 0.5)
	want := ui.RGB(128, 128, 128)
	if got != want {
		t.Errorf("Mix(black, white, 0.5) = %v, want %v", got, want)
	}
	if Mix(ui.Transparent, ui.Transparent, 0.5) != ui.Transparent {
		t.Error("mixing two transparent colors must stay transparent")
	}
}
