package main

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
	"github.com/vleny/vleny-ui/ui/graph"
)

// The fourth node editor sample is the density study: an audio effect chain
// whose nodes carry a parameter per row. It shows the compact scale a node
// body needs — 24-high rows, 12-point text, a surface that appears only under
// the pointer — while the full-size control lives in a popover. The canvas,
// the widgets and the editing stay the library's; only the sample's measures
// and the popover are presentation choices.

const compactAudio graph.DataTypeID = "audio/signal"

const (
	compactSourceType     graph.NodeTypeID = "audio/source"
	compactCompressorType graph.NodeTypeID = "audio/compressor"
	compactOutputType     graph.NodeTypeID = "audio/output"
)

// The node body is laid out in world units, so the rows keep their density
// relative to the node rather than to the screen. The header and the port rows
// are the editor's own measures; the sample only records them so its rows can
// start below them.
const (
	compactNodeW    float32 = 216
	compactHeaderH  float32 = 30
	compactPortRow  float32 = 20
	compactTopGap   float32 = 6
	compactRowH     float32 = 24
	compactRowGap   float32 = 2
	compactRowPadX  float32 = 6
	compactNodePadX float32 = 8
	compactBottom   float32 = 8
	compactPanelW   float32 = 220
	// compactChipW is the interactive part of a row: the value and its
	// chevron. The caption on its left stays inert, so a press there never
	// opens a panel by accident.
	compactChipW float32 = 104
)

// compactWidgetKey names one value inside one node. Values live in the sample,
// not the graph, so editing a row never rebuilds the canvas or takes the
// popover's focus.
type compactWidgetKey struct {
	node graph.NodeID
	key  string
}

type compactDemo struct {
	*nodeDemo
	nums  map[compactWidgetKey]*ui.Signal[float64]
	texts map[compactWidgetKey]*ui.Signal[string]
	picks map[compactWidgetKey]*ui.Signal[string]
	// opens holds each row's popover state. One row opens at a time, as a
	// panel anchored to the row that asked for it.
	opens map[compactWidgetKey]*ui.Signal[bool]
}

func compactHeight(ports, rows int) float64 {
	h := compactHeaderH + float32(ports)*compactPortRow + compactTopGap
	h += float32(rows)*compactRowH + float32(rows-1)*compactRowGap + compactBottom
	return float64(h)
}

// compactCaptions names each row, in paint order. The renderer draws them; the
// widgets hold only the values.
func compactCaptions(t graph.NodeTypeID) []string {
	switch t {
	case compactSourceType:
		return []string{"File", "Rate", "Gain"}
	case compactCompressorType:
		return []string{"Threshold", "Ratio", "Attack", "Release"}
	case compactOutputType:
		return []string{"Format", "Loudness", ""}
	}
	return nil
}

func newCompactDemo(gal *gallery) *compactDemo {
	r := graph.NewRegistry()
	r.RegisterType(graph.DataType{ID: compactAudio, Name: "Audio"})

	// The editor paints a port's label inside the node. An effect chain has no
	// port labels, so every port carries a zero-width name while its key stays
	// readable to the graph and the connection code.
	noLabel := string(rune(0x200b))
	in := []graph.PortSpec{{Key: "in", Name: noLabel, DataType: compactAudio}}
	out := []graph.PortSpec{{Key: "out", Name: noLabel, DataType: compactAudio}}
	register := func(id graph.NodeTypeID, name string, ins, outs []graph.PortSpec, rows int) {
		r.RegisterNode(graph.NodeType{
			ID: id, Name: name, Version: 1,
			Inputs: ins, Outputs: outs,
			Size: graph.Sz(float64(compactNodeW), compactHeight(max(len(ins), len(outs)), rows)),
		})
	}
	register(compactSourceType, "Source", nil, out, 3)
	register(compactCompressorType, "Compressor", in, out, 4)
	register(compactOutputType, "Output", in, nil, 3)

	g := graph.New()
	source := addNode(g, r, compactSourceType, graph.Pt(36, 140))
	source.Data["file"] = "mix_v3.wav"
	source.Data["rate"] = "48 kHz"
	source.Data["gain"] = 0.0
	compressor := addNode(g, r, compactCompressorType, graph.Pt(304, 120))
	compressor.Data["threshold"] = -18.0
	compressor.Data["ratio"] = 4.0
	compressor.Data["attack"] = 10.0
	compressor.Data["release"] = 120.0
	output := addNode(g, r, compactOutputType, graph.Pt(572, 140))
	output.Data["format"] = "WAV"
	output.Data["loudness"] = -14.0

	connect(g, r, source, "out", compressor, "in")
	connect(g, r, compressor, "out", output, "in")

	st := vui.NewNodeEditorState()
	st.Selection.AddNode(compressor.ID)
	// The study opens at 1:1 so a 24-unit row is exactly 24 DIPs; zooming in
	// would hide the density it is meant to show.
	st.View = graph.Fit(g.Bounds(r), gal.nodeCanvasGuess(), 40, 0.2, 1)

	return &compactDemo{
		nodeDemo: &nodeDemo{g: g, reg: r, st: st, sel: ui.NewSignal(compressor.ID)},
		nums:     map[compactWidgetKey]*ui.Signal[float64]{},
		texts:    map[compactWidgetKey]*ui.Signal[string]{},
		picks:    map[compactWidgetKey]*ui.Signal[string]{},
		opens:    map[compactWidgetKey]*ui.Signal[bool]{},
	}
}

