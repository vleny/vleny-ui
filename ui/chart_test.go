package vlenyui

import (
	"fmt"
	"math"
	"strconv"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"

	"github.com/vleny/vleny-ui/theme"
)

func TestChartSeriesRolesAreDistinctAndFollowAccent(t *testing.T) {
	light, dark := theme.Compile(theme.Light()), theme.Compile(theme.Dark())
	for _, th := range []*ui.Theme{light, dark} {
		seen := map[s.Color]bool{}
		for i := range 8 {
			c := th.Resolve(theme.ChartSeries(i))
			if seen[c] {
				t.Fatalf("series %d repeats an earlier palette color %v", i, c)
			}
			seen[c] = true
		}
	}
	if theme.ChartSeries(8) != theme.ChartSeries(0) {
		t.Error("ChartSeries does not wrap around the palette")
	}

	accent := s.Hex("#1177AA")
	custom := theme.WithAccent(theme.Dark(), accent)
	th := theme.Compile(custom)
	if got := th.Resolve(theme.ChartSeries(0)); got != th.Resolve(s.Palette.Accent) {
		t.Errorf("series 0 = %v, want the custom palette's accent", got)
	}
}

func TestLineChartAxesHoverTooltipAndKeyboard(t *testing.T) {
	labels := []string{"Jan", "Feb", "Mar", "Apr"}
	series := []ChartSeries{
		{Name: "Alpha", Values: []float64{20, 40, 60, 80}},
		{Name: "Beta", Values: []float64{10, 30, 50, 70}},
	}
	formatVal := func(v float64) string { return fmt.Sprintf("%g u", v) }
	describe := func(i int) string { return fmt.Sprintf("point-%d", i) }

	tr := ui.NewTesterWith(func() {
		theme.Apply(theme.Dark())
		LineChart(LineChartProps{
			ChartProps: ChartProps{
				Labels: labels, Height: 200, Tooltip: true,
				Label: "Revenue", Describe: describe, FormatValue: formatVal,
			},
			Series: series,
		})
	}, 520, 260, ui.TesterOptions{Dark: true})
	defer tr.Close()

	// Category labels render at their natural width, not squeezed to zero
	// inside MyGo's zero-width tick slots.
	for _, l := range labels {
		if r, ok := tr.Find(l); !ok || r.W <= 0 {
			t.Fatalf("category label %q missing or zero-width: %+v, %v", l, r, ok)
		}
	}
	if tr.HasText("Alpha") || tr.HasText("20 u") {
		t.Fatal("hover card shows before any point is selected")
	}

	info, ok := tr.AccessNamed("Revenue")
	if !ok || info.Bounds.W <= 0 || info.Bounds.H <= 0 {
		t.Fatalf("plot area with label Revenue not found: %+v, %v", info, ok)
	}
	area := info.Bounds
	band := chart.NewBand(labels...).Padding(chartBandInner, chartBandOuter)
	ptX := func(i int) float32 { return area.X + area.W*band.At(i) }

	// Hovering a category opens the shared cross-series card once per entry
	// and updates its values as the pointer moves.
	tr.MoveTo(ui.Point{X: ptX(1), Y: area.Y + area.H/2})
	for _, text := range []string{"Alpha", "Beta", "40 u", "30 u"} {
		if !tr.HasText(text) {
			t.Errorf("after hover on Feb, %q is not shown", text)
		}
	}
	if _, ok := tr.AccessNamed("point-1"); !ok {
		t.Error("accessible name does not switch to Describe for the chosen point")
	}

	// Moving along the plot updates the card without leaving stale values.
	tr.MoveTo(ui.Point{X: ptX(2), Y: area.Y + area.H/2})
	if !tr.HasText("60 u") || tr.HasText("40 u") {
		t.Error("card values did not follow the pointer to Mar")
	}

	// Leaving clears the selection; keyboard arrows then choose and move it.
	tr.MoveTo(ui.Point{X: 2, Y: 2})
	if tr.HasText("Alpha") {
		t.Fatal("hover card stays after the pointer leaves the plot")
	}
	tr.ClickAt(ui.Point{X: ptX(0), Y: area.Y + area.H/2})
	tr.Key(0, ui.KeyRight)
	if !tr.HasText("40 u") || !tr.HasText("30 u") {
		t.Error("arrow key after click did not select the next point")
	}
	tr.Key(0, ui.KeyEscape)
	if tr.HasText("Alpha") {
		t.Error("Escape did not clear the keyboard selection")
	}
}

