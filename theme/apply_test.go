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
	custom.SurfaceRaised = s.RGB(10, 20, 30)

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
	entries := 0
	themes.Range(func(_, v any) bool {
		if *v.(*themeEntry).tokens == custom {
			entries++
		}
		return true
	})
	if entries != 1 {
		t.Errorf("equal custom tokens registered %d entries, want 1", entries)
	}
}
