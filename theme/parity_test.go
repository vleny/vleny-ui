package theme

import (
	"reflect"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
)

// The palettes are the kit's visual contract: a change here changes every
// window, so the values are frozen and a deliberate restyle has to update this
// table in the same commit.
func TestDarkPaletteIsFrozen(t *testing.T) {
	want := Tokens{
		Dark: true,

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

		TextPrimary:     s.RGB(27, 29, 33),
		TextSecondary:   s.RGB(93, 98, 107),
		TextTertiary:    s.RGB(104, 109, 117),
		TextDescription: s.RGB(102, 107, 115),
		TextLabel:       s.RGB(61, 65, 73),
		TextPlaceholder: s.RGB(110, 115, 123),
		TextDisabled:    s.RGB(162, 166, 173),

		Icon:      s.RGB(93, 98, 107),
		IconHover: s.RGB(27, 29, 33),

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
			got  s.Color
			want s.Color
		}{
			{"Background", th.Background, tk.Canvas},
			{"Surface", th.Surface, tk.ControlFill},
			{"SurfaceHover", th.SurfaceHover, tk.Fill},
			{"SurfacePressed", th.SurfacePressed, tk.FillStrong},
			{"Border", th.Border, tk.ControlStroke},
			{"BorderStrong", th.BorderStrong, tk.ControlStrokeStrong},
			{"Text", th.Text, tk.TextPrimary},
			{"TextMuted", th.TextMuted, tk.TextSecondary},
			{"Accent", th.Accent, tk.Accent},
			{"AccentHover", th.AccentHover, tk.AccentHover},
			{"AccentPressed", th.AccentPressed, tk.AccentActive},
			{"AccentText", th.AccentText, tk.AccentForeground},
			{"MenuHighlight", th.MenuHighlight, tk.FillSubtle},
			{"MenuHighlightText", th.MenuHighlightText, tk.TextPrimary},
			{"InactiveAccent", th.InactiveAccent, s.Color{}},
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
	got := Mix(s.RGB(0, 0, 0), s.RGB(255, 255, 255), 0.5)
	want := s.RGB(128, 128, 128)
	if got != want {
		t.Errorf("Mix(black, white, 0.5) = %v, want %v", got, want)
	}
	if Mix(s.Transparent, s.Transparent, 0.5) != s.Transparent {
		t.Error("mixing two transparent colors must stay transparent")
	}
}