func TestLineChartTooltipStaysInsidePlotOnBothSides(t *testing.T) {
	labels := []string{"L1", "L2", "L3", "L4"}
	tr := ui.NewTester(func() {
		theme.Apply(theme.Light())
		LineChart(LineChartProps{
			ChartProps: ChartProps{Labels: labels, Height: 200, Tooltip: true},
			Series:     []ChartSeries{{Name: "OnlySeriesName", Values: []float64{1, 2, 3, 4}}},
		})
	}, 480, 240)
	defer tr.Close()

	area, ok := firstFocusableBounds(tr)
	if !ok {
		t.Fatal("focusable plot area not found")
	}
	band := chart.NewBand(labels...).Padding(chartBandInner, chartBandOuter)

	// On the left, the card sits to the crosshair's right and within the plot.
	tr.MoveTo(ui.Point{X: area.X + area.W*band.At(0), Y: area.Center().Y})
	r, ok := tr.Find("OnlySeriesName")
	if !ok {
		t.Fatal("tooltip series row not found on left hover")
	}
	crossLeft := area.X + area.W*band.At(0)
	if r.X < crossLeft || r.X+r.W > area.X+area.W {
		t.Errorf("left-side tooltip out of bounds: row X %.1f..%.1f, crosshair %.1f, plot right %.1f", r.X, r.X+r.W, crossLeft, area.X+area.W)
	}

	// On the right, the card flips to the crosshair's left and stays inside.
	tr.MoveTo(ui.Point{X: area.X + area.W*band.At(3), Y: area.Center().Y})
	r, ok = tr.Find("OnlySeriesName")
	if !ok {
		t.Fatal("tooltip series row not found on right hover")
	}
	crossRight := area.X + area.W*band.At(3)
	if r.X < area.X || r.X+r.W > crossRight+1 {
		t.Errorf("right-side tooltip did not flip inside plot: row X %.1f..%.1f, crosshair %.1f, plot left %.1f", r.X, r.X+r.W, crossRight, area.X)
	}
}

func TestBarChartTooltipOffByDefaultAndFormatY(t *testing.T) {
	tr := ui.NewTester(func() {
		theme.Apply(theme.Dark())
		BarChart(BarChartProps{
			ChartProps: ChartProps{
				Labels: []string{"A", "B"}, Height: 160,
				YMin: 0, YMax: 200,
				FormatY: func(v float64) string { return "y" + strconv.Itoa(int(v)) },
			},
			Series:  []ChartSeries{{Name: "BarsOnly", Values: []float64{50, 80}}},
			Stacked: true,
		})
	}, 400, 220)
	defer tr.Close()

	area, ok := firstFocusableBounds(tr)
	if !ok {
		t.Fatal("bar chart plot area missing")
	}
	tr.MoveTo(ui.Point{X: area.X + area.W*0.2, Y: area.Center().Y})
	if tr.HasText("BarsOnly") {
		t.Error("zero Tooltip draws a hover card")
	}
	found := false
	for _, a := range tr.AccessAll() {
		if a.Name == "y200" {
			found = true
			break
		}
	}
	if !found {
		t.Error("FormatY did not label the y-axis ticks")
	}
}

