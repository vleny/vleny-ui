package industrial

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

// sevenSegmentGlyphs blanks leading zeros, keeps the sign, attaches the point
// to the last integer cell, and reports overflow instead of wrapping.
func TestSevenSegmentGlyphs(t *testing.T) {
	cases := []struct {
		name     string
		value    float64
		digits   int
		decimals int
		pad      bool
		want     string
		overflow bool
	}{
		{"blank leading zeros", 5, 4, 1, false, "  50", false},
		{"padded zeros", 5, 4, 1, true, "0050", false},
		{"negative", -12.3, 4, 1, false, "-123", false},
		{"all cells used", 1234, 4, 0, false, "1234", false},
		{"overflow", 12345, 4, 0, false, "----", true},
		{"sign overflows", -1234, 4, 0, false, "----", true},
		{"NaN", math.NaN(), 4, 0, false, "----", true},
		{"positive infinity", math.Inf(1), 4, 0, false, "----", true},
		{"zero", 0, 4, 0, false, "   0", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			glyphs, overflow := sevenSegmentGlyphs(tc.value, tc.digits, tc.decimals, tc.pad)
			if overflow != tc.overflow {
				t.Errorf("overflow = %v, want %v", overflow, tc.overflow)
			}
			if got := string(glyphs); got != tc.want {
				t.Errorf("glyphs = %q, want %q", got, tc.want)
			}
		})
	}
}

// sevenSegmentText keeps the exact formatted number even where the cells
// cannot show it, so the accessible value never becomes dashes.
func TestSevenSegmentText(t *testing.T) {
	cases := []struct {
		value    float64
		decimals int
		want     string
	}{
		{12.345, 1, "12.3"},
		{12.35, 1, "12.3"},
		{12345, 0, "12345"},
		{-0.04, 1, "-0.0"},
		{math.NaN(), 0, ""},
	}
	for _, tc := range cases {
		if got := sevenSegmentText(tc.value, tc.decimals); got != tc.want {
			t.Errorf("sevenSegmentText(%v, %d) = %q, want %q",
				tc.value, tc.decimals, got, tc.want)
		}
	}
}

// The panel is a progress indicator with the exact value as text, and the
// converter clamps odd component counts instead of panicking.
func TestSevenSegmentAccessibleValue(t *testing.T) {
	cases := []struct {
		name string
		prop SevenSegmentProps
		want string
	}{
		{
			name: "decimals",
			prop: SevenSegmentProps{Value: 12.345, Digits: 4, Decimals: 1, Label: "Flow"},
			want: "12.3",
		},
		{
			name: "over range keeps the exact text",
			prop: SevenSegmentProps{Value: 12345, Digits: 3, Decimals: 0, Label: "Flow"},
			want: "12345",
		},
		{
			name: "more decimals than cells",
			prop: SevenSegmentProps{Value: 1.5, Digits: 1, Decimals: 5, Label: "Flow"},
			want: "2",
		},
		{
			name: "negative digits fall back",
			prop: SevenSegmentProps{Value: 7, Digits: -2, Decimals: -1, Label: "Flow"},
			want: "7",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tr := ui.NewTester(func(c *ui.Context) {
				SevenSegment(c, tc.prop)
			}, 300, 100)
			tr.Frame()
			info, ok := tr.AccessByRole(ui.RoleProgress, "Flow")
			if !ok {
				t.Fatal("no readout")
			}
			if info.Value != tc.want {
				t.Errorf("Value = %q, want %q", info.Value, tc.want)
			}
		})
	}
}

// A seven-segment panel keeps its default footprint.
func TestSevenSegmentGeometry(t *testing.T) {
	tr := ui.NewTester(func(c *ui.Context) {
		SevenSegment(c, SevenSegmentProps{Value: 1, Label: "Flow"})
	}, 300, 200)
	tr.Frame()
	info, ok := tr.AccessByRole(ui.RoleProgress, "Flow")
	if !ok {
		t.Fatal("no readout")
	}
	if info.Bounds.W != 96 || info.Bounds.H != 44 {
		t.Errorf("bounds = %vx%v, want 96x44", info.Bounds.W, info.Bounds.H)
	}
}