func drawCompactGraph(g *gallery) {
	if g.compact == nil {
		g.compact = newCompactDemo(g)
	}
	d := g.compact
	tk := theme.Of()
	widgets := map[graph.NodeTypeID]vui.NodeWidgets{
		compactSourceType:     d.widgets,
		compactCompressorType: d.widgets,
		compactOutputType:     d.widgets,
	}
	renderers := map[graph.NodeTypeID]vui.NodeRenderer{
		compactSourceType:     drawCompactBody,
		compactCompressorType: drawCompactBody,
		compactOutputType:     drawCompactBody,
	}
	drawNodeCanvas(nodeCanvas{
		g:        g,
		demo:     d.nodeDemo,
		label:    "紧凑参数节点",
		bg:       g.nodeBg,
		editable: true,
		behavior: vui.NodeEditorBehavior{
			ZoomOnWheel:   true,
			AutoPan:       true,
			RaiseOnSelect: true,
			// Keep the rows mounted longer than the kit's default: on a
			// narrow window the sample still frames the whole chain, and a
			// barely legible row reads better than an empty node body.
			WidgetMinZoom: 0.35,
		},
		widgets:   widgets,
		renderers: renderers,
		band: func() {
			vui.Lucide("activity", 16, tk.TextSecondary).Style(style.AlignSelf(style.Center))
			ui.Text("Audio").Style(style.FontSize(vui.BodySize), style.FontWeight(style.Weight(vui.FontWeightSemibold)), style.TextColor(tk.TextPrimary))
			vui.Badge("紧凑", vui.BadgeProps{})
			ui.Text("24 行高 · 12 号字").Style(style.FontSize(vui.MetaSize), style.TextColor(tk.TextTertiary))
		},
		hint: d.detail,
	})
}

func (d *compactDemo) detail() string {
	n := d.g.Node(d.sel.Get())
	if n == nil {
		return "点击右侧数值，在浮层里用完整控件编辑；标签区不接指针，行高 24、字号 12。"
	}
	return n.Title + " · 标签不接指针，点数值才打开浮层。"
}

// number returns the sample's value for a numeric widget, creating it from the
// node's initial Data the first time the widget is built.
func (d *compactDemo) number(n *graph.Node, key string, def float64) *ui.Signal[float64] {
	id := compactWidgetKey{node: n.ID, key: key}
	if s := d.nums[id]; s != nil {
		return s
	}
	value := def
	switch v := n.Data[key].(type) {
	case float64:
		value = v
	case int:
		value = float64(v)
	}
	s := ui.NewSignal(value)
	d.nums[id] = s
	return s
}

func (d *compactDemo) text(n *graph.Node, key, def string) *ui.Signal[string] {
	id := compactWidgetKey{node: n.ID, key: key}
	if s := d.texts[id]; s != nil {
		return s
	}
	value := def
	if v, ok := n.Data[key].(string); ok {
		value = v
	}
	s := ui.NewSignal(value)
	d.texts[id] = s
	return s
}

func (d *compactDemo) pick(n *graph.Node, key, def string) *ui.Signal[string] {
	id := compactWidgetKey{node: n.ID, key: key}
	if s := d.picks[id]; s != nil {
		return s
	}
	value := def
	if v, ok := n.Data[key].(string); ok {
		value = v
	}
	s := ui.NewSignal(value)
	d.picks[id] = s
	return s
}