func TestChartZeroShortAndNaNDataDoNotPanic(t *testing.T) {
	tr := ui.NewTesterWith(func() {
		theme.Apply(theme.Dark())
		ui.Column().Children(func() {
			LineChart(LineChartProps{})
			BarChart(BarChartProps{})
			LineChart(LineChartProps{
				ChartProps: ChartProps{Labels: []string{"a", "b", "c", "d"}, Height: 100, Tooltip: true},
				Series: []ChartSeries{
					{Values: []float64{1}},                            // shorter than Labels
					{Values: []float64{1, float64NaN(), 3, 4, 99, 9}}, // NaN and trailing values
					{}, // empty values
				},
			})
		})
	}, 500, 500, ui.TesterOptions{Dark: true})
	defer tr.Close()

	for _, a := range tr.AccessAll() {
		if !a.Focusable || a.Bounds.H < 80 || a.Bounds.H > 120 {
			continue
		}
		for i := 0; i < 12; i++ {
			x := a.Bounds.X + a.Bounds.W*float32(i)/11
			tr.MoveTo(ui.Point{X: x, Y: a.Bounds.Center().Y})
			tr.Key(0, ui.KeyRight)
			tr.Key(0, ui.KeyEnd)
		}
		tr.MoveTo(ui.Point{X: 1, Y: 1})
	}
}

func TestMakeChartFrameDomainStackingAndThinning(t *testing.T) {
	labels := make([]string, 40)
	for i := range labels {
		labels[i] = fmt.Sprintf("c%d", i)
	}
	series := []ChartSeries{
		{Values: make([]float64, 40)},
		{Values: make([]float64, 40)},
	}
	for i := range 40 {
		series[0].Values[i] = float64(i + 1)
		series[1].Values[i] = 2 * float64(i+1)
	}
	m := makeChartFrame(chartKindBar, stackStandard, ChartProps{Labels: labels}, series)
	if len(m.xTicks) > chartMaxBottomLabels {
		t.Errorf("bottom ticks %d exceed the thinning cap %d", len(m.xTicks), chartMaxBottomLabels)
	}
	for k := range labels {
		s0, s1 := m.segs[0][k], m.segs[1][k]
		if s0.Lo != 0 || s1.Lo != s0.Hi || s1.Hi != 3*float64(k+1) {
			t.Fatalf("category %d stack segments = %+v, %+v", k, s0, s1)
		}
	}
	if m.y.Lo > 0 || m.y.Hi < 120 {
		t.Errorf("stacked y domain %v..%v does not cover 0..120", m.y.Lo, m.y.Hi)
	}

	// Auto line domain ignores trailing values past Labels.
	lineM := makeChartFrame(chartKindLine, stackNone, ChartProps{Labels: []string{"a", "b"}},
		[]ChartSeries{{Values: []float64{10, 20, 10000}}})
	if lineM.y.Hi > 100 {
		t.Errorf("values past Labels stretched the domain to %v", lineM.y.Hi)
	}
	if len(lineM.vals[0]) != 2 || len(lineM.ys[0]) != 2 {
		t.Errorf("frame kept values past Labels: %v", lineM.vals[0])
	}

	// Grouped bar slots never overlap.
	sp := chart.NewBand([]string{"a", "b"}...).Padding(0.2, 0.1).Band(0)
	var prevHi float32 = -1
	for si := range 3 {
		lo, hi := barSlotX(ui.Rect{X: 0, W: 300}, sp, 3, si)
		if prevHi >= lo || hi <= lo {
			t.Errorf("bar slot %d overlaps or has no width: %v..%v after %v", si, lo, hi, prevHi)
		}
		prevHi = hi
	}
}

func TestChartTooltipHidesUndefinedPointsForShortSeries(t *testing.T) {
	m := makeChartFrame(chartKindLine, stackNone, ChartProps{Labels: []string{"a", "b", "c"}},
		[]ChartSeries{{Values: []float64{5}}, {Values: []float64{1, float64NaN()}}})
	if _, ok := m.pointY(1, 1); ok {
		t.Error("NaN point reports a drawable y position")
	}
	if _, ok := m.pointY(0, 1); ok {
		t.Error("point beyond a short series reports a drawable y position")
	}
	if _, ok := m.pointY(5, 0); ok {
		t.Error("out-of-range series reports a drawable y position")
	}
}

