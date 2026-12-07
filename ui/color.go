package vlenyui

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
)

// hsva is a color as its hue in degrees and its saturation, value and alpha
// from 0 to 1. A picker keeps this form, not the bytes it writes: red, green
// and blue cannot carry the hue of a gray, so a round trip through them loses
// the hue the moment saturation or value reaches zero.
type hsva struct{ h, s, v, a float64 }

// colorToHSVA returns the hue, saturation, value and alpha of c. A gray or
// black has no hue here; a picker carries its own hue across those colors.
func colorToHSVA(c style.Color) hsva {
	r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
	hi, lo := math.Max(r, math.Max(g, b)), math.Min(r, math.Min(g, b))
	d := hi - lo
	var h float64
	switch {
	case d == 0:
	case hi == r:
		h = 60 * math.Mod((g-b)/d, 6)
	case hi == g:
		h = 60 * ((b-r)/d + 2)
	default:
		h = 60 * ((r-g)/d + 4)
	}
	if h < 0 {
		h += 360
	}
	s := 0.0
	if hi > 0 {
		s = d / hi
	}
	return hsva{h: h, s: s, v: hi, a: float64(c.A) / 255}
}

// color returns the color x describes.
func (x hsva) color() style.Color {
	x = clampHSVA(x)
	c := x.v * x.s
	h := math.Mod(x.h, 360) / 60
	y := c * (1 - math.Abs(math.Mod(h, 2)-1))
	var r, g, b float64
	switch {
	case h < 1:
		r, g = c, y
	case h < 2:
		r, g = y, c
	case h < 3:
		g, b = c, y
	case h < 4:
		g, b = y, c
	case h < 5:
		r, b = y, c
	default:
		r, b = c, y
	}
	m := x.v - c
	// TODO(mygo 1.0): style.Color{…} literals are ignored by style attributes in 1.0 (unexported set flag): use s.RGB, s.RGBA or s.Hex
	return style.Color{R: byte8(r + m), G: byte8(g + m), B: byte8(b + m), A: byte8(x.a)}
}

// clampHSVA keeps a color inside its legal ranges. A hue that reached 360
// wraps to 0, so the warm end of the ramp and its start compare equal.
func clampHSVA(x hsva) hsva {
	x.h = math.Mod(x.h, 360)
	if x.h < 0 {
		x.h += 360
	}
	x.s = clamp01(x.s)
	x.v = clamp01(x.v)
	x.a = clamp01(x.a)
	return x
}

// colorHueEnd is the hue a bar's End key stops at. A hue wraps at 360 to 0, so
// the end of the ramp is kept just short of the wrap; the two are the same
// color, but only this one leaves the thumb at the right edge.
const colorHueEnd = 360 - 1e-6

// hsvFromColor returns c in HSVA, keeping prev's hue when c is gray or black.
// This is the picker's singularity rule: dropping saturation or brightness to
// zero and raising it again returns to the same hue instead of jumping to red.
func hsvFromColor(prev hsva, c style.Color) hsva {
	next := colorToHSVA(c)
	if next.s == 0 || next.v == 0 {
		next.h = prev.h
	}
	return next
}

// byte8 writes v from 0 to 1 as a color byte, rounding to the nearest.
func byte8(v float64) uint8 {
	return uint8(math.Round(clamp01(v) * 255))
}

// clamp01 keeps v between 0 and 1; a NaN sits at 0.
func clamp01(v float64) float64 {
	switch {
	case !(v > 0):
		return 0
	case v > 1:
		return 1
	}
	return v
}

// ColorFormat is a notation the picker reads and writes.
type ColorFormat uint8

const (
	// ColorFormatHex is #RRGGBB, or #RRGGBBAA when the color is not opaque.
	ColorFormatHex ColorFormat = iota
	// ColorFormatRGB is rgb(r, g, b), or rgba(r, g, b, a).
	ColorFormatRGB
	// ColorFormatHSL is hsl(h, s%, l%), or hsla(h, s%, l%, a).
	ColorFormatHSL
)

// ColorFormatOption enables one notation and names its switch. The label is
// the caller's, drawn on the switch and read by assistive technology.
type ColorFormatOption struct {
	Format ColorFormat
	Label  string
}

// colorHexOf writes a color as the field shows and a person types: #RRGGBB,
// or #RRGGBBAA when it is not opaque. Uppercase, as the app's own hex fields
// write it, so the trigger and a typed value read alike.
func colorHexOf(c style.Color) string {
	if c.A == 255 {
		return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
	}
	return fmt.Sprintf("#%02X%02X%02X%02X", c.R, c.G, c.B, c.A)
}

