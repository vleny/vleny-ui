package industrial

import (
	"math"
	"strconv"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
	"github.com/vleny/vleny-ui/ui/bind"
)

// Limits are the warning and critical thresholds of a scale. Nil means no
// thresholds. A pair that does not climb, or a threshold left at zero while
// its companion is also zero, draws no edge; callers that want only high
// limits leave the low pair zero, and the other way around.
type Limits struct {
	LoLo, Lo, Hi, HiHi float64
}

// resolve uses source when it is set, otherwise a Good reading of value. A
// literal value has no quality or timestamp of its own.
func resolve[T any](value T, source bind.Source[T]) bind.Reading[T] {
	if source != nil {
		return source.Snapshot()
	}
	return bind.Reading[T]{Value: value, Quality: bind.Good}
}

// scaleRange rejects an inverted, empty, or NaN range and falls back to
// 0..100, so a zero Props still draws a meaningful scale.
func scaleRange(min, max float64) (float64, float64) {
	if math.IsNaN(min) || math.IsNaN(max) || max <= min {
		return 0, 100
	}
	return min, max
}

// scaleFraction maps value onto [0,1]. A NaN value sits at the low end.
func scaleFraction(value, min, max float64) float32 {
	if max <= min {
		return 0
	}
	f := (value - min) / (max - min)
	switch {
	case !(f > 0):
		return 0
	case f > 1:
		return 1
	}
	return float32(f)
}

// formatOrNumber is the text used when a control always shows a number, and
// for the accessible value. It keeps the shortest representation that reads
// back as the same float; callers pass Format for decimals or locale.
func formatOrNumber(format func(float64) string, value float64) string {
	if format != nil {
		return format(value)
	}
	return strconv.FormatFloat(value, 'f', -1, 64)
}

// qualityText is the text color for a reading. Bad values stay readable but
// plainly quieter than good ones.
func qualityText(tk *theme.Tokens, q bind.Quality) ui.Color {
	switch q {
	case bind.Uncertain:
		return tk.TextSecondary
	case bind.Bad:
		return tk.TextDisabled
	}
	return tk.TextPrimary
}

// qualityFill pulls a fill toward the container when the reading is not good,
// so a lost signal never looks like a live one.
func qualityFill(tk *theme.Tokens, fill ui.Color, q bind.Quality) ui.Color {
	switch q {
	case bind.Uncertain:
		return theme.Mix(fill, tk.SurfaceRaised, 0.35)
	case bind.Bad:
		return theme.Mix(fill, tk.SurfaceRaised, 0.65)
	}
	return fill
}

// qualityMarkColor is the small status dot's color for a reading. Good leaves
// no dot.
func qualityMarkColor(tk *theme.Tokens, q bind.Quality) ui.Color {
	switch q {
	case bind.Uncertain:
		return tk.Warning
	case bind.Bad:
		return tk.Error
	}
	return ui.Transparent
}

// drawQualityMark paints a small status dot in the top-right corner only for
// Uncertain or Bad. The mark restates the dimming; it is not the only signal.
func drawQualityMark(p *ui.Painter, r ui.Rect, q bind.Quality, tk *theme.Tokens) {
	if q == bind.Good {
		return
	}
	d := max(3, min(min(r.W, r.H)*0.05, 6))
	p.Fill(ui.Rect{X: r.X + r.W - d - 2, Y: r.Y + 2, W: d, H: d},
		qualityMarkColor(tk, q), d/2)
}

// scaleColor is the fill color for value under limits: Primary in the normal
// band, Warning in a warning band, and Error beyond a critical threshold.
func scaleColor(tk *theme.Tokens, limits *Limits, value float64) ui.Color {
	if limits == nil {
		return tk.Primary
	}
	switch {
	case limits.LoLo < limits.Lo && value <= limits.LoLo:
		return tk.Error
	case limits.LoLo < limits.Lo && value < limits.Lo:
		return tk.Warning
	case limits.HiHi > limits.Hi && value >= limits.HiHi:
		return tk.Error
	case limits.Hi < limits.HiHi && value > limits.Hi:
		return tk.Warning
	}
	return tk.Primary
}

// drawCenteredText draws one line centered on cx and returns its height. An
// empty span draws nothing.
func drawCenteredText(p *ui.Painter, cx, y, width float32, span ui.Span) float32 {
	if span.Text == "" {
		return 0
	}
	w, h := p.MeasureText(width, span)
	p.RichText(cx-w/2, y, width, span)
	return h
}

// caption is the quiet title above a scale. An empty title draws no node.
func caption(c *ui.Context, text string) ui.Element {
	if text == "" {
		return ui.Box(c)
	}
	tk := theme.Of(c)
	return ui.Text(c, text).FontSize(uiSizeMeta).FixedLineHeight(uiLineMeta).
		TextColor(tk.TextSecondary).SingleLine()
}

// valueLine is the number under a scale, named in the caller's unit. A Format
// returning "" hides the line while the accessible value keeps the number.
func valueLine(c *ui.Context, format func(float64) string, value float64, unit string, q bind.Quality) ui.Element {
	text := formatOrNumber(format, value)
	if text == "" {
		return ui.Box(c)
	}
	if unit != "" {
		text += " " + unit
	}
	tk := theme.Of(c)
	return ui.Text(c, text).FontSize(uiSizeTitle).FixedLineHeight(uiLineTitle).
		TextColor(qualityText(tk, q)).SingleLine()
}

// The ui package's type scale is re-exported here as unexported constants so
// the industrial files read shorter and keep one source for each value.
const (
	uiSizeMeta       = vui.MetaSize
	uiLineMeta       = vui.MetaLine
	uiSizeBody       = vui.BodySize
	uiLineBody       = vui.BodyLine
	uiSizeTitle      = vui.TitleSize
	uiLineTitle      = vui.TitleLine
	uiWeightSemibold = vui.FontWeightSemibold
)