func TestPieChartLegendHoverCenterReadoutAndPin(t *testing.T) {
	tr := ui.NewTesterWith(func() {
		theme.Apply(theme.Dark())
		ui.Column().Style(s.Padding(16)).Children(func() {
			PieChart(PieChartProps{
				Donut: true, CenterTitle: "Total", FormatValue: func(v float64) string { return fmt.Sprintf("%g 项", v) },
				Label: "Storage share",
				Slices: []PieSlice{
					{Name: "Docs", Value: 30},
					{Name: "Media", Value: 60},
					{Name: "Logs", Value: 10},
				},
			})
		})
	}, 560, 280, ui.TesterOptions{Dark: true})
	defer tr.Close()

	if !tr.HasText("Total") || !tr.HasText("100 项") {
		t.Fatalf("donut center must show the total title and sum: %v", tr.HasText("Total"))
	}
	if _, ok := tr.AccessNamed("Storage share"); !ok {
		t.Fatal("pie chart missing its accessible label")
	}

	// Hovering a legend row moves the center readout to that slice.
	media, ok := tr.Find("Media")
	if !ok {
		t.Fatal("legend row Media not found")
	}
	tr.MoveTo(ui.Point{X: media.X + media.W/2, Y: media.Y + media.H/2})
	if !tr.HasText("Media") || !tr.HasText("60 项") {
		t.Fatal("hovering legend Media did not update the ring center readout")
	}

	// Clicking pins the slice after the pointer leaves; clicking again unpins.
	tr.ClickAt(ui.Point{X: media.X + media.W/2, Y: media.Y + media.H/2})
	tr.MoveTo(ui.Point{X: 4, Y: 4})
	if !tr.HasText("60 项") {
		t.Fatal("click did not pin the selected slice")
	}
	tr.ClickAt(ui.Point{X: media.X + media.W/2, Y: media.Y + media.H/2})
	tr.MoveTo(ui.Point{X: 4, Y: 4})
	if tr.HasText("60 项") {
		t.Fatal("second click on the pinned legend row did not unpin it")
	}
}

func TestPieChartZeroAndInvalidValuesDrawTrackWithoutNaNShares(t *testing.T) {
	g := makePieGeometry(PieChartProps{
		Donut: true, Size: 120,
		Slices: []PieSlice{{Name: "a", Value: 0}, {Name: "b", Value: -5}, {Name: "c", Value: math.NaN()}},
	})
	if g.hasValues || g.sum != 0 || g.shares[0] != 0 || g.shares[2] != 0 {
		t.Fatalf("non-positive slices produced shares: %+v", g)
	}
	if g.innerR <= 0 || g.outerR <= g.innerR {
		t.Errorf("donut radii invalid: inner=%v outer=%v", g.innerR, g.outerR)
	}
	tr := ui.NewTesterWith(func() {
		theme.Apply(theme.Dark())
		PieChart(PieChartProps{
			Slices:      []PieSlice{{Name: "Only", Value: 0}},
			FormatShare: func(sh float64) string { return fmt.Sprintf("%g%%", sh*100) },
		})
	}, 320, 220, ui.TesterOptions{Dark: true})
	defer tr.Close()
	if !tr.HasText("0%") {
		t.Fatal("zero-value pie legend did not render 0% share")
	}
}