func (d *compactDemo) openSignal(n *graph.Node, key string) *ui.Signal[bool] {
	id := compactWidgetKey{node: n.ID, key: key}
	if s := d.opens[id]; s != nil {
		return s
	}
	s := ui.NewSignal(false)
	d.opens[id] = s
	return s
}

// toggleOpen opens one row's panel and closes any other, so two rows never
// leave two panels floating over the same node.
func (d *compactDemo) toggleOpen(n *graph.Node, key string) {
	id := compactWidgetKey{node: n.ID, key: key}
	target := d.openSignal(n, key)
	if target.Peek() {
		target.Set(false)
		return
	}
	for other, open := range d.opens {
		if other != id {
			open.Set(false)
		}
	}
	target.Set(true)
}

// compactRowRect is one row in body-local world units. The widgets and the
// density study share this geometry.
func compactRowRect(view vui.NodeView, index int) graph.Rect {
	ports := 0
	if view.Type != nil {
		ports = max(len(view.Type.Inputs), len(view.Type.Outputs))
	}
	top := float32(ports)*compactPortRow + compactTopGap
	return graph.Rect{
		X: float64(compactNodePadX),
		Y: float64(top + float32(index)*(compactRowH+compactRowGap)),
		W: float64(float32(view.Rect.W) - 2*compactNodePadX),
		H: float64(compactRowH),
	}
}

// compactValueRect is the chip that takes the pointer: the trailing value and
// its chevron. The caption on the left of the row stays the canvas's.
func compactValueRect(view vui.NodeView, index int) graph.Rect {
	r := compactRowRect(view, index)
	return graph.Rect{
		X: r.X + r.W - float64(compactChipW),
		Y: r.Y, W: float64(compactChipW), H: r.H,
	}
}

// drawCompactBody paints the row captions; the values live in the widgets, so
// only the trailing chip responds to the pointer and the caption never does.
func drawCompactBody(p *ui.Painter, view vui.NodeView) {
	if view.Body.W <= 0 || view.Body.H <= 0 {
		return
	}
	tk := theme.OfPainter(p)
	size := float32(vui.MetaSize)
	for i, caption := range compactCaptions(view.Node.Type) {
		if caption == "" {
			continue
		}
		row := compactRowRect(view, i)
		x := float32(view.Body.X+row.X) + compactRowPadX
		y := float32(view.Body.Y+row.Y) + compactRowH/2 - size*0.62
		p.Text(p.ShapeText(caption, style.Of(style.FontSize(size)), 0), x, y, tk.TextTertiary)
	}
}

