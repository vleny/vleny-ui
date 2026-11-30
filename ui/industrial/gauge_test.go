package industrial

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/ui/bind"
)

// A gauge is a progress indicator with the caller's range, a clamped current
// value, and the exact reading as its value text.
func TestGaugeAccessibleRange(t *testing.T) {
	cases := []struct {
		name      string
		props     GaugeProps
		wantMin   float64
		wantMax   float64
		wantNow   float64
		wantValue string
	}{
		{
			name:      "value",
			props:     GaugeProps{Value: 42, Min: 0, Max: 100, Title: "Speed"},
			wantMax:   100,
			wantNow:   42,
			wantValue: "42",
		},
		{
			name:      "zero value falls back to 0..100",
			props:     GaugeProps{},
			wantMax:   100,
			wantNow:   0,
			wantValue: "0",
		},
		{
			name:      "inverted range falls back to 0..100",
			props:     GaugeProps{Value: 30, Min: 100, Max: 0},
			wantMax:   100,
			wantNow:   30,
			wantValue: "30",
		},
		{
			name:      "over range clamps the accessible value",
			props:     GaugeProps{Value: 150, Min: 0, Max: 100},
			wantMax:   100,
			wantNow:   100,
			wantValue: "150",
		},
		{
			name:      "format wins",
			props:     GaugeProps{Value: 3.14159, Min: 0, Max: 10, Format: func(v float64) string { return "pi" }},
			wantMax:   10,
			wantNow:   3.14159,
			wantValue: "pi",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tr := ui.NewTester(func(c *ui.Context) {
				Gauge(c, tc.props)
			}, 300, 300)
			tr.Frame()
			info, ok := tr.AccessByRole(ui.RoleProgress, "")
			if !ok {
				t.Fatal("no progress indicator")
			}
			if info.Min != tc.wantMin || info.Max != tc.wantMax {
				t.Errorf("range = %v..%v, want %v..%v", info.Min, info.Max, tc.wantMin, tc.wantMax)
			}
			if info.Now != tc.wantNow {
				t.Errorf("Now = %v, want %v", info.Now, tc.wantNow)
			}
			if info.Value != tc.wantValue {
				t.Errorf("Value = %q, want %q", info.Value, tc.wantValue)
			}
		})
	}
}

// A source wins over the literal value, and a tag that has never published
// still draws without a panic.
func TestGaugeSource(t *testing.T) {
	tag := bind.Local(73.0)
	tr := ui.NewTester(func(c *ui.Context) {
		Gauge(c, GaugeProps{Value: 1, Source: tag, Min: 0, Max: 100, Label: "Level"})
	}, 300, 300)
	tr.Frame()
	info, ok := tr.AccessByRole(ui.RoleProgress, "Level")
	if !ok {
		t.Fatal("no progress indicator")
	}
	if info.Now != 73 {
		t.Errorf("Now = %v, want 73", info.Now)
	}

	empty := &bind.Tag[float64]{}
	tr = ui.NewTester(func(c *ui.Context) {
		Gauge(c, GaugeProps{Source: empty, Min: 0, Max: 100})
	}, 300, 300)
	tr.Frame()
}

// A gauge is a square of the requested size.
func TestGaugeGeometry(t *testing.T) {
	tr := ui.NewTester(func(c *ui.Context) {
		Gauge(c, GaugeProps{Value: 10, Min: 0, Max: 100, Label: "Pressure", Size: 120})
	}, 300, 300)
	tr.Frame()
	info, ok := tr.AccessByRole(ui.RoleProgress, "Pressure")
	if !ok {
		t.Fatal("no progress indicator")
	}
	if info.Bounds.W != 120 || info.Bounds.H != 120 {
		t.Errorf("bounds = %vx%v, want 120x120", info.Bounds.W, info.Bounds.H)
	}
}
