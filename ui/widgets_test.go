package vlenyui

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A divider reads to assistive technology as a separator, and keeps the kit's
// one-pixel rule across the width it is given.
func TestDividerIsSeparator(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Row().Style(s.Width(s.Fill)).Children(func() {
			Divider()
		})
	}, 320, 120)
	tt.Frame()

	info, ok := tt.AccessByRole(ui.RoleSeparator, "")
	if !ok {
		t.Fatal("the divider is not a separator")
	}
	if !near(info.Bounds.H, ruleHeight) {
		t.Errorf("the divider is %v high, want the %v rule", info.Bounds.H, ruleHeight)
	}
	if info.Bounds.W <= 0 {
		t.Errorf("the divider is %v wide, want it to fill its row", info.Bounds.W)
	}
}