func TestHorizontalBarChartTopDownCategoriesAndKeyboardSelection(t *testing.T) {
	labels := []string{"Engineering", "Design", "Sales"}
	tr := ui.NewTesterWith(func() {
		theme.Apply(theme.Dark())
		BarChart(BarChartProps{
			ChartProps: ChartProps{Labels: labels, Height: 180, Tooltip: true, Label: "Headcount"},
			Series:     []ChartSeries{{Name: "People", Values: []float64{40, 25, 15}}},
			Horizontal: true,
		})
	}, 480, 240, ui.TesterOptions{Dark: true})
	defer tr.Close()

	first, ok1 := tr.Find("Engineering")
	third, ok2 := tr.Find("Sales")
	if !ok1 || !ok2 || first.W <= 0 {
		t.Fatalf("left category labels missing: %+v %v, %+v %v", first, ok1, third, ok2)
	}
	if first.Y >= third.Y {
		t.Fatalf("first category must sit above last: first=%+v last=%+v", first, third)
	}

	info, ok := tr.AccessNamed("Headcount")
	if !ok {
		t.Fatal("horizontal plot area not found")
	}
	area := info.Bounds
	band := chart.NewBand(labels...).Padding(chartBandInner, chartBandOuter)
	y1 := area.Y + area.H*band.At(1)
	tr.ClickAt(ui.Point{X: area.X + area.W/2, Y: y1})
	if !tr.HasText("Design") || !tr.HasText("25") {
		t.Fatalf("hover on row 2 did not show its category and value")
	}
	tr.Key(0, ui.KeyDown)
	if !tr.HasText("15") {
		t.Error("ArrowDown after hover did not move selection to the next row")
	}
	tr.Key(0, ui.KeyEscape)
	if tr.HasText("People") {
		t.Error("Escape did not clear horizontal bar selection")
	}
}

func TestNormalizedBarAndStackedAreaDomainsAndTotals(t *testing.T) {
	labels := []string{"A", "B"}
	norm := makeChartFrame(chartKindBar, stackPercent, ChartProps{Labels: labels},
		[]ChartSeries{{Values: []float64{1, 3}}, {Values: []float64{1, 1}}})
	if norm.y.Lo != 0 || norm.y.Hi != 1 {
		t.Fatalf("normalized y domain = %v..%v, want 0..1", norm.y.Lo, norm.y.Hi)
	}
	if norm.segs[0][0].Hi != 0.5 || norm.segs[1][0].Lo != 0.5 || norm.segs[1][0].Hi != 1 {
		t.Fatalf("normalized segments = %+v, %+v", norm.segs[0][0], norm.segs[1][0])
	}
	m := makeChartFrame(chartKindLine, stackStandard, ChartProps{Labels: labels, TotalLabel: "Sum"},
		[]ChartSeries{{Values: []float64{10, 20}}, {Values: []float64{5, 15}}})
	if m.loYs[1][0] >= m.ys[1][0] {
		t.Errorf("stacked line bottom %v not below top %v", m.loYs[1][0], m.ys[1][0])
	}
	if m.totals[0] != 15 || m.totals[1] != 35 {
		t.Errorf("stack totals = %v, want [15 35]", m.totals)
	}

	tr := ui.NewTesterWith(func() {
		theme.Apply(theme.Dark())
		LineChart(LineChartProps{
			ChartProps: ChartProps{Labels: labels, Height: 180, Tooltip: true, TotalLabel: "Sum", Label: "Stacked"},
			Series:     []ChartSeries{{Name: "S1", Values: []float64{10, 20}}, {Name: "S2", Values: []float64{5, 15}}},
			Stacked:    true,
		})
	}, 420, 240, ui.TesterOptions{Dark: true})
	defer tr.Close()
	info, ok := tr.AccessNamed("Stacked")
	if !ok {
		t.Fatal("stacked plot not found")
	}
	area := info.Bounds
	band := chart.NewBand(labels...).Padding(chartBandInner, chartBandOuter)
	tr.MoveTo(ui.Point{X: area.X + area.W*band.At(0), Y: area.Y + area.H/2})
	if !tr.HasText("Sum") || !tr.HasText("15") {
		t.Errorf("stacked tooltip missing total label or value: Sum=%v 15=%v", tr.HasText("Sum"), tr.HasText("15"))
	}
}

func float64NaN() float64 { return math.NaN() }

func firstFocusableBounds(tr *ui.Tester) (ui.Rect, bool) {
	for _, a := range tr.AccessAll() {
		if a.Focusable {
			return a.Bounds, true
		}
	}
	return ui.Rect{}, false
}
