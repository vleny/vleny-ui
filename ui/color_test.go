package vlenyui

import (
	"math"
	"testing"

	"github.com/egoist/mygo/style"
)

// A color survives the HSVA form it is kept in.
func TestHSVARoundTrip(t *testing.T) {
	cases := []style.Color{
		style.RGB(255, 0, 0),
		style.RGB(0, 128, 64),
		style.RGB(255, 255, 255),
		style.RGB(0, 0, 0),
		style.RGB(128, 128, 128),
		style.RGB(18, 52, 86),
		{R: 18, G: 52, B: 86, A: 120},
	}
	for _, c := range cases {
		if got := colorToHSVA(c).color(); got != c {
			t.Errorf("colorToHSVA(%v).color() = %v, want %v", c, got, c)
		}
	}
}

// A gray or black keeps the hue it was left with, so raising saturation or
// brightness again returns to that hue. A chromatic color brings its own hue.
func TestHueSurvivesGraysAndBlacks(t *testing.T) {
	prev := hsva{h: 210, s: 0.7, v: 0.8, a: 0.5}
	cases := []struct {
		name string
		col  style.Color
	}{
		{"gray", style.RGB(128, 128, 128)},
		{"black", style.RGB(0, 0, 0)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := hsvFromColor(prev, tc.col)
			if got.h != 210 {
				t.Fatalf("hue = %v, want 210", got.h)
			}
		})
	}
	if got := hsvFromColor(prev, style.RGB(255, 0, 0)); got.h != 0 {
		t.Fatalf("a red hue = %v, want 0", got.h)
	}
}

// The parser reads the notations a person writes or pastes.
func TestParseColor(t *testing.T) {
	// TODO(mygo 1.0): style.Color{…} literals are ignored by style attributes in 1.0 (unexported set flag): use s.RGB, s.RGBA or s.Hex
	cases := []struct {
		in   string
		want style.Color
	}{
		{"#abc", style.RGB(0xAA, 0xBB, 0xCC)},
		{"abcd", style.Color{R: 0xAA, G: 0xBB, B: 0xCC, A: 0xDD}},
		{"#123456", style.RGB(0x12, 0x34, 0x56)},
		{"#12345678", style.Color{R: 0x12, G: 0x34, B: 0x56, A: 0x78}},
		{"rgb(255, 0, 0)", style.RGB(255, 0, 0)},
		{"rgba(255, 0, 0, 0.5)", style.Color{R: 255, A: 128}},
		{"rgb(100% 0% 0% / 50%)", style.Color{R: 255, A: 128}},
		{"hsl(0, 100%, 50%)", style.RGB(255, 0, 0)},
		{"hsl(0, 100, 50)", style.RGB(255, 0, 0)},
		{"hsl(120deg 100% 25%)", style.RGB(0, 128, 0)},
		{"hsl(120 100 25)", style.RGB(0, 128, 0)},
		{"hsla(240, 100%, 50%, 0.5)", style.Color{B: 255, A: 128}},
		{"  #00FF00  ", style.RGB(0, 255, 0)},
	}
	for _, tc := range cases {
		got, ok := parseColor(tc.in)
		if !ok {
			t.Errorf("parseColor(%q) failed", tc.in)
			continue
		}
		if !colorsClose(got, tc.want, 1) {
			t.Errorf("parseColor(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
	for _, in := range []string{"", "#12", "rgb(1, 2)", "hsl(0)", "nope", "rgb(1,2,3,4,5)"} {
		if _, ok := parseColor(in); ok {
			t.Errorf("parseColor(%q) accepted an invalid color", in)
		}
	}
}

// The text notations write what the parser reads back.
func TestFormatColorRoundTrip(t *testing.T) {
	hexes := []style.Color{
		style.RGB(18, 52, 86),
		{R: 18, G: 52, B: 86, A: 0x78},
		style.RGB(255, 255, 255),
	}
	for _, c := range hexes {
		if got := formatColor(c, ColorFormatHex); got != colorHexOf(c) {
			t.Errorf("hex of %v = %q, want %q", c, got, colorHexOf(c))
		}
	}
	for _, f := range []ColorFormat{ColorFormatHex, ColorFormatRGB} {
		for _, c := range hexes {
			got, ok := parseColor(formatColor(c, f))
			if !ok || got != c {
				t.Errorf("%v: parse(%q) = %v, %v; want %v", f, formatColor(c, f), got, ok, c)
			}
		}
	}
	if got := formatColor(style.RGB(18, 52, 86), ColorFormatRGB); got != "rgb(18, 52, 86)" {
		t.Errorf("rgb = %q", got)
	}
	// TODO(mygo 1.0): style.Color{…} literals are ignored by style attributes in 1.0 (unexported set flag): use s.RGB, s.RGBA or s.Hex
	if got := formatColor(style.Color{R: 18, G: 52, B: 86, A: 120}, ColorFormatRGB); got != "rgba(18, 52, 86, 0.471)" {
		t.Errorf("rgba = %q", got)
	}
	// HSL rounds to whole percents, so it reads back near the color rather
	// than exactly it.
	for _, c := range hexes[:1] {
		got, ok := parseColor(formatColor(c, ColorFormatHSL))
		if !ok || !colorsClose(got, c, 3) {
			t.Errorf("hsl round trip = %v, %v; want %v", got, ok, c)
		}
	}
}

// Contrast is 21 for black against white, and 1 for a color against itself.
func TestContrastRatio(t *testing.T) {
	if got := contrastRatio(style.RGB(0, 0, 0), style.RGB(255, 255, 255)); math.Abs(got-21) > 0.01 {
		t.Errorf("black on white = %v, want 21", got)
	}
	c := style.RGB(18, 52, 86)
	if got := contrastRatio(c, c); math.Abs(got-1) > 1e-9 {
		t.Errorf("the same color = %v, want 1", got)
	}
}

// colorsClose reports whether every channel of got is within tolerance of
// want.
func colorsClose(got, want style.Color, tolerance int) bool {
	d := func(a, b uint8) bool {
		diff := int(a) - int(b)
		return diff <= tolerance && diff >= -tolerance
	}
	return d(got.R, want.R) && d(got.G, want.G) && d(got.B, want.B) && d(got.A, want.A)
}
