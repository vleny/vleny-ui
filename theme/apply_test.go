package theme

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Apply caches custom palettes by Tokens value: two calls with equal tokens
// return one *ui.Theme and register one entry. Without the cache, an effect or
// dynamic re-running Apply would compile and register a theme every time and
// keep waking the window's theme dependency.
func TestApplyCachesCustomPalettes(t *testing.T) {
	custom := Dark()
	custom.SurfaceRaised = s.RGB(12, 34, 56)

	var first, second *ui.Theme
	tr := ui.NewTester(func() {
		first = Apply(custom)
		second = Apply(custom)
	}, 100, 100)
	tr.Frame()

	if first != second {
		t.Errorf("two Apply calls with equal tokens returned %p and %p, want one theme", first, second)
	}
	if first == darkTheme || first == lightTheme {
		t.Error("a custom palette reused a shipped theme")
	}
	if got := OfTheme(first).SurfaceRaised; got != custom.SurfaceRaised {
		t.Errorf("OfTheme returned %v for the custom palette, want %v", got, custom.SurfaceRaised)
	}
}

// A theme MyGo derives from a compiled one keeps its palette: the accent and
// preferences copies read back through OfTheme and OfPainter.
func TestDerivedThemeKeepsCompiledTokens(t *testing.T) {
	custom := Dark()
	custom.SurfaceRaised = s.RGB(12, 34, 56)
	th := Compile(custom)

	derived := th.WithAccent(s.RGB(200, 40, 80))
	if got := OfTheme(derived).SurfaceRaised; got != custom.SurfaceRaised {
		t.Errorf("WithAccent copy SurfaceRaised = %v, want %v", got, custom.SurfaceRaised)
	}
	if got, want := OfTheme(derived).Accent, s.RGB(200, 40, 80); got != want {
		t.Errorf("WithAccent copy Accent = %v, want the copy's %v", got, want)
	}
	followed := th.WithPreferences(ui.Preferences{Accent: s.RGB(200, 40, 80), TextScale: 1.25})
	if got := OfTheme(followed).SurfaceRaised; got != custom.SurfaceRaised {
		t.Errorf("WithPreferences copy SurfaceRaised = %v, want %v", got, custom.SurfaceRaised)
	}
}