// formatColor writes c in f. The alpha is written only when the color is not
// opaque, in every notation, so a translucent color survives a round trip even
// when the opacity bar is hidden.
func formatColor(c style.Color, f ColorFormat) string {
	switch f {
	case ColorFormatRGB:
		if c.A == 255 {
			return fmt.Sprintf("rgb(%d, %d, %d)", c.R, c.G, c.B)
		}
		return fmt.Sprintf("rgba(%d, %d, %d, %s)", c.R, c.G, c.B, formatAlpha(float64(c.A)/255))
	case ColorFormatHSL:
		h, s, l := colorToHSLA(c)
		if c.A == 255 {
			return fmt.Sprintf("hsl(%d, %d%%, %d%%)", roundInt(h), roundInt(s*100), roundInt(l*100))
		}
		return fmt.Sprintf("hsla(%d, %d%%, %d%%, %s)", roundInt(h), roundInt(s*100), roundInt(l*100), formatAlpha(float64(c.A)/255))
	default:
		return colorHexOf(c)
	}
}

// formatAlpha writes an alpha from 0 to 1 with at most three decimals, the
// precision an eight-bit channel needs.
func formatAlpha(a float64) string {
	s := strconv.FormatFloat(clamp01(a), 'f', 3, 64)
	s = strings.TrimRight(s, "0")
	return strings.TrimSuffix(s, ".")
}

// roundInt rounds v to the nearest integer.
func roundInt(v float64) int {
	return int(math.Round(v))
}

// colorToHSLA returns the hue in degrees and the saturation and lightness from
// 0 to 1 of c, the form hsl() writes.
func colorToHSLA(c style.Color) (h, s, l float64) {
	r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
	hi, lo := math.Max(r, math.Max(g, b)), math.Min(r, math.Min(g, b))
	d := hi - lo
	l = (hi + lo) / 2
	if d == 0 {
		return 0, 0, l
	}
	s = d / (1 - math.Abs(2*l-1))
	switch hi {
	case r:
		h = 60 * math.Mod((g-b)/d, 6)
	case g:
		h = 60 * ((b-r)/d + 2)
	default:
		h = 60 * ((r-g)/d + 4)
	}
	if h < 0 {
		h += 360
	}
	return h, clamp01(s), clamp01(l)
}

// hslColor returns the color of hue h in degrees, saturation s, lightness l
// and alpha a, all from 0 to 1 but the hue.
func hslColor(h, s, l, a float64) style.Color {
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	s, l = clamp01(s), clamp01(l)
	c := (1 - math.Abs(2*l-1)) * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := l - c/2
	var r, g, b float64
	switch {
	case h < 60:
		r, g = c, x
	case h < 120:
		r, g = x, c
	case h < 180:
		g, b = c, x
	case h < 240:
		g, b = x, c
	case h < 300:
		r, b = x, c
	default:
		r, b = c, x
	}
	// TODO(mygo 1.0): style.Color{…} literals are ignored by style attributes in 1.0 (unexported set flag): use s.RGB, s.RGBA or s.Hex
	return style.Color{R: byte8(r + m), G: byte8(g + m), B: byte8(b + m), A: byte8(clamp01(a))}
}

// parseColor reads the common color notations a person writes or pastes:
// #RGB, #RGBA, #RRGGBB, #RRGGBBAA with or without the hash, rgb()/rgba() with
// comma or space separated components and optional percentages, and
// hsl()/hsla() with an optional deg on the hue. Case is ignored. An empty or
// unknown text reports false.
func parseColor(text string) (style.Color, bool) {
	s := strings.ToLower(strings.TrimSpace(text))
	if s == "" {
		return style.Color{}, false
	}
	if strings.HasPrefix(s, "#") {
		return parseHexColor(s[1:])
	}
	if name, args, ok := colorFunction(s); ok {
		switch name {
		case "rgb", "rgba":
			return parseRGBColor(args)
		case "hsl", "hsla":
			return parseHSLColor(args)
		}
		return style.Color{}, false
	}
	return parseHexColor(s)
}

// colorFunction splits "name(args)" into its lowercased name and its
// whitespace separated arguments, with commas and the CSS slash as spaces.
func colorFunction(s string) (string, []string, bool) {
	open := strings.IndexByte(s, '(')
	if open < 0 || !strings.HasSuffix(s, ")") {
		return "", nil, false
	}
	name := strings.TrimSpace(s[:open])
	inner := s[open+1 : len(s)-1]
	inner = strings.ReplaceAll(inner, ",", " ")
	inner = strings.ReplaceAll(inner, "/", " ")
	return name, strings.Fields(inner), true
}

