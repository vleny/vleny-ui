package uikit

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// A zero or negative size takes SpinnerSize; a given size is kept. The
// indicator reports progress of unknown length to assistive technology.
func TestSpinnerSizeAndRole(t *testing.T) {
	cases := []struct {
		name string
		size float32
		want float32
	}{
		{"zero", 0, SpinnerSize},
		{"negative", -4, SpinnerSize},
		{"given", 24, 24},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tr := ui.NewTester(func(c *ui.Context) {
				Spinner(c, SpinnerProps{Size: tc.size})
			}, 200, 200)
			tr.Frame()
			info, ok := tr.AccessByRole(ui.RoleProgress, "")
			if !ok {
				t.Fatal("the spinner has no progress role")
			}
			if info.Bounds.W != tc.want || info.Bounds.H != tc.want {
				t.Errorf("spinner = %vx%v, want %v", info.Bounds.W, info.Bounds.H, tc.want)
			}
			if info.Now >= info.Min {
				t.Errorf("spinner now = %v, min = %v: it reports a known value", info.Now, info.Min)
			}
		})
	}
}