func (d *compactDemo) widgets(view vui.NodeView) []vui.NodeWidget {
	n := view.Node
	at := func(i int) vui.NodeWidget {
		return vui.NodeWidget{Key: fmt.Sprintf("row-%d", i), Rect: compactValueRect(view, i)}
	}
	widget := func(i int, key string, build func() ui.Element) vui.NodeWidget {
		w := at(i)
		w.Key = key
		w.Build = func(vui.NodeWidgetView) ui.Element { return build() }
		return w
	}
	number := func(i int, key, caption string, lo, hi, step float64, format func(float64) string) vui.NodeWidget {
		sig := d.number(n, key, 0)
		return widget(i, key, func() ui.Element {
			return d.valueRow(n, key, caption, func() string { return format(sig.Get()) }, func() {
				compactPanel(caption, func() {
					vui.ScrubLabel(sig, lo, hi, step, vui.ScrubLabelProps{Format: format, Width: compactPanelW})
				})
			})
		})
	}
	textRow := func(i int, key, caption string) vui.NodeWidget {
		sig := d.text(n, key, "")
		return widget(i, key, func() ui.Element {
			return d.valueRow(n, key, caption, sig.Get, func() {
				compactPanel(caption, func() {
					vui.Input(sig, vui.InputProps{}).Style(style.Width(compactPanelW))
				})
			})
		})
	}
	selectRow := func(i int, key, caption string, options []vui.SelectOption[string]) vui.NodeWidget {
		sig := d.pick(n, key, "")
		return widget(i, key, func() ui.Element {
			return d.valueRow(n, key, caption, sig.Get, func() {
				compactPanel(caption, func() {
					vui.Select(sig, options, vui.SelectProps{Width: compactPanelW})
				})
			})
		})
	}

	switch n.Type {
	case compactSourceType:
		return []vui.NodeWidget{
			textRow(0, "file", "File"),
			selectRow(1, "rate", "Rate", []vui.SelectOption[string]{
				{Value: "44.1 kHz", Label: "44.1 kHz"},
				{Value: "48 kHz", Label: "48 kHz"},
				{Value: "96 kHz", Label: "96 kHz"},
			}),
			number(2, "gain", "Gain", -24, 24, 0.5, compactDB),
		}
	case compactCompressorType:
		return []vui.NodeWidget{
			number(0, "threshold", "Threshold", -60, 0, 1, compactDB),
			number(1, "ratio", "Ratio", 1, 20, 0.5, compactRatio),
			number(2, "attack", "Attack", 0, 200, 1, compactMS),
			number(3, "release", "Release", 10, 1000, 5, compactMS),
		}
	case compactOutputType:
		return []vui.NodeWidget{
			selectRow(0, "format", "Format", []vui.SelectOption[string]{
				{Value: "WAV", Label: "WAV"},
				{Value: "FLAC", Label: "FLAC"},
				{Value: "MP3", Label: "MP3"},
			}),
			number(1, "loudness", "Loudness", -24, -6, 0.5, compactLUFS),
			{Key: "render", Rect: compactRowRect(view, 2), Build: func(vui.NodeWidgetView) ui.Element {
				render := vui.Button("Render", vui.ButtonProps{Size: vui.Small, Variant: vui.Primary})
				render.Style(style.Width(style.Fill))
				render.OnClick(func() {
					ui.Current().AddToast(ui.Toast{
						Title:       "已渲染",
						Description: "紧凑节点把动作也压成一行的 24 高按钮。",
						Type:        "success",
						Timeout:     3 * time.Second,
					})
				})
				return render
			}},
		}
	}
	return nil
}

// valueRow is the interactive chip at the end of a row: the value, a chevron
// and the surface that appears only while the pointer rests on it or its panel
// is open. The caption beside it is painted by the renderer, so a press there
// stays the canvas's and never opens a panel by accident.
func (d *compactDemo) valueRow(n *graph.Node, key, caption string, value func() string, panel func()) ui.Element {
	open := d.openSignal(n, key)
	row := ui.ButtonBase().Style(
		style.Width(style.Fill), style.Height(compactRowH),
		style.PaddingX(compactRowPadX), style.Gap(4),
		style.Align(style.Center), style.Justify(style.End),
		style.Radius(theme.RadiusSM), style.Cursor(style.CursorPointer),
		style.Hover(style.Background(theme.FillSubtle)),
		style.When(open, style.Background(theme.FillSubtle)),
	)
	row.OnClick(func() { d.toggleOpen(n, key) })
	// The caption is painted outside the chip, so name the button with both
	// the row's name and its reading for assistive technology.
	row.Label(func() string { return caption + " " + value() })
	row.Children(func() {
		ui.Text(value).Style(
			style.SingleLine(true), style.NoShrink(true), style.FontFeatures("tnum"),
			style.FontSize(vui.MetaSize), style.FixedLineHeight(vui.MetaLine),
			style.TextColor(theme.TextPrimary),
		)
		ui.Icon(vui.Icon("chevron-down")).Style(
			style.Width(12), style.Height(12), style.TextColor(theme.TextTertiary),
		).AccessHidden(true)
	})
	vui.Popover(row, open, vui.PopoverProps{Label: caption}, panel)
	return row
}

// compactPanel is the popover's body: the row's name and the full-size control
// the node body has no room for.
func compactPanel(caption string, control func()) {
	ui.Column().Style(style.Width(compactPanelW), style.Gap(6)).Children(func() {
		ui.Text(caption).Style(
			style.FontSize(vui.MetaSize), style.FixedLineHeight(vui.MetaLine),
			style.TextColor(theme.TextTertiary),
		)
		control()
	})
}

func compactDB(v float64) string    { return fmt.Sprintf("%.1f dB", v) }
func compactRatio(v float64) string { return fmt.Sprintf("%.1f:1", v) }
func compactMS(v float64) string    { return fmt.Sprintf("%.0f ms", v) }
func compactLUFS(v float64) string  { return fmt.Sprintf("%.1f LUFS", v) }
