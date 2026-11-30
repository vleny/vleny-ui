package industrial

import (
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
	"github.com/vleny/vleny-ui/ui/bind"
)

// SevenSegmentProps is a numeric panel meter's reading, width and copy. The
// zero value shows "0" in four digits at 0..no limits; Source wins over Value.
type SevenSegmentProps struct {
	// Value is the number used when Source is nil.
	Value float64
	// Source supplies the value, quality and time while set.
	Source bind.Source[float64]
	// Digits is the total number of digit cells, including decimals. Zero
	// takes 4; a value below 1 is raised to 1.
	Digits int
	// Decimals is the number of cells after the point. It is clamped so at
	// least one integer cell (plus a sign) fits.
	Decimals int
	// PadZeros fills unused integer cells with zeros instead of blanks.
	PadZeros bool
	// Unit follows the number in the caption line. Empty draws none.
	Unit string
	// Title is the visible caption above the panel.
	Title string
	// Label names the readout for assistive technology. Empty falls back to
	// Title.
	Label string
	// Limits colors lit segments: Primary normally, Warning and Error in the
	// warning and critical bands.
	Limits *Limits
	// Width and Height are the panel in DIPs. Zero takes
	// SevenSegmentWidth and SevenSegmentHeight.
	Width, Height float32
}

// SevenSegment draws a fixed-width seven-segment readout. Leading zeros are
// blank unless PadZeros is set; a value that does not fit shows dashes rather
// than a false number. NaN and infinities also show dashes.
//
// Assistive technology sees a progress indicator carrying the exact formatted
// number, not a sequence of segments. A Bad or Uncertain reading dims the lit
// segments and adds a status dot.
func SevenSegment(c *ui.Context, p SevenSegmentProps) ui.Element {
	tk := theme.Of(c)
	w, h := p.Width, p.Height
	if w <= 0 {
		w = vui.SevenSegmentWidth
	}
	if h <= 0 {
		h = vui.SevenSegmentHeight
	}
	digits := p.Digits
	if digits <= 0 {
		digits = 4
	}
	decimals := max(0, min(p.Decimals, digits-1))
	reading := resolve(p.Value, p.Source)
	label := p.Label
	if label == "" {
		label = p.Title
	}

	return ui.Column(c).Width(w).Gap(vui.IndustrialCaptionGap).
		AlignItems(ui.Center).Children(func() {
		if p.Title != "" {
			caption(c, p.Title)
		}
		panel := ui.Box(c).Width(w).Height(h).Role(ui.RoleProgress).Label(label).
			Value(sevenSegmentText(reading.Value, decimals))
		panel.Draw(func(pl *ui.Painter, r ui.Rect) {
			drawSevenSegment(pl, r, tk, p, digits, decimals, reading)
		})
		if p.Unit != "" {
			text := sevenSegmentText(reading.Value, decimals) + " " + p.Unit
			ui.Text(c, text).FontSize(uiSizeMeta).FixedLineHeight(uiLineMeta).
				TextColor(qualityText(tk, reading.Quality)).SingleLine()
		}
	})
}

// Seven-segment masks, one bit per segment: a top, b top-right, c bottom-right,
// d bottom, e bottom-left, f top-left, g middle.
const (
	segA = 1 << iota
	segB
	segC
	segD
	segE
	segF
	segG
)

var sevenSegmentMasks = [10]uint8{
	segA | segB | segC | segD | segE | segF,        // 0
	segB | segC,                                    // 1
	segA | segB | segG | segE | segD,               // 2
	segA | segB | segG | segC | segD,               // 3
	segF | segG | segB | segC,                      // 4
	segA | segF | segG | segC | segD,               // 5
	segA | segF | segG | segE | segC | segD,        // 6
	segA | segB | segC,                             // 7
	segA | segB | segC | segD | segE | segF | segG, // 8
	segA | segB | segC | segD | segF | segG,        // 9
}

// sevenSegmentGlyphs turns a value into the cells to paint. The second result
// reports that the number did not fit. A blank cell is a space, a minus sign
// uses one cell, and the dot is attached to the last integer cell.
func sevenSegmentGlyphs(v float64, digits, decimals int, padZeros bool) ([]rune, bool) {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return overflowGlyphs(digits), true
	}
	text := strconv.FormatFloat(v, 'f', decimals, 64)
	neg := strings.HasPrefix(text, "-")
	text = strings.TrimPrefix(text, "-")
	intPart, fracPart := text, ""
	if i := strings.IndexByte(text, '.'); i >= 0 {
		intPart, fracPart = text[:i], text[i+1:]
	}
	slots := digits - decimals
	if neg {
		slots--
	}
	if slots < 1 || len(intPart) > slots {
		return overflowGlyphs(digits), true
	}
	if padZeros {
		intPart = strings.Repeat("0", slots-len(intPart)) + intPart
	} else {
		intPart = strings.TrimLeft(intPart, "0")
		if intPart == "" {
			intPart = "0"
		}
	}

	glyphs := make([]rune, 0, digits)
	if neg {
		glyphs = append(glyphs, '-')
	}
	for i := len(intPart); i < slots; i++ {
		glyphs = append(glyphs, ' ')
	}
	glyphs = append(glyphs, []rune(intPart)...)
	glyphs = append(glyphs, []rune(fracPart)...)
	return glyphs, false
}

