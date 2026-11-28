package theme

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// The palette is the kit's visual contract: a change here changes every
// window, so the values are frozen and a deliberate restyle has to update this
// table in the same commit.
func TestDarkPaletteIsFrozen(t *testing.T) {
	tk := Dark()
	cases := []struct {
		name string
		got  ui.Color
		want ui.Color
	}{
		{"BgBase", tk.BgBase, ui.RGB(18, 19, 23)},
		{"BgContainer", tk.BgContainer, ui.RGB(28, 30, 35)},
		{"BgContainerSecondary", tk.BgContainerSecondary, ui.RGB(23, 24, 29)},
		{"BgElevated", tk.BgElevated, ui.RGB(38, 40, 46)},
		{"BgLayout", tk.BgLayout, ui.RGB(18, 19, 23)},
		{"BgSpotlight", tk.BgSpotlight, ui.RGB(48, 50, 57)},
		{"Border", tk.Border, ui.RGB(58, 61, 68)},
		{"BorderBg", tk.BorderBg, ui.RGB(28, 30, 35)},
		{"BorderDisabled", tk.BorderDisabled, ui.RGB(85, 90, 98)},
		{"BorderSecondary", tk.BorderSecondary, ui.RGB(43, 46, 51)},
		{"Error", tk.Error, ui.RGB(220, 107, 112)},
		{"ErrorActive", tk.ErrorActive, ui.RGB(191, 86, 93)},
		{"ErrorAffix", tk.ErrorAffix, ui.RGB(220, 107, 112)},
		{"ErrorBg", tk.ErrorBg, ui.RGB(37, 20, 23)},
		{"ErrorBgHover", tk.ErrorBgHover, ui.RGB(47, 25, 28)},
		{"ErrorBorder", tk.ErrorBorder, ui.RGB(96, 51, 55)},
		{"ErrorBorderHover", tk.ErrorBorderHover, ui.RGB(122, 68, 72)},
		{"ErrorFillQuaternary", tk.ErrorFillQuaternary, ui.RGBA(220, 107, 112, 0.04)},
		{"ErrorFillTertiary", tk.ErrorFillTertiary, ui.RGBA(220, 107, 112, 0.08)},
		{"ErrorHover", tk.ErrorHover, ui.RGB(235, 146, 150)},
		{"ErrorText", tk.ErrorText, ui.RGB(220, 107, 112)},
		{"ErrorTextActive", tk.ErrorTextActive, ui.RGB(191, 86, 93)},
		{"ErrorTextHover", tk.ErrorTextHover, ui.RGB(235, 146, 150)},
		{"Fill", tk.Fill, ui.RGBA(255, 255, 255, 0.16)},
		{"FillSecondary", tk.FillSecondary, ui.RGBA(255, 255, 255, 0.10)},
		{"FillTertiary", tk.FillTertiary, ui.RGBA(255, 255, 255, 0.06)},
		{"Icon", tk.Icon, ui.RGB(138, 142, 150)},
		{"IconHover", tk.IconHover, ui.RGB(198, 201, 207)},
		{"Info", tk.Info, ui.RGB(76, 179, 255)},
		{"InfoBg", tk.InfoBg, ui.RGB(0, 26, 53)},
		{"InfoBorder", tk.InfoBorder, ui.RGB(0, 83, 137)},
		{"Primary", tk.Primary, ui.RGB(205, 209, 216)},
		{"PrimaryActive", tk.PrimaryActive, ui.RGB(180, 184, 192)},
		{"PrimaryBg", tk.PrimaryBg, ui.RGB(35, 37, 43)},
		{"PrimaryBgHover", tk.PrimaryBgHover, ui.RGB(43, 45, 52)},
		{"PrimaryBorder", tk.PrimaryBorder, ui.RGB(91, 95, 103)},
		{"PrimaryBorderHover", tk.PrimaryBorderHover, ui.RGB(124, 129, 137)},
		{"PrimaryForeground", tk.PrimaryForeground, ui.RGB(23, 24, 28)},
		{"PrimaryHover", tk.PrimaryHover, ui.RGB(221, 224, 229)},
		{"PrimaryText", tk.PrimaryText, ui.RGB(205, 209, 216)},
		{"PrimaryTextActive", tk.PrimaryTextActive, ui.RGB(180, 184, 192)},
		{"PrimaryTextHover", tk.PrimaryTextHover, ui.RGB(221, 224, 229)},
		{"Success", tk.Success, ui.RGB(124, 185, 138)},
		{"SuccessActive", tk.SuccessActive, ui.RGB(99, 161, 113)},
		{"SuccessBg", tk.SuccessBg, ui.RGB(24, 35, 27)},
		{"SuccessBgHover", tk.SuccessBgHover, ui.RGB(31, 46, 34)},
		{"SuccessBorder", tk.SuccessBorder, ui.RGB(52, 84, 61)},
		{"SuccessBorderHover", tk.SuccessBorderHover, ui.RGB(67, 106, 76)},
		{"SuccessFillQuaternary", tk.SuccessFillQuaternary, ui.RGBA(124, 185, 138, 0.04)},
		{"SuccessFillTertiary", tk.SuccessFillTertiary, ui.RGBA(124, 185, 138, 0.08)},
		{"SuccessHover", tk.SuccessHover, ui.RGB(156, 203, 166)},
		{"SuccessText", tk.SuccessText, ui.RGB(124, 185, 138)},
		{"SuccessTextActive", tk.SuccessTextActive, ui.RGB(99, 161, 113)},
		{"SuccessTextHover", tk.SuccessTextHover, ui.RGB(156, 203, 166)},
		{"Text", tk.Text, ui.RGB(211, 214, 220)},
		{"TextBase", tk.TextBase, ui.RGB(224, 227, 232)},
		{"TextDescription", tk.TextDescription, ui.RGB(143, 147, 155)},
		{"TextDisabled", tk.TextDisabled, ui.RGB(90, 94, 102)},
		{"TextHeading", tk.TextHeading, ui.RGB(224, 227, 232)},
		{"TextLabel", tk.TextLabel, ui.RGB(180, 184, 192)},
		{"TextPlaceholder", tk.TextPlaceholder, ui.RGB(107, 111, 118)},
		{"TextQuaternary", tk.TextQuaternary, ui.RGB(100, 104, 111)},
		{"TextSecondary", tk.TextSecondary, ui.RGB(159, 163, 171)},
		{"TextTertiary", tk.TextTertiary, ui.RGB(133, 137, 146)},
		{"Warning", tk.Warning, ui.RGB(216, 168, 95)},
		{"WarningActive", tk.WarningActive, ui.RGB(185, 138, 64)},
		{"WarningAffix", tk.WarningAffix, ui.RGB(216, 168, 95)},
		{"WarningBg", tk.WarningBg, ui.RGB(37, 29, 17)},
		{"WarningBgHover", tk.WarningBgHover, ui.RGB(48, 37, 23)},
		{"WarningBorder", tk.WarningBorder, ui.RGB(94, 72, 38)},
		{"WarningBorderHover", tk.WarningBorderHover, ui.RGB(118, 91, 49)},
		{"WarningFillQuaternary", tk.WarningFillQuaternary, ui.RGBA(216, 168, 95, 0.04)},
		{"WarningFillTertiary", tk.WarningFillTertiary, ui.RGBA(216, 168, 95, 0.08)},
		{"WarningHover", tk.WarningHover, ui.RGB(234, 197, 140)},
		{"WarningText", tk.WarningText, ui.RGB(216, 168, 95)},
		{"WarningTextActive", tk.WarningTextActive, ui.RGB(185, 138, 64)},
		{"WarningTextHover", tk.WarningTextHover, ui.RGB(234, 197, 140)},
	}
	for _, tc := range cases {
		if tc.got != tc.want {
			t.Errorf("%s = %v, want %v", tc.name, tc.got, tc.want)
		}
	}
}

