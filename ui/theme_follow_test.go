package vlenyui

import (
	"testing"

	s "github.com/egoist/mygo/style"

	"github.com/vleny/vleny-ui/theme"
)

// A control picks its colors through a small selector over *theme.Tokens and
// binds the result with themed/Dynamic. These tests prove each selector takes
// the dark and the light palette and changes with it, so a binding made at
// build reads the new tokens after a theme change instead of keeping the
// first palette.

func TestControlLookFollowsTheme(t *testing.T) {
	dark, light := theme.Dark(), theme.Light()
	tests := []struct {
		name             string
		kind             controlSurface
		darkBG, darkFG   s.Color
		lightBG, lightFG s.Color
	}{
		{"raised", controlSurfaceRaised, dark.ControlFill, dark.TextPrimary, light.ControlFill, light.TextPrimary},
		{"input", controlSurfaceInput, dark.SurfaceInput, dark.TextPrimary, light.SurfaceInput, light.TextPrimary},
		{"read-only", controlSurfaceReadOnly, dark.Surface, dark.TextSecondary, light.Surface, light.TextSecondary},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if bg, fg := controlLook(&dark, tt.kind); bg != tt.darkBG || fg != tt.darkFG {
				t.Errorf("dark controlLook(%v) = %v, %v; want %v, %v", tt.kind, bg, fg, tt.darkBG, tt.darkFG)
			}
			if bg, fg := controlLook(&light, tt.kind); bg != tt.lightBG || fg != tt.lightFG {
				t.Errorf("light controlLook(%v) = %v, %v; want %v, %v", tt.kind, bg, fg, tt.lightBG, tt.lightFG)
			}
			if tt.darkBG == tt.lightBG {
				t.Errorf("%v fill does not change with the palette: %v", tt.name, tt.darkBG)
			}
			if tt.darkFG == tt.lightFG {
				t.Errorf("%v text does not change with the palette: %v", tt.name, tt.darkFG)
			}
		})
	}
}

func TestCardColorsFollowTheme(t *testing.T) {
	dark, light := theme.Dark(), theme.Light()
	tests := []struct {
		name        string
		appearance  CardAppearance
		darkBG      s.Color
		lightBG     s.Color
		darkEdge    s.Color
		lightEdge   s.Color
		bgChanges   bool
		edgeChanges bool
	}{
		{"filled", CardFilled, dark.SurfaceRaised, light.SurfaceRaised, dark.BorderHairline, light.BorderHairline, true, true},
		{"outline", CardOutline, s.Transparent, s.Transparent, dark.Border, light.Border, false, true},
		{"subtle", CardSubtle, s.Transparent, s.Transparent, s.Transparent, s.Transparent, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if bg, edge := cardColors(&dark, tt.appearance, cardRest); bg != tt.darkBG || edge != tt.darkEdge {
				t.Errorf("dark cardColors(%v) = %v, %v; want %v, %v", tt.appearance, bg, edge, tt.darkBG, tt.darkEdge)
			}
			if bg, edge := cardColors(&light, tt.appearance, cardRest); bg != tt.lightBG || edge != tt.lightEdge {
				t.Errorf("light cardColors(%v) = %v, %v; want %v, %v", tt.appearance, bg, edge, tt.lightBG, tt.lightEdge)
			}
			if tt.bgChanges == (tt.darkBG == tt.lightBG) {
				t.Errorf("%v fill change = %v, want %v", tt.name, !tt.bgChanges, tt.bgChanges)
			}
			if tt.edgeChanges == (tt.darkEdge == tt.lightEdge) {
				t.Errorf("%v edge change = %v, want %v", tt.name, !tt.edgeChanges, tt.edgeChanges)
			}
		})
	}

	// The pointer states take the theme's fill layers too, so a clickable
	// card's hover and press follow the palette.
	for _, state := range []cardState{cardHovered, cardPressed} {
		darkBG, _ := cardColors(&dark, CardFilled, state)
		lightBG, _ := cardColors(&light, CardFilled, state)
		if darkBG == lightBG {
			t.Errorf("CardFilled state %v fill does not change with the palette: %v", state, darkBG)
		}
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