// overflowGlyphs is one dash per cell, the conventional "does not fit" sign.
func overflowGlyphs(digits int) []rune {
	glyphs := make([]rune, digits)
	for i := range glyphs {
		glyphs[i] = '-'
	}
	return glyphs
}

// sevenSegmentText is the exact number for the caption and accessibility,
// independent of how many cells the panel has.
func sevenSegmentText(v float64, decimals int) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return ""
	}
	return strconv.FormatFloat(v, 'f', decimals, 64)
}

// drawSevenSegment paints the panel inside r. Cells are sized from the
// available height, then scaled down until they fit the width, so a custom
// panel keeps its proportions instead of clipping.
func drawSevenSegment(pl *ui.Painter, r ui.Rect, tk *theme.Tokens, p SevenSegmentProps,
	digits, decimals int, reading bind.Reading[float64]) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	radius := min(8, min(r.W, r.H)*0.12)
	pl.Fill(r, tk.SurfaceRaised, radius)
	pl.Stroke(r, tk.Border, radius, 1)

	pad := max(4, min(r.W, r.H)*0.10)
	cellH := r.H - 2*pad
	cellW := cellH * 0.56
	gap := max(2, cellH*0.16)
	totalW := float32(digits)*cellW + float32(digits-1)*gap
	if avail := r.W - 2*pad; totalW > avail && totalW > 0 {
		k := avail / totalW
		cellH *= k
		cellW *= k
		gap *= k
		totalW = avail
	}
	x0 := r.X + (r.W-totalW)/2
	y := r.Y + (r.H-cellH)/2

	glyphs, _ := sevenSegmentGlyphs(reading.Value, digits, decimals, p.PadZeros)
	lit := qualityFill(tk, scaleColor(tk, p.Limits, reading.Value), reading.Quality)
	unlit := theme.Mix(tk.SurfaceRaised, tk.TextPrimary, 0.06)
	dotAt := -1
	if decimals > 0 {
		dotAt = len(glyphs) - decimals - 1
	}
	for i, g := range glyphs {
		cell := ui.Rect{X: x0 + float32(i)*(cellW+gap), Y: y, W: cellW, H: cellH}
		var mask uint8
		switch {
		case g == ' ':
			continue
		case g == '-':
			mask = segG
		case g >= '0' && g <= '9':
			mask = sevenSegmentMasks[g-'0']
		}
		drawDigit(pl, cell, mask, lit, unlit)
		if i == dotAt {
			d := max(2, cellH*0.10)
			pl.Fill(ui.Rect{
				X: cell.X + cell.W + gap/2 - d/2,
				Y: cell.Y + cell.H - d - cellH*0.04,
				W: d, H: d,
			}, lit, d/2)
		}
	}
	drawQualityMark(pl, r, reading.Quality, tk)
}

// drawDigit paints one cell's lit and unlit segments. A zero mask leaves only
// the unlit segments, which is the blank cell.
func drawDigit(pl *ui.Painter, r ui.Rect, mask uint8, lit, unlit ui.Color) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	t := max(2, min(r.W*0.18, r.H*0.11))
	half := (r.H - t) / 2
	inset := t * 0.6
	segments := [7]ui.Rect{
		{X: r.X + inset, Y: r.Y, W: r.W - 2*inset, H: t},                // a
		{X: r.X + r.W - t, Y: r.Y + inset, W: t, H: half - inset},       // b
		{X: r.X + r.W - t, Y: r.Y + r.H/2 + t/2, W: t, H: half - inset}, // c
		{X: r.X + inset, Y: r.Y + r.H - t, W: r.W - 2*inset, H: t},      // d
		{X: r.X, Y: r.Y + r.H/2 + t/2, W: t, H: half - inset},           // e
		{X: r.X, Y: r.Y + inset, W: t, H: half - inset},                 // f
		{X: r.X + inset, Y: r.Y + (r.H-t)/2, W: r.W - 2*inset, H: t},    // g
	}
	for i, seg := range segments {
		if seg.W <= 0 || seg.H <= 0 {
			continue
		}
		color := unlit
		if mask&(1<<uint(i)) != 0 {
			color = lit
		}
		pl.Fill(seg, color, t/2)
	}
}
