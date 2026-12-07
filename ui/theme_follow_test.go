package vlenyui

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// The kit's roles are package values: Palette tokens or LightDark pairs. These
// tests pin that a control recipe names the role it should, that a foreign
// theme falls back to its own appearance instead of the kit's dark palette, and
// that a runtime switch reaches the tokens.

func TestControlLookUsesRoles(t *testing.T) {
	tests := []struct {
		name   string
		kind   controlSurface
		wantBG s.Color
		wantFG s.Color
	}{
		{"raised", controlSurfaceRaised, theme.ControlFill, theme.TextPrimary},
		{"input", controlSurfaceInput, theme.SurfaceInput, theme.TextPrimary},
		{"read-only", controlSurfaceReadOnly, theme.Surface, theme.TextSecondary},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if bg, fg := controlLook(tt.kind); bg != tt.wantBG || fg != tt.wantFG {
				t.Errorf("controlLook(%v) = %v, %v; want %v, %v", tt.kind, bg, fg, tt.wantBG, tt.wantFG)
			}
		})
	}
}

func TestCardColorsUseRoles(t *testing.T) {
	tests := []struct {
		name       string
		appearance CardAppearance
		state      cardState
		wantBG     s.Color
		wantEdge   s.Color
	}{
		{"filled", CardFilled, cardRest, theme.SurfaceRaised, theme.BorderHairline},
		{"filled hover", CardFilled, cardHovered, theme.SurfaceRaisedHover, theme.BorderHairline},
		{"filled pressed", CardFilled, cardPressed, theme.SurfaceRaisedPressed, theme.BorderHairline},
		{"outline", CardOutline, cardRest, s.Transparent, theme.Border},
		{"subtle", CardSubtle, cardRest, s.Transparent, s.Transparent},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if bg, edge := cardColors(tt.appearance, tt.state); bg != tt.wantBG || edge != tt.wantEdge {
				t.Errorf("cardColors(%v, %v) = %v, %v; want %v, %v", tt.appearance, tt.state, bg, edge, tt.wantBG, tt.wantEdge)
			}
		})
	}
}

// A theme the kit did not compile reads the kit palette of its own appearance,
// not the dark one. That keeps a light native theme from mixing with dark kit
// roles.
func TestThemeOfFallsBackToAppearance(t *testing.T) {
	if theme.OfTheme(ui.LightTheme()).Dark {
		t.Error("a light foreign theme read dark tokens")
	}
	if !theme.OfTheme(ui.DarkTheme()).Dark {
		t.Error("a dark foreign theme read light tokens")
	}
}

// A runtime switch through theme.Apply reaches theme.Of without rebuilding the
// view: the effect reads the tokens after the window's theme changed.
func TestRuntimeThemeSwitchReachesTokens(t *testing.T) {
	light := ui.NewSignal(false)
	var seen []bool
	tr := ui.NewTester(func() {
		ui.Effect(func() {
			if light.Get() {
				theme.Apply(theme.Light())
			} else {
				theme.Apply(theme.Dark())
			}
			seen = append(seen, theme.Of().Dark)
		})
		ui.Text("x")
	}, 100, 50)
	tr.Frame()
	if len(seen) == 0 || !seen[len(seen)-1] {
		t.Fatalf("initial tokens are not dark: %v", seen)
	}
	light.Set(true)
	tr.Frame()
	if len(seen) == 0 || seen[len(seen)-1] {
		t.Fatalf("after switching to light, tokens are still dark: %v", seen)
	}
}

// The palette roles are what the static surfaces name instead of a token: the
// status and title bands take Background, a control's shared fill is Surface,
// and the raised panels take Inverse. Compile is where those roles are mapped,
// so the mapping is what proves the palette names follow the theme.
func TestPaletteRolesFollowTheme(t *testing.T) {
	darkTokens, lightTokens := theme.Dark(), theme.Light()
	dark, light := theme.Compile(darkTokens), theme.Compile(lightTokens)
	tests := []struct {
		name       string
		darkRole   s.Color
		darkToken  s.Color
		lightRole  s.Color
		lightToken s.Color
	}{
		{"Background", dark.Background, darkTokens.Canvas, light.Background, lightTokens.Canvas},
		{"Surface", dark.Surface, darkTokens.ControlFill, light.Surface, lightTokens.ControlFill},
		{"SurfaceHover", dark.SurfaceHover, darkTokens.Fill, light.SurfaceHover, lightTokens.Fill},
		{"SurfacePressed", dark.SurfacePressed, darkTokens.FillStrong, light.SurfacePressed, lightTokens.FillStrong},
		{"Border", dark.Border, darkTokens.ControlStroke, light.Border, lightTokens.ControlStroke},
		{"Text", dark.Text, darkTokens.TextPrimary, light.Text, lightTokens.TextPrimary},
		{"TextMuted", dark.TextMuted, darkTokens.TextSecondary, light.TextMuted, lightTokens.TextSecondary},
		{"Accent", dark.Accent, darkTokens.Accent, light.Accent, lightTokens.Accent},
		{"Inverse", dark.Inverse, darkTokens.SurfaceRaised, light.Inverse, lightTokens.SurfaceRaised},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.darkRole != tt.darkToken {
				t.Errorf("dark %v role = %v, want the token %v", tt.name, tt.darkRole, tt.darkToken)
			}
			if tt.lightRole != tt.lightToken {
				t.Errorf("light %v role = %v, want the token %v", tt.name, tt.lightRole, tt.lightToken)
			}
			if tt.darkRole == tt.lightRole {
				t.Errorf("%v role does not change with the palette: %v", tt.name, tt.darkRole)
			}
		})
	}
}
