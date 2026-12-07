package theme

import (
	"testing"

	s "github.com/egoist/mygo/style"
)

// A package role must resolve to the kit value it names, and the kit's own
// border ladder must stay apart from the native control stroke it compiles to.
func TestRolesResolveByAppearance(t *testing.T) {
	dark, light := Compile(Dark()), Compile(Light())

	wantTint := Dark().Accent
	wantTint.A = Dark().AccentSubtle.A
	if got := dark.Resolve(AccentSubtle); got != wantTint {
		t.Errorf("dark AccentSubtle = %v, want %v", got, wantTint)
	}
	if got, want := light.Resolve(SurfaceRaised), Light().SurfaceRaised; got != want {
		t.Errorf("light SurfaceRaised = %v, want %v", got, want)
	}
	if got, want := dark.Resolve(Border), Dark().Border; got != want {
		t.Errorf("dark Border = %v, want the kit border %v", got, want)
	}
	if got, want := dark.Resolve(ControlStroke), Dark().ControlStroke; got != want {
		t.Errorf("dark ControlStroke = %v, want the native stroke %v", got, want)
	}
	if dark.Resolve(Border) == dark.Resolve(ControlStroke) {
		t.Error("the kit border and the native control stroke must stay distinct tones")
	}
}

// A custom palette reaches the tokens through OfTheme, the dynamic path for
// roles the static LightDark pairs cannot express.
func TestOfThemeKeepsCustomPalette(t *testing.T) {
	tk := Dark()
	tk.SurfaceRaised = s.RGB(10, 20, 30)
	th := Compile(tk)
	if got := OfTheme(th).SurfaceRaised; got != tk.SurfaceRaised {
		t.Errorf("OfTheme SurfaceRaised = %v, want the custom palette's %v", got, tk.SurfaceRaised)
	}
}