// parseHexColor reads hex digits with or without the initial hash, in the
// three, four, six and eight digit forms. The four and eight digit forms carry
// an alpha.
func parseHexColor(s string) (style.Color, bool) {
	if len(s) != 3 && len(s) != 4 && len(s) != 6 && len(s) != 8 {
		return style.Color{}, false
	}
	digits := make([]uint8, 0, len(s))
	for i := 0; i < len(s); i++ {
		v, err := strconv.ParseUint(s[i:i+1], 16, 8)
		if err != nil {
			return style.Color{}, false
		}
		digits = append(digits, uint8(v))
	}
	expand := func(v uint8) uint8 { return v*16 + v }
	// TODO(mygo 1.0): style.Color{…} literals are ignored by style attributes in 1.0 (unexported set flag): use s.RGB, s.RGBA or s.Hex
	c := style.Color{A: 255}
	switch len(digits) {
	case 3:
		c.R, c.G, c.B = expand(digits[0]), expand(digits[1]), expand(digits[2])
	case 4:
		c.R, c.G, c.B, c.A = expand(digits[0]), expand(digits[1]), expand(digits[2]), expand(digits[3])
	case 6:
		c.R, c.G, c.B = digits[0]<<4|digits[1], digits[2]<<4|digits[3], digits[4]<<4|digits[5]
	case 8:
		c.R, c.G, c.B, c.A = digits[0]<<4|digits[1], digits[2]<<4|digits[3], digits[4]<<4|digits[5], digits[6]<<4|digits[7]
	}
	return c, true
}

// parseRGBColor reads the three or four arguments of rgb()/rgba(). A channel
// may be a percentage; the fourth argument may be a percentage or a fraction.
func parseRGBColor(args []string) (style.Color, bool) {
	if len(args) != 3 && len(args) != 4 {
		return style.Color{}, false
	}
	var channels [3]uint8
	for i := range channels {
		v, ok := parseColorChannel(args[i])
		if !ok {
			return style.Color{}, false
		}
		channels[i] = v
	}
	a := uint8(255)
	if len(args) == 4 {
		v, ok := parseColorAlpha(args[3])
		if !ok {
			return style.Color{}, false
		}
		a = v
	}
	// TODO(mygo 1.0): style.Color{…} literals are ignored by style attributes in 1.0 (unexported set flag): use s.RGB, s.RGBA or s.Hex
	return style.Color{R: channels[0], G: channels[1], B: channels[2], A: a}, true
}

// parseColorChannel reads a 0..255 channel, or a percentage of 255.
func parseColorChannel(s string) (uint8, bool) {
	percent := strings.HasSuffix(s, "%")
	s = strings.TrimSuffix(s, "%")
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, false
	}
	if percent {
		v = v / 100 * 255
	}
	return uint8(math.Round(clampRange(v, 0, 255))), true
}

// parseColorAlpha reads a 0..1 alpha, or a percentage.
func parseColorAlpha(s string) (uint8, bool) {
	percent := strings.HasSuffix(s, "%")
	s = strings.TrimSuffix(s, "%")
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, false
	}
	if percent {
		v = v / 100
	}
	return byte8(v), true
}

// parseHSLColor reads the three or four arguments of hsl()/hsla(). The hue
// may end in deg; saturation and lightness are percentages, or plain numbers
// from 0 to 100.
func parseHSLColor(args []string) (style.Color, bool) {
	if len(args) != 3 && len(args) != 4 {
		return style.Color{}, false
	}
	hue := strings.TrimSuffix(args[0], "deg")
	h, err := strconv.ParseFloat(hue, 64)
	if err != nil || math.IsNaN(h) || math.IsInf(h, 0) {
		return style.Color{}, false
	}
	s, ok := parseColorPercent(args[1])
	if !ok {
		return style.Color{}, false
	}
	l, ok := parseColorPercent(args[2])
	if !ok {
		return style.Color{}, false
	}
	a := uint8(255)
	if len(args) == 4 {
		v, ok := parseColorAlpha(args[3])
		if !ok {
			return style.Color{}, false
		}
		a = v
	}
	return hslColor(h, s, l, float64(a)/255), true
}

// parseColorPercent reads a 0..1 fraction from a percentage or a plain 0..100
// number, the two ways hsl() writes saturation and lightness.
func parseColorPercent(s string) (float64, bool) {
	v, err := strconv.ParseFloat(strings.TrimSuffix(s, "%"), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, false
	}
	return clamp01(v / 100), true
}

// clampRange keeps v between lo and hi.
func clampRange(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// contrastRatio returns the WCAG contrast ratio of two opaque colors.
func contrastRatio(a, b style.Color) float64 {
	la, lb := relativeLuminance(a), relativeLuminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// relativeLuminance returns the WCAG relative luminance of an opaque color.
func relativeLuminance(c style.Color) float64 {
	channel := func(v uint8) float64 {
		s := float64(v) / 255
		if s <= 0.04045 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*channel(c.R) + 0.7152*channel(c.G) + 0.0722*channel(c.B)
}
