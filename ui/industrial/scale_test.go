package industrial

import (
	"testing"

	"github.com/egoist/mygo/ui"

	vui "github.com/vleny/vleny-ui/ui"
	"github.com/vleny/vleny-ui/ui/bind"
)

// Tank and Thermometer are progress indicators with the caller's range and a
// clamped current value.
func TestScaleAccessibleRange(t *testing.T) {
	type scale func(c *ui.Context)
	cases := []struct {
		name  string
		build scale
	}{
		{
			name: "tank",
			build: func(c *ui.Context) {
				Tank(c, TankProps{Value: 120, Min: 0, Max: 100, Label: "Level"})
			},
		},
		{
			name: "thermometer",
			build: func(c *ui.Context) {
				Thermometer(c, ThermometerProps{Value: -5, Min: 0, Max: 100, Label: "Heat"})
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tr := ui.NewTester(tc.build, 300, 300)
			tr.Frame()
			info, ok := tr.AccessByRole(ui.RoleProgress, "")
			if !ok {
				t.Fatal("no progress indicator")
			}
			if info.Min != 0 || info.Max != 100 {
				t.Errorf("range = %v..%v, want 0..100", info.Min, info.Max)
			}
			if info.Now < info.Min || info.Now > info.Max {
				t.Errorf("Now = %v, outside %v..%v", info.Now, info.Min, info.Max)
			}
		})
	}
}

// A source wins over the literal value for a scale.
func TestScaleSource(t *testing.T) {
	tag := bind.Local(40.0)
	tr := ui.NewTester(func(c *ui.Context) {
		Tank(c, TankProps{Value: 1, Source: tag, Min: 0, Max: 100, Label: "Level"})
	}, 300, 300)
	tr.Frame()
	info, ok := tr.AccessByRole(ui.RoleProgress, "Level")
	if !ok {
		t.Fatal("no progress indicator")
	}
	if info.Now != 40 {
		t.Errorf("Now = %v, want 40", info.Now)
	}
}

// A tank keeps its default footprint.
func TestTankGeometry(t *testing.T) {
	tr := ui.NewTester(func(c *ui.Context) {
		Tank(c, TankProps{Value: 50, Min: 0, Max: 100, Label: "Level"})
	}, 300, 300)
	tr.Frame()
	info, ok := tr.AccessByRole(ui.RoleProgress, "Level")
	if !ok {
		t.Fatal("no progress indicator")
	}
	if info.Bounds.W != 72 || info.Bounds.H != 160 {
		t.Errorf("bounds = %vx%v, want 72x160", info.Bounds.W, info.Bounds.H)
	}
}

// A one-sided limit pair must not color the other end. Leaving the low pair
// at zero is the documented way to set only high limits, so a negative reading
// on a signed scale is still normal.
func TestScaleColorOneSidedLimits(t *testing.T) {
	tk := vui.DarkTokens()
	high := &Limits{Hi: 10, HiHi: 20}
	cases := []struct {
		name  string
		value float64
		want  ui.Color
	}{
		{"below zero stays normal", -5, tk.Primary},
		{"inside the warning band", 15, tk.Warning},
		{"past the critical edge", 25, tk.Error},
	}
	for _, tc := range cases {
		if got := scaleColor(&tk, high, tc.value); got != tc.want {
			t.Errorf("%s: color = %v, want %v", tc.name, got, tc.want)
		}
	}

	low := &Limits{LoLo: -20, Lo: -10}
	if got := scaleColor(&tk, low, 0); got != tk.Primary {
		t.Errorf("above zero with low limits: color = %v, want Primary", got)
	}
	if got := scaleColor(&tk, low, -15); got != tk.Warning {
		t.Errorf("low warning band: color = %v, want Warning", got)
	}
	if got := scaleColor(&tk, low, -25); got != tk.Error {
		t.Errorf("low critical band: color = %v, want Error", got)
	}
}

// An LED is a switch for assistive technology, with the state the source
// reports. A source wins over the literal, and a missing reading is off.
func TestLEDState(t *testing.T) {
	tag := bind.Local(false)
	tag.PublishValue(true)
	tr := ui.NewTester(func(c *ui.Context) {
		LED(c, LEDProps{On: false, Source: tag, Label: "Run"})
	}, 100, 100)
	tr.Frame()
	info, ok := tr.AccessByRole(ui.RoleSwitch, "Run")
	if !ok {
		t.Fatal("no switch")
	}
	if !info.Checked {
		t.Error("lamp should be checked")
	}
	if info.Bounds.W != 16 || info.Bounds.H != 16 {
		t.Errorf("bounds = %vx%v, want 16x16", info.Bounds.W, info.Bounds.H)
	}

	empty := &bind.Tag[bool]{}
	tr = ui.NewTester(func(c *ui.Context) {
		LED(c, LEDProps{On: true, Source: empty, Label: "Run"})
	}, 100, 100)
	tr.Frame()
	info, _ = tr.AccessByRole(ui.RoleSwitch, "Run")
	if info.Checked {
		t.Error("an unread tag must not light the lamp")
	}
}