// The geometry is the second half of the contract: a corner or type step
// change moves every control, not just one.
func TestDarkPaletteGeometryIsFrozen(t *testing.T) {
	tk := Dark()
	cases := []struct {
		name string
		got  float32
		want float32
	}{
		{"BorderRadius", tk.BorderRadius, 4},
		{"BorderRadiusSM", tk.BorderRadiusSM, 4},
		{"BorderRadiusLG", tk.BorderRadiusLG, 8},
		{"BorderRadiusXS", tk.BorderRadiusXS, 2},
		{"FontSize", tk.FontSize, 14},
		{"FontSizeSM", tk.FontSizeSM, 12},
	}
	for _, tc := range cases {
		if tc.got != tc.want {
			t.Errorf("%s = %v, want %v", tc.name, tc.got, tc.want)
		}
	}
	if !tk.Dark {
		t.Error("the palette must mark itself dark")
	}
}

// Compile maps the palette onto the theme native MyGo widgets draw with. A
// wrong mapping leaves the shell, the controls or the tooltip on another
// palette while the component recipes look right.
func TestCompiledThemeMatchesTheSkin(t *testing.T) {
	tk := Dark()
	th := Compile(tk)

	cases := []struct {
		name string
		got  ui.Color
		want ui.Color
	}{
		{"Background", th.Background, tk.BgLayout},
		{"Surface", th.Surface, tk.FillTertiary},
		{"SurfaceHover", th.SurfaceHover, tk.FillSecondary},
		{"SurfacePressed", th.SurfacePressed, tk.Fill},
		{"Border", th.Border, tk.Border},
		{"Text", th.Text, tk.Text},
		{"TextMuted", th.TextMuted, tk.TextSecondary},
		{"Accent", th.Accent, tk.Primary},
		{"AccentHover", th.AccentHover, tk.PrimaryHover},
		{"AccentPressed", th.AccentPressed, tk.PrimaryActive},
		{"AccentText", th.AccentText, tk.PrimaryForeground},
		{"InactiveAccent", th.InactiveAccent, tk.Primary},
		{"Danger", th.Danger, tk.Error},
		{"Warning", th.Warning, tk.Warning},
		{"Success", th.Success, tk.Success},
		{"Selection", th.Selection, tk.Info.Alpha(0.35)},
		{"Focus", th.Focus, tk.Info.Alpha(0.9)},
		{"Scrollbar", th.Scrollbar, tk.TextQuaternary},
		{"Inverse", th.Inverse, tk.BgElevated},
		{"InverseText", th.InverseText, tk.Text},
	}
	for _, tc := range cases {
		if tc.got != tc.want {
			t.Errorf("%s = %v, want %v", tc.name, tc.got, tc.want)
		}
	}

	if !th.Dark {
		t.Error("the kit theme must be dark")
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
	if got, want := th.Radius, tk.BorderRadius; got != want {
		t.Errorf("Radius = %v, want %v", got, want)
	}
	if got, want := th.Spacing, float32(4); got != want {
		t.Errorf("Spacing = %v, want %v", got, want)
	}
	if got, want := th.FontSize, tk.FontSize; got != want {
		t.Errorf("FontSize = %v, want %v", got, want)
	}
	if got, want := th.Font, "Microsoft YaHei UI"; got != want {
		t.Errorf("Font = %q, want %q", got, want)
	}
	if got, want := th.TooltipDelay, 400*time.Millisecond; got != want {
		t.Errorf("TooltipDelay = %v, want %v", got, want)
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
