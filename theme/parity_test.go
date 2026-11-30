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
	checkPalette(t, Dark(), want)
}

func TestLightPaletteIsFrozen(t *testing.T) {
	want := Tokens{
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
			{"RadiusXL", tk.RadiusXL, 12},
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
			{"Surface", th.Surface, tk.FillSubtle},
			{"SurfaceHover", th.SurfaceHover, tk.Fill},
			{"SurfacePressed", th.SurfacePressed, tk.FillStrong},
			{"Border", th.Border, tk.Border},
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
			{"Focus", th.Focus, tk.Accent.Alpha(0.9)},
			{"Scrollbar", th.Scrollbar, tk.TextTertiary},
			{"Inverse", th.Inverse, tk.SurfaceOverlay},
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
		if got, want := th.FocusRingOffset, float32(2); got != want {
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
