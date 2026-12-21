package main

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
	"github.com/vleny/vleny-ui/ui/graph"
)

// The IIoT sample draws an edge-computing plant as three zones, left to right:
// field acquisition, edge control, and a safety interlock that ends in an alarm
// horn and a stop relay. The graph and its mock telemetry are the sample's; the
// canvas only projects what it is handed. Every visual is painted by the
// sample: one restrained card per node, a dense row per channel, and a type
// shape on every port.

const (
	iiotFloat graph.DataTypeID = "iiot/float"
	iiotBool  graph.DataTypeID = "iiot/bool"
	iiotBus   graph.DataTypeID = "iiot/bus"
)

const (
	iiotGatewayType   graph.NodeTypeID = "iiot/gateway"
	iiotWaveformType  graph.NodeTypeID = "iiot/waveform"
	iiotPIDType       graph.NodeTypeID = "iiot/pid"
	iiotMuxType       graph.NodeTypeID = "iiot/mux"
	iiotThresholdType graph.NodeTypeID = "iiot/threshold"
	iiotMathType      graph.NodeTypeID = "iiot/math"
	iiotAlarmType     graph.NodeTypeID = "iiot/alarm"
	iiotRelayType     graph.NodeTypeID = "iiot/relay"
)

// The type inks are shared by the wires, the ports and the band's legend.
var iiotTypeColors = map[graph.DataTypeID]style.Color{
	iiotFloat: style.Hex("#57B08A"),
	iiotBool:  style.Hex("#5E9BD8"),
	iiotBus:   style.Hex("#A98BD8"),
}

// A single signal is a 2 DIP wire; a merged bus is heavier, but still light
// enough to read as a wire rather than a selection.
const (
	iiotWireW float32 = 2
	iiotBusW  float32 = 3.5
)

// The mock console drives three scenarios.
const (
	iiotNormal = iota
	iiotOverheat
	iiotDisconnect
)

// iiotDemo is the sample's state. Everything below the graph is presentation
// data: telemetry readings, widget values and the hovered chain.
type iiotDemo struct {
	*nodeDemo
	rt graph.Runtime

	pidP, pidI, pidD *ui.Signal[float64]
	fader            *ui.Signal[float64]
	paused           *ui.Signal[bool]
	window           *ui.Signal[int]
	routeMode        *ui.Signal[int]
	mode             *ui.Signal[int]

	// focus is rebuilt when the hovered target changes; the renderers only read.
	focus iiotFocus

	// rejectPort and rejectAt carry a refused link's flash.
	rejectPort graph.PortID
	rejectAt   time.Time

	muxChannels int
}

type iiotFocus struct {
	nodes map[graph.NodeID]bool
	edges map[graph.EdgeID]bool
	at    time.Time
}

const (
	iiotGatewayW float64 = 210
	iiotGatewayH float64 = 368
	iiotMuxW     float64 = 210
	iiotMuxH     float64 = 30 + 4*20 + 56
	iiotThreshW  float64 = 250
	iiotThreshH  float64 = 172
	iiotMathW    float64 = 120
	iiotMathH    float64 = 64
	iiotScopeW   float64 = 440
	iiotScopeH   float64 = 280
	iiotPIDW     float64 = 330
	iiotPIDH     float64 = 300
	iiotActW     float64 = 200
	iiotActH     float64 = 140
)

func newIIoTDemo() *iiotDemo {
	r := graph.NewRegistry()
	r.RegisterType(graph.DataType{ID: iiotFloat, Name: "Float"})
	r.RegisterType(graph.DataType{ID: iiotBool, Name: "Boolean"})
	r.RegisterType(graph.DataType{ID: iiotBus, Name: "Bus"})
	// A bus carries any scalar; the interlock inputs read floats through an
	// explicit conversion.
	r.RegisterConversion(graph.Conversion{From: iiotBus, To: iiotFloat, Explicit: true})

	blank := string(rune(0x200b))
	port := func(key string, t graph.DataTypeID, dir graph.Direction) graph.PortSpec {
		return graph.PortSpec{Key: key, Name: blank, DataType: t, Direction: dir}
	}
	bus := func(key string) graph.PortSpec {
		return graph.PortSpec{Key: key, Name: blank, DataType: iiotBus, Direction: graph.Out, MaxConnections: graph.MultiConnection}
	}

	gatewayOuts := make([]graph.PortSpec, 16)
	for i := range gatewayOuts {
		gatewayOuts[i] = port(fmt.Sprintf("ch%d", i+1), iiotFloat, graph.Out)
	}
	register := func(t graph.NodeType, size graph.Size) {
		t.Version = 1
		t.Size = size
		r.RegisterNode(t)
	}
	register(graph.NodeType{ID: iiotGatewayType, Name: "边缘网关", Outputs: gatewayOuts},
		graph.Sz(iiotGatewayW, iiotGatewayH))
	register(graph.NodeType{ID: iiotWaveformType, Name: "示波器",
		Inputs: []graph.PortSpec{port("ch1", iiotFloat, graph.In), port("ch2", iiotFloat, graph.In)}},
		graph.Sz(iiotScopeW, iiotScopeH))
	register(graph.NodeType{ID: iiotPIDType, Name: "PID 控制器",
		Inputs:  []graph.PortSpec{port("pv", iiotFloat, graph.In)},
		Outputs: []graph.PortSpec{port("out", iiotFloat, graph.Out)}},
		graph.Sz(iiotPIDW, iiotPIDH))
	register(graph.NodeType{ID: iiotMuxType, Name: "总线合并",
		Inputs: []graph.PortSpec{
			port("in1", iiotFloat, graph.In), port("in2", iiotFloat, graph.In),
			port("in3", iiotFloat, graph.In), port("in4", iiotFloat, graph.In),
		},
		Outputs: []graph.PortSpec{bus("bus")}},
		graph.Sz(iiotMuxW, iiotMuxH))
	register(graph.NodeType{ID: iiotThresholdType, Name: "阈值联锁",
		Inputs:  []graph.PortSpec{port("value", iiotFloat, graph.In)},
		Outputs: []graph.PortSpec{port("ok", iiotBool, graph.Out), port("trip", iiotBool, graph.Out)}},
		graph.Sz(iiotThreshW, iiotThreshH))
	register(graph.NodeType{ID: iiotMathType, Name: "逻辑",
		Inputs:  []graph.PortSpec{port("in", iiotFloat, graph.In)},
		Outputs: []graph.PortSpec{port("out", iiotFloat, graph.Out)}},
		graph.Sz(iiotMathW, iiotMathH))
	register(graph.NodeType{ID: iiotAlarmType, Name: "声光报警",
		Inputs: []graph.PortSpec{port("trigger", iiotBool, graph.In)}},
		graph.Sz(iiotActW, iiotActH))
	register(graph.NodeType{ID: iiotRelayType, Name: "停机继电器",
		Inputs: []graph.PortSpec{port("trigger", iiotBool, graph.In)}},
		graph.Sz(iiotActW, iiotActH))

	g := graph.New()
	g.SetRules(graph.Rules{Acyclic: true})

	add := func(t graph.NodeTypeID, name string, x, y float64, data map[string]any) *graph.Node {
		n := addNode(g, r, t, graph.Pt(x, y))
		// The sample paints its own header, so the editor's title stays empty;
		// a title it drew would stay bright inside a faded node.
		n.Title = ""
		n.Data["name"] = name
		for k, v := range data {
			n.Data[k] = v
		}
		return n
	}

	// The plant is laid out wide: one zone fills the canvas at 1:1 and the rest
	// is panned to, instead of shrinking a whole factory into one frame.
	//
	// Zone A — field acquisition.
	gw1 := add(iiotGatewayType, "PLC-01", 70, 330, map[string]any{"rate": "100 Hz", "latency": "12 ms"})
	gw2 := add(iiotGatewayType, "PLC-02", 70, 860, map[string]any{"rate": "50 Hz", "latency": "18 ms"})
	mux := add(iiotMuxType, "数据总线", 450, 640, nil)

	// Zone B — edge compute and control.
	avg1 := add(iiotMathType, "AVG", 820, 380, map[string]any{"glyph": "AVG"})
	avg2 := add(iiotMathType, "AVG", 820, 960, map[string]any{"glyph": "AVG"})
	scope := add(iiotWaveformType, "波形监视", 1000, 240, nil)
	pid := add(iiotPIDType, "PID 调节器", 1020, 820, nil)

	// Zone C — safety interlock.
	thTemp := add(iiotThresholdType, "过温联锁", 1830, 380,
		map[string]any{"threshold": 85.0, "unit": "°C", "glyph": ">", "tag": "TEMP"})
	thPress := add(iiotThresholdType, "超压联锁", 1830, 880,
		map[string]any{"threshold": 120.0, "unit": "kPa", "glyph": ">", "tag": "PRESS"})
	horn := add(iiotAlarmType, "声光报警器", 2170, 400, map[string]any{"tag": "HORN"})
	relay := add(iiotRelayType, "停机继电器", 2170, 880, map[string]any{"tag": "STOP"})

	connect(g, r, gw1, "ch1", mux, "in1")
	connect(g, r, gw1, "ch2", mux, "in2")
	connect(g, r, gw2, "ch1", mux, "in3")
	connect(g, r, gw2, "ch2", mux, "in4")
	connect(g, r, mux, "bus", avg1, "in")
	connect(g, r, mux, "bus", avg2, "in")
	connect(g, r, avg1, "out", scope, "ch1")
	connect(g, r, avg2, "out", pid, "pv")
	connect(g, r, gw1, "ch3", scope, "ch2")
	connect(g, r, pid, "out", thTemp, "value")
	connect(g, r, pid, "out", thPress, "value")
	connect(g, r, thTemp, "trip", horn, "trigger")
	connect(g, r, thPress, "trip", relay, "trigger")

	group := func(ids []graph.NodeID, title, color string, rect graph.Rect) {
		gr := g.GroupNodes(ids, title, r)
		if gr == nil {
			return
		}
		gr.Rect = rect
		gr.Color = color
	}
	group([]graph.NodeID{gw1.ID, gw2.ID, mux.ID}, "A · 现场采集", "zoneA",
		graph.Rect{X: 30, Y: 270, W: 660, H: 1010})
	group([]graph.NodeID{avg1.ID, avg2.ID, scope.ID, pid.ID}, "B · 边缘计算与控制", "zoneB",
		graph.Rect{X: 760, Y: 190, W: 770, H: 1170})
	group([]graph.NodeID{thTemp.ID, thPress.ID, horn.ID, relay.ID}, "C · 安全联锁执行", "zoneC",
		graph.Rect{X: 1780, Y: 320, W: 620, H: 740})

	// Open on the field zone at 1:1; Fit frames the whole plant on demand.
	st := vui.NewNodeEditorState()
	st.Selection.AddNode(mux.ID)
	st.View = graph.Viewport{Pan: graph.Pt(30, 270), Zoom: 1}

	return &iiotDemo{
		nodeDemo:    &nodeDemo{g: g, reg: r, st: st, sel: ui.NewSignal(mux.ID)},
		pidP:        ui.NewSignal(1.2),
		pidI:        ui.NewSignal(0.8),
		pidD:        ui.NewSignal(0.35),
		fader:       ui.NewSignal(0.62),
		paused:      ui.NewSignal(false),
		window:      ui.NewSignal(0),
		routeMode:   ui.NewSignal(0),
		mode:        ui.NewSignal(iiotNormal),
		muxChannels: 4,
	}
}

func drawIIoTGraph(g *gallery) {
	if g.iiot == nil {
		g.iiot = newIIoTDemo()
	}
	d := g.iiot
	tk := theme.Of()
	body := func(p *ui.Painter, view vui.NodeView) { drawIIoTBody(p, view, d, tk) }
	decor := func(p *ui.Painter, view vui.NodeView) { decorateIIoTNode(p, view, d, tk) }
	wire := func(p *ui.Painter, view vui.EdgeView) { drawIIoTEdge(p, view, d, tk) }
	types := []graph.NodeTypeID{
		iiotGatewayType, iiotWaveformType, iiotPIDType, iiotMuxType,
		iiotThresholdType, iiotMathType, iiotAlarmType, iiotRelayType,
	}
	renderers := map[graph.NodeTypeID]vui.NodeRenderer{}
	decorators := map[graph.NodeTypeID]vui.NodeDecorator{}
	for _, t := range types {
		renderers[t] = body
		decorators[t] = decor
	}
	widgets := map[graph.NodeTypeID]vui.NodeWidgets{
		iiotPIDType:      d.pidWidgets,
		iiotWaveformType: d.scopeWidgets,
		iiotMuxType:      d.muxWidgets,
	}

	// Console signals drive the canvas outside its own edits: a scenario
	// switch repaints, a routing switch reroutes, a paused window still
	// redraws when its time span changes.
	ui.Watch(func() int { return d.mode.Get() }, func(int, int) { d.st.Invalidate() })
	ui.Watch(func() bool { return d.paused.Get() }, func(bool, bool) { d.st.Invalidate() })
	ui.Watch(func() int { return d.window.Get() }, func(int, int) { d.st.Invalidate() })
	ui.Watch(func() int { return d.routeMode.Get() }, func(int, int) { d.st.RefreshGeometry() })

	drawNodeCanvas(nodeCanvas{
		g:        g,
		demo:     d.nodeDemo,
		label:    "工业物联网边缘监控链路",
		bg:       g.nodeBg,
		editable: true,
		behavior: vui.NodeEditorBehavior{
			ZoomOnWheel:   true,
			RaiseOnSelect: true,
			Minimap:       true,
			WidgetMinZoom: 0.3,
			Links: vui.NodeEditorLinkOptions{
				PaletteOnEmpty: true,
				FilterPalette:  true,
				AutoConnect:    true,
				DragFromInput:  true,
			},
		},
		labels: vui.NodeEditorLabels{
			AddTitle:       "添加节点",
			AddPlaceholder: "搜索节点类型",
			AddEmpty:       "没有匹配的节点",
			AddAnchor:      "添加锚点",
			RemoveAnchor:   "删除锚点",
			FitGroup:       "收紧组框",
			Menu: vui.NodeEditorMenuLabels{
				Copy: "复制", Cut: "剪切", Delete: "删除",
				Collapse: "折叠", Expand: "展开",
				Group: "编组", Ungroup: "取消编组", Raise: "置顶",
			},
		},
		events: func(ev *vui.NodeEditorEvents) {
			ev.OnHover = func(h vui.NodeEditorHover) { d.focusOn(h.Target) }
			ev.OnConnectRejected = func(_, to graph.PortID, _ graph.ConnectCheck) {
				d.rejectPort = to
				d.rejectAt = time.Now()
				d.st.Invalidate()
			}
			ev.OnNodeDoubleClick = func(id graph.NodeID) { d.report(id) }
		},
		route:      d.edgeRoute,
		runtime:    &d.rt,
		hideTypes:  true,
		renderers:  renderers,
		decorators: decorators,
		widgets:    widgets,
		edge:       wire,
		typeColors: iiotTypeColors,
		groupColors: map[string]style.Color{
			"zoneA": style.Hex("#4E7A67"),
			"zoneB": style.Hex("#54687E"),
			"zoneC": style.Hex("#7A5656"),
		},
		band: func() {
			vui.Lucide("cpu", 16, tk.TextSecondary).Style(style.AlignSelf(style.Center))
			ui.Text("IIoT").Style(style.FontSize(vui.BodySize), style.FontWeight(style.Weight(vui.FontWeightSemibold)), style.TextColor(tk.TextPrimary))
			vui.Badge("边缘计算", vui.BadgeProps{})
			vui.Badge("实时链路", vui.BadgeProps{Tone: vui.ToneSuccess})
			// A legend keeps the wire grammar readable: color names the type,
			// weight names the bus, so a heavier cord cannot pass for a bug.
			ui.Box().Style(style.Width(1), style.Height(16), style.Background(tk.Border), style.AlignSelf(style.Center))
			wire := func(w float32, c style.Color, label string) {
				ui.Row().Style(style.Gap(5), style.Align(style.Center)).Children(func() {
					ui.Box().Style(style.Width(16), style.Height(w), style.Radius(w/2), style.Background(c), style.AlignSelf(style.Center))
					ui.Text(label).Style(style.FontSize(vui.MetaSize), style.TextColor(tk.TextTertiary))
				})
			}
			wire(iiotWireW, iiotTypeColors[iiotFloat], "浮点")
			wire(iiotWireW, iiotTypeColors[iiotBool], "布尔")
			wire(iiotBusW, iiotTypeColors[iiotBus], "总线")
		},
		overlay: d.console,
		hint:    d.detail,
	})
}

// console is the demo's floating console, anchored to the canvas's bottom-left
// like a plant operator panel: the three simulation scenarios and the routing
// switch, over the canvas rather than in the page band.
func (d *iiotDemo) console() {
	tk := theme.Of()
	ui.Box().Style(style.Position(style.Absolute), style.Left(14), style.Bottom(14)).
		Children(func() {
			bar := ui.Row().Style(
				style.Padding(6), style.PaddingX(8), style.Gap(6), style.Align(style.Center),
				style.Background(tk.SurfaceRaised.Alpha(0.94)),
				style.Radius(theme.RadiusMD),
				style.BorderWidth(1), style.BorderColor(tk.Border),
				style.Shadow(style.BoxShadow{Y: 6, Blur: 20, Color: style.RGBA(0, 0, 0, 0.35)}),
			)
			bar.Children(func() {
				ui.Text("模拟").Style(style.FontSize(vui.MetaSize), style.TextColor(tk.TextTertiary))
				ui.Dynamic(func() {
					mode := d.mode.Get()
					choice := func(label string, value int) {
						variant := vui.Default
						if mode == value {
							variant = vui.Primary
						}
						b := vui.Button(label, vui.ButtonProps{Size: vui.Small, Variant: variant})
						b.OnClick(func() { d.mode.Set(value) })
					}
					choice("巡检", iiotNormal)
					choice("过温", iiotOverheat)
					choice("断线", iiotDisconnect)
				})
				ui.Box().Style(style.Width(1), style.Height(18), style.Background(tk.Border))
				ui.Text("走线").Style(style.FontSize(vui.MetaSize), style.TextColor(tk.TextTertiary))
				vui.Segmented(d.routeMode, []string{"曲线", "折线"}).Label("连线走线")
			})
		})
}

// report answers a node double click with the node's own reading, so the
// gesture has visible feedback beyond the selection outline.
func (d *iiotDemo) report(id graph.NodeID) {
	n := d.g.Node(id)
	if n == nil {
		return
	}
	name, _ := n.Data["name"].(string)
	ui.Current().AddToast(ui.Toast{
		Title:       name,
		Description: d.detail(),
		Type:        "info",
		Timeout:     3 * time.Second,
	})
}

// focusOn rebuilds the chain kept bright for the hovered target.
func (d *iiotDemo) focusOn(target graph.EntityRef) {
	f := iiotFocus{at: time.Now()}
	switch target.Kind {
	case graph.EntityNode:
		d.walkFocus(target.Node(), &f)
	case graph.EntityPort:
		if p := d.g.Port(target.Port()); p != nil {
			d.walkFocus(p.Node, &f)
		}
	case graph.EntityEdge:
		e := d.g.Edge(target.Edge())
		if e != nil {
			from, to := d.g.Port(e.From), d.g.Port(e.To)
			if from != nil && to != nil {
				f.edges = map[graph.EdgeID]bool{e.ID: true}
				d.walkFocus(from.Node, &f)
				d.walkFocus(to.Node, &f)
			}
		}
	}
	d.focus = f
	d.st.Invalidate()
}

// walkFocus collects one node's upstream and downstream chain in both
// directions, so a wire under the pointer lights every hop around it.
func (d *iiotDemo) walkFocus(start graph.NodeID, f *iiotFocus) {
	if start == 0 {
		return
	}
	if f.nodes == nil {
		f.nodes = map[graph.NodeID]bool{}
		f.edges = map[graph.EdgeID]bool{}
	}
	queue := []graph.NodeID{start}
	f.nodes[start] = true
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		for _, e := range d.g.EdgesOfNode(id) {
			f.edges[e.ID] = true
			from, to := d.g.Port(e.From), d.g.Port(e.To)
			if from == nil || to == nil {
				continue
			}
			next := from.Node
			if next == id {
				next = to.Node
			}
			if !f.nodes[next] {
				f.nodes[next] = true
				queue = append(queue, next)
			}
		}
	}
}

// dimAt resolves how strongly an entity keeps its ink: 1 while nothing is
// focused or the entity is on the chain, 0.2 elsewhere. The fade runs over
// 180ms from the moment the pointer moved.
func (d *iiotDemo) dimAt(now time.Time, on bool) float32 {
	if d.focus.at.IsZero() || len(d.focus.nodes) == 0 {
		return 1
	}
	if on {
		return 1
	}
	k := float32(now.Sub(d.focus.at)) / float32(180*time.Millisecond)
	return 1 - 0.8*clampf32(k, 0, 1)
}

func (d *iiotDemo) nodeDim(now time.Time, id graph.NodeID) float32 {
	return d.dimAt(now, d.focus.nodes[id])
}

func (d *iiotDemo) edgeDim(now time.Time, view vui.EdgeView) float32 {
	return d.dimAt(now, d.focus.edges[view.Edge.ID])
}

func clampf32(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// simTime freezes the telemetry clock while the scope is paused.
func (d *iiotDemo) simTime(p *ui.Painter) time.Time {
	now := p.Now()
	if !d.paused.Peek() {
		return now
	}
	ms := now.UnixMilli()
	return time.UnixMilli(ms - ms%500)
}

func (d *iiotDemo) modeNow() int { return d.mode.Peek() }

func (d *iiotDemo) detail() string {
	n := d.g.Node(d.sel.Get())
	if n == nil {
		return "拖动空白处平移画布，滚轮缩放；悬停节点或连线聚焦上下游；紫色粗线为多路合并的总线；左下角切换走线与模拟场景。"
	}
	name, _ := n.Data["name"].(string)
	switch n.Type {
	case iiotPIDType:
		return fmt.Sprintf("%s · P %.2f · I %.2f · D %.2f · 旋钮可拖动，滚轮微调", name, d.pidP.Peek(), d.pidI.Peek(), d.pidD.Peek())
	case iiotThresholdType:
		th, _ := n.Data["threshold"].(float64)
		return fmt.Sprintf("%s · 条件 %v %.0f %v", name, n.Data["glyph"], th, n.Data["unit"])
	case iiotMuxType:
		return fmt.Sprintf("%s · %d 路输入合并为一条总线", name, d.muxChannels)
	}
	return name + " · 拖动标题移动节点，拖动端口连线，类型不符会被拒绝。"
}

// ---------------------------------------------------------------------------
// Node bodies. The editor's header is painted by decorateIIoTNode; the body
// renderer fills the area under it with the node's own readings.

func drawIIoTBody(p *ui.Painter, view vui.NodeView, d *iiotDemo, tk *theme.Tokens) {
	if view.Body.W <= 0 || view.Body.H <= 0 {
		return
	}
	switch view.Node.Type {
	case iiotGatewayType:
		drawIIoTGateway(p, view, d, tk)
	case iiotWaveformType:
		drawIIoTScope(p, view, d, tk)
	case iiotThresholdType:
		drawIIoTThreshold(p, view, d, tk)
	case iiotAlarmType:
		drawIIoTActuator(p, view, d, tk, true)
	case iiotRelayType:
		drawIIoTActuator(p, view, d, tk, false)
	case iiotPIDType:
		// The PID panel is built from real controls; only the channel row and
		// the panel's frame are painted here.
		drawIIoTPIDFrame(p, view, tk)
	case iiotMuxType:
		drawIIoTMux(p, view, d, tk)
	}
}

// iiotName reads the name the sample keeps in Data.
func iiotName(n *graph.Node) string {
	name, _ := n.Data["name"].(string)
	return name
}

// rowValue is the mock reading of one channel, derived from the clock.
func (d *iiotDemo) rowValue(seed float64, now time.Time, mode int) float64 {
	t := float64(now.UnixMilli()) / 1000
	v := 58 + 12*math.Sin(t*1.4+seed) + 3*math.Sin(t*9+seed*2)
	switch mode {
	case iiotOverheat:
		v = 88 + 10*math.Sin(t*3+seed)
	case iiotDisconnect:
		v = 0
	}
	return v
}

// portRows lists a node's ports of one direction in row order, which is how
// the editor stacks them along the left and right edges.
func portRows(view vui.NodeView, dir graph.Direction) []vui.NodePortView {
	var rows []vui.NodePortView
	for _, pv := range view.Ports {
		if pv.Port != nil && pv.Port.Direction == dir {
			rows = append(rows, pv)
		}
	}
	slices.SortFunc(rows, func(a, b vui.NodePortView) int { return a.Port.Index - b.Port.Index })
	return rows
}

// drawPortRow paints one channel row: its name at the leading edge, its
// reading, and a status lamp beside an output port. An input port sits on the
// left edge, so its reading follows the name inside the card; only an output
// has room for a lamp between the reading and the port.
func drawPortRow(p *ui.Painter, tk *theme.Tokens, body graph.Rect, pv vui.NodePortView,
	name, value string, led style.Color, breathe bool) {
	size := float32(vui.MetaSize)
	label := style.Of(style.FontSize(size))
	read := style.Of(style.FontSize(size), style.FontFeatures("tnum"))
	cy := float32(pv.Center.Y)
	x := float32(body.X) + 12
	nameShape := p.ShapeText(name, label, 0)
	p.Text(nameShape, x, cy-size*0.62, tk.TextTertiary)
	if value != "" {
		l := p.ShapeText(value, read, 0)
		vx := x + nameShape.Width + 8
		if pv.Port.Direction == graph.Out {
			vx = float32(pv.Center.X) - 30 - l.Width
		}
		p.Text(l, vx, cy-size*0.62, tk.TextSecondary)
	}
	if pv.Port.Direction == graph.In {
		return
	}
	ledX := float32(pv.Center.X) - 16
	if breathe {
		phase := math.Sin(float64(p.Now().UnixMilli())/640 + pv.Center.Y)
		led = led.Alpha(float32(0.5 + 0.5*(0.5+0.5*phase)))
		if !p.Preferences().ReduceMotion {
			p.AnimationFrameRate(20)
		}
	}
	p.Fill(ui.Rect{X: ledX - 1.5, Y: cy - 1.5, W: 3, H: 3}, led, 1.5)
}

// drawIIoTGateway is a channel bank: sixteen rows, each with its name, reading
// and a breathing lamp. The header carries the sampling rate.
func drawIIoTGateway(p *ui.Painter, view vui.NodeView, d *iiotDemo, tk *theme.Tokens) {
	now := p.Now()
	mode := d.modeNow()
	for i, pv := range portRows(view, graph.Out) {
		v := d.rowValue(float64(i)*0.55, now, mode)
		value := "—"
		if mode != iiotDisconnect {
			value = fmt.Sprintf("%.1f", v)
		}
		led := tk.Success
		switch i % 5 {
		case 3:
			led = tk.Warning
		case 4:
			led = tk.Error
		}
		if mode == iiotOverheat && i%3 == 0 {
			led = tk.Error
		}
		drawPortRow(p, tk, view.Body, pv, fmt.Sprintf("CH %02d", i+1), value, led, true)
	}
}

// drawIIoTMux lists its inputs and names the bus output. The add-channel
// button is the node's one widget, laid out at the body's bottom.
func drawIIoTMux(p *ui.Painter, view vui.NodeView, d *iiotDemo, tk *theme.Tokens) {
	now := p.Now()
	for i, pv := range portRows(view, graph.In) {
		v := d.rowValue(float64(i)*0.9+2, now, d.modeNow())
		value := "—"
		if d.modeNow() != iiotDisconnect {
			value = fmt.Sprintf("%.1f", v)
		}
		drawPortRow(p, tk, view.Body, pv, fmt.Sprintf("IN %d", i+1), value, tk.Success, false)
	}
	for _, pv := range portRows(view, graph.Out) {
		size := float32(vui.MetaSize)
		cy := float32(pv.Center.Y)
		label := style.Of(style.FontSize(size), style.FontWeight(style.Weight(vui.FontWeightSemibold)))
		l := p.ShapeText(fmt.Sprintf("BUS ×%d", d.muxChannels), label, 0)
		x := float32(pv.Center.X) - 30 - l.Width
		p.Text(l, x, cy-size*0.62, tk.TextSecondary)
	}
}

// drawIIoTScope is a dark instrument panel: one rolling trace per channel,
// drawn as a pure function of the sample clock, so pausing freezes it without
// keeping a buffer.
func drawIIoTScope(p *ui.Painter, view vui.NodeView, d *iiotDemo, tk *theme.Tokens) {
	body := view.Body
	// The channel rows name themselves, with a live reading inside the row.
	now := p.Now()
	for i, pv := range portRows(view, graph.In) {
		value := "—"
		if d.modeNow() != iiotDisconnect {
			value = fmt.Sprintf("%.1f", d.rowValue(float64(i)*1.3, now, d.modeNow()))
		}
		drawPortRow(p, tk, body, pv, fmt.Sprintf("CH%d", i+1), value, tk.Success, false)
	}
	// The channel rows take one 20-row band; the transport controls take the
	// next, and the screen starts below both.
	top := float32(len(view.Type.Inputs))*20 + 50
	panel := ui.Rect{X: float32(body.X) + 16, Y: float32(body.Y) + top,
		W: float32(body.W) - 32, H: float32(body.H) - top - 16}
	if panel.W <= 0 || panel.H <= 0 {
		return
	}
	p.Fill(panel, style.Hex("#101418"), 6)
	p.Border(panel, tk.Border, 1, 6)
	// A faint grid, a centre line, and channel ticks on the left.
	for i := 1; i < 8; i++ {
		x := panel.X + panel.W*float32(i)/8
		p.Line(x, panel.Y, x, panel.Y+panel.H, 0.5, style.RGBA(255, 255, 255, 0.05))
	}
	for i := 1; i < 4; i++ {
		y := panel.Y + panel.H*float32(i)/4
		p.Line(panel.X, y, panel.X+panel.W, y, 0.5, style.RGBA(255, 255, 255, 0.05))
	}
	p.Line(panel.X, panel.Y+panel.H/2, panel.X+panel.W, panel.Y+panel.H/2, 0.5, style.RGBA(255, 255, 255, 0.1))

	t := float64(d.simTime(p).UnixMilli()) / 1000
	window := 1.0
	if d.window.Peek() == 1 {
		window = 5
	}
	scenario := d.modeNow()
	trace := func(ch int32, col style.Color, amp, bias float64) {
		var path ui.Path
		const n = 120
		for i := 0; i <= n; i++ {
			frac := float64(i) / n
			at := t - window + frac*window
			v := bias + amp*math.Sin(at*5+float64(ch)*1.7) + amp*0.2*math.Sin(at*21)
			if scenario == iiotOverheat {
				v += 18
			}
			if scenario == iiotDisconnect {
				v = bias
			}
			px := panel.X + float32(frac)*panel.W
			py := panel.Y + panel.H/2 - float32(v)*panel.H/90
			if i == 0 {
				path.MoveTo(px, py)
			} else {
				path.LineTo(px, py)
			}
		}
		p.StrokePath(&path, 1.6, col)
	}
	trace(0, style.Hex("#57B08A"), 16, 4)
	trace(1, style.Hex("#5E9BD8"), 9, -12)
	// A quiet legend in the screen's top-left corner.
	legend := style.Of(style.FontSize(9), style.FontFeatures("tnum"))
	p.Text(p.ShapeText("CH1 5.0 V/div", legend, 0), panel.X+8, panel.Y+6, style.RGBA(255, 255, 255, 0.34))
	win := "1 s/div"
	if d.window.Peek() == 1 {
		win = "5 s/div"
	}
	wl := p.ShapeText(win, legend, 0)
	p.Text(wl, panel.X+panel.W-8-wl.Width, panel.Y+6, style.RGBA(255, 255, 255, 0.34))
	if !d.paused.Peek() && !p.Preferences().ReduceMotion {
		p.AnimationFrameRate(30)
	}
}

// drawIIoTThreshold is the interlock card: a condition plate and a large lamp
// that turns red when the chain trips.
func drawIIoTThreshold(p *ui.Painter, view vui.NodeView, d *iiotDemo, tk *theme.Tokens) {
	body := view.Body
	x := float32(body.X)
	// The input and trip rows come first, as the editor stacks them.
	now := p.Now()
	for i, pv := range portRows(view, graph.Out) {
		cy := float32(pv.Center.Y)
		size := float32(vui.MetaSize)
		name := "OK"
		if pv.Port.Key == "trip" {
			name = "TRIP"
		}
		l := p.ShapeText(name, style.Of(style.FontSize(size)), 0)
		p.Text(l, float32(pv.Center.X)-30-l.Width, cy-size*0.62, tk.TextTertiary)
		_ = i
	}
	for _, pv := range portRows(view, graph.In) {
		cy := float32(pv.Center.Y)
		size := float32(vui.MetaSize)
		l := p.ShapeText("PV", style.Of(style.FontSize(size)), 0)
		p.Text(l, x+12, cy-size*0.62, tk.TextTertiary)
	}

	top := float32(len(portRows(view, graph.Out))) * 20
	plate := ui.Rect{X: x + 12, Y: float32(body.Y) + top + 8,
		W: float32(body.W) - 24, H: 52}
	p.Fill(plate, tk.Surface, theme.RadiusSM)
	p.Border(plate, tk.Border, 1, theme.RadiusSM)
	p.Fill(ui.Rect{X: plate.X, Y: plate.Y, W: 3, H: plate.H}, tk.Error.Alpha(0.8), 1.5)

	th, _ := view.Node.Data["threshold"].(float64)
	glyph, _ := view.Node.Data["glyph"].(string)
	unit, _ := view.Node.Data["unit"].(string)
	tag, _ := view.Node.Data["tag"].(string)
	cond := style.Of(style.FontSize(16), style.FontFeatures("tnum"))
	p.Text(p.ShapeText(fmt.Sprintf("%s %.0f %s", glyph, th, unit), cond, 0),
		plate.X+12, plate.Y+12, tk.TextPrimary)
	p.Text(p.ShapeText(tag, style.Of(style.FontSize(10), style.FontFeatures("tnum")), 0),
		plate.X+12, plate.Y+34, tk.TextTertiary)

	alarm := d.modeNow() == iiotOverheat
	lamp := tk.Success
	if alarm {
		pulse := float32(0.6 + 0.4*math.Sin(float64(now.UnixMilli())/160))
		lamp = tk.Error.Alpha(pulse)
		if !p.Preferences().ReduceMotion {
			p.AnimationFrameRate(30)
		}
	}
	lcx := plate.X + plate.W - 24
	lcy := plate.Y + plate.H/2
	p.Fill(ui.Rect{X: lcx - 9, Y: lcy - 9, W: 18, H: 18}, lamp, 9)
	p.Border(ui.Rect{X: lcx - 9, Y: lcy - 9, W: 18, H: 18}, lamp.Alpha(0.5), 1, 9)
}

// drawIIoTActuator paints the horn and the stop relay: a precise glyph, a
// status lamp, and the state word under it.
func drawIIoTActuator(p *ui.Painter, view vui.NodeView, d *iiotDemo, tk *theme.Tokens, horn bool) {
	body := view.Body
	cx := float32(body.Center().X)
	cy := float32(body.Y) + 38
	alarm := d.modeNow() == iiotOverheat
	col := tk.TextTertiary
	if alarm {
		pulse := float32(0.6 + 0.4*math.Sin(float64(p.Now().UnixMilli())/150))
		col = tk.Error.Alpha(pulse)
		if !p.Preferences().ReduceMotion {
			p.AnimationFrameRate(30)
		}
	}
	if horn {
		// A horn cone with its two sound arcs.
		var cone ui.Path
		cone.MoveTo(cx-20, cy-7)
		cone.LineTo(cx-7, cy-7)
		cone.LineTo(cx+7, cy-17)
		cone.LineTo(cx+7, cy+17)
		cone.LineTo(cx-7, cy+7)
		cone.LineTo(cx-20, cy+7)
		cone.Close()
		p.FillPath(&cone, col)
		for _, rad := range []float32{13, 20} {
			var arc ui.Path
			for i := 0; i <= 12; i++ {
				a := -0.65 + 1.3*float32(i)/12
				ax := cx + 9 + rad*float32(math.Cos(float64(a)))
				ay := cy + rad*float32(math.Sin(float64(a)))
				if i == 0 {
					arc.MoveTo(ax, ay)
				} else {
					arc.LineTo(ax, ay)
				}
			}
			p.StrokePath(&arc, 2, col)
		}
	} else {
		// A contactor: body, three terminals and the open contact.
		box := ui.Rect{X: cx - 22, Y: cy - 15, W: 44, H: 30}
		p.Border(box, col, 2, 3)
		for i := range 3 {
			tx := cx - 13 + float32(i)*13
			p.Fill(ui.Rect{X: tx - 3, Y: cy - 21, W: 6, H: 6}, col, 3)
		}
		p.Line(cx-8, cy+3, cx+8, cy-6, 2, col)
		p.Fill(ui.Rect{X: cx + 6, Y: cy - 8, W: 4, H: 4}, col, 2)
	}
	tag, _ := view.Node.Data["tag"].(string)
	state := "待命"
	colState := tk.TextTertiary
	if alarm {
		state = "动作"
		colState = tk.Error
	}
	// The tag and state are centred under the glyph, so the column reads as
	// one unit on a narrow card.
	size := float32(vui.MetaSize)
	tagShape := p.ShapeText(tag, style.Of(style.FontSize(10), style.FontFeatures("tnum")), 0)
	p.Text(tagShape, cx-tagShape.Width/2, float32(body.Y)+62, tk.TextTertiary)
	stateShape := p.ShapeText(state, style.Of(style.FontSize(size), style.FontWeight(style.Weight(vui.FontWeightSemibold))), 0)
	p.Text(stateShape, cx-stateShape.Width/2, float32(body.Y)+78, colState)
}

// ---------------------------------------------------------------------------
// Chrome. The decorator runs after the body, so it paints the header the sample
// wants, the port type shapes, the refused-link flash and the focus fade.

func decorateIIoTNode(p *ui.Painter, view vui.NodeView, d *iiotDemo, tk *theme.Tokens) {
	now := p.Now()
	header := ui.Rect{X: float32(view.Header.X), Y: float32(view.Header.Y), W: float32(view.Header.W), H: float32(view.Header.H)}
	full := ui.Rect{X: float32(view.Rect.X), Y: float32(view.Rect.Y), W: float32(view.Rect.W), H: float32(view.Rect.H)}

	if view.Node.Type == iiotMathType {
		// The compact logic node is a bare capsule: no header, no shadow, a
		// translucent pill with its glyph centered.
		radius := float32(view.Rect.H) / 2
		p.Fill(full, tk.SurfaceRaised.Alpha(0.75), radius)
		p.Border(full, tk.Border, 1, radius)
		glyph, _ := view.Node.Data["glyph"].(string)
		if glyph == "" {
			glyph = "AVG"
		}
		g := style.Of(style.FontSize(14), style.FontWeight(style.Weight(vui.FontWeightSemibold)))
		l := p.ShapeText(glyph, g, 0)
		p.Text(l, full.X+full.W/2-l.Width/2, full.Y+full.H/2-7, tk.TextSecondary)
	} else {
		// One quiet header for every card: a family bar, the name, and a
		// status lamp at the far end.
		p.Fill(header, tk.SurfaceRaised, 0)
		p.Line(header.X, header.Y+header.H-0.5, header.X+header.W, header.Y+header.H-0.5, 1, tk.BorderHairline)
		p.Fill(ui.Rect{X: header.X, Y: header.Y, W: 3, H: header.H}, iiotFamilyColor(view.Node.Type), 1.5)
		name := style.Of(style.FontSize(12), style.FontWeight(style.Weight(vui.FontWeightSemibold)))
		p.Text(p.ShapeText(iiotName(view.Node), name, 0), header.X+12, header.Y+header.H/2-7, tk.TextPrimary)

		// The trailing corner of the header carries the node's live reading
		// (a gateway's rate and latency, a mux's channel count, an interlock's
		// condition) followed by the status lamp.
		meta := style.Of(style.FontSize(10), style.FontFeatures("tnum"))
		lamp, _ := d.statusLamp(view, tk)
		lampX := header.X + header.W - 14
		if strip := iiotHeaderMeta(d, view); strip != "" {
			l := p.ShapeText(strip, meta, 0)
			p.Text(l, lampX-10-l.Width, header.Y+header.H/2-5, tk.TextTertiary)
		}
		p.Fill(ui.Rect{X: lampX - 3, Y: header.Y + header.H/2 - 3, W: 6, H: 6}, lamp, 3)
	}

	// A port wears its data type: a circle for analog, a square for a switch,
	// a hexagon for the bus.
	ring := float32(5.5)
	for _, pv := range view.Ports {
		if pv.Port == nil {
			continue
		}
		cx, cy := float32(pv.Center.X), float32(pv.Center.Y)
		col := pv.Color
		switch pv.Port.DataType {
		case iiotBool:
			p.Fill(ui.Rect{X: cx - ring, Y: cy - ring, W: ring * 2, H: ring * 2}, col, 1.5)
		case iiotBus:
			var hex ui.Path
			for i := range 6 {
				a := float64(i)*math.Pi/3 + math.Pi/6
				hx := cx + ring*float32(math.Cos(a))
				hy := cy + ring*float32(math.Sin(a))
				if i == 0 {
					hex.MoveTo(hx, hy)
				} else {
					hex.LineTo(hx, hy)
				}
			}
			hex.Close()
			p.FillPath(&hex, col)
		default:
			p.Fill(ui.Rect{X: cx - ring, Y: cy - ring, W: ring * 2, H: ring * 2}, col, ring)
		}
	}

	// The refused link: a red x over the target port, shaking as it fades.
	if d.rejectPort != 0 {
		age := now.Sub(d.rejectAt)
		if age >= 0 && age < 450*time.Millisecond {
			for _, pv := range view.Ports {
				if pv.Port == nil || pv.Port.ID != d.rejectPort {
					continue
				}
				k := float32(age) / float32(450*time.Millisecond)
				shake := float32(math.Sin(float64(k)*42)) * 4 * (1 - k)
				cx, cy := float32(pv.Center.X)+shake, float32(pv.Center.Y)-12
				p.Fill(ui.Rect{X: cx - 8, Y: cy - 8, W: 16, H: 16}, tk.Error.Alpha(1-k*0.5), 8)
				p.Line(cx-3.5, cy-3.5, cx+3.5, cy+3.5, 1.6, tk.ErrorOnFill)
				p.Line(cx+3.5, cy-3.5, cx-3.5, cy+3.5, 1.6, tk.ErrorOnFill)
				if !p.Preferences().ReduceMotion {
					p.AnimationFrameRate(30)
				}
			}
		}
	}

	// The focus fade veils every node off the hovered chain.
	dim := d.nodeDim(now, view.Node.ID)
	if dim < 1 {
		p.Fill(full, tk.Canvas.Alpha(1-dim), 8)
		if !p.Preferences().ReduceMotion {
			p.AnimationFrameRate(60)
		}
	}
}

// iiotFamilyColor is the thin bar at the header's leading edge: the stage the
// node belongs to, in a muted tone.
func iiotFamilyColor(t graph.NodeTypeID) style.Color {
	switch t {
	case iiotGatewayType:
		return style.Hex("#4E7A67")
	case iiotWaveformType, iiotPIDType, iiotMathType:
		return style.Hex("#54687E")
	default:
		return style.Hex("#7A5656")
	}
}

// statusLamp is the header's health light: the interlock family turns red with
// the alarm, the scope turns amber while paused, the rest stay green.
func (d *iiotDemo) statusLamp(view vui.NodeView, tk *theme.Tokens) (style.Color, string) {
	alarm := d.modeNow() == iiotOverheat
	switch view.Node.Type {
	case iiotThresholdType, iiotAlarmType, iiotRelayType:
		if alarm {
			return tk.Error, "alarm"
		}
		return tk.Success, "ok"
	case iiotWaveformType:
		if d.paused.Peek() {
			return tk.Warning, "paused"
		}
		return tk.Success, "live"
	}
	return tk.Success, "ok"
}

// iiotHeaderMeta is the quiet reading at the header's trailing edge.
func iiotHeaderMeta(d *iiotDemo, view vui.NodeView) string {
	switch view.Node.Type {
	case iiotGatewayType:
		rate, _ := view.Node.Data["rate"].(string)
		lat, _ := view.Node.Data["latency"].(string)
		return rate + " · " + lat
	case iiotMuxType:
		return fmt.Sprintf("×%d", d.muxChannels)
	case iiotWaveformType:
		if d.paused.Peek() {
			return "PAUSE"
		}
		return "LIVE"
	case iiotThresholdType:
		th, _ := view.Node.Data["threshold"].(float64)
		unit, _ := view.Node.Data["unit"].(string)
		return fmt.Sprintf("%.0f %s", th, unit)
	case iiotAlarmType:
		return "220 V"
	case iiotRelayType:
		return "NC"
	}
	return ""
}

// ---------------------------------------------------------------------------
// Real controls inside the nodes. They are editor widgets, so a press on one
// belongs to the control and never starts a node or canvas drag.

func (d *iiotDemo) pidWidgets(view vui.NodeView) []vui.NodeWidget {
	if view.Node.Type != iiotPIDType {
		return nil
	}
	// Widget rects are body-local world units; the port rows the editor paints
	// take the first rows. Each knob owns its caption and reading, so a drag
	// repaints just that control. The second row ends inside the painted plate
	// rather than hanging past the node's foot.
	top := float64(len(view.Type.Inputs))*20 + 18
	return []vui.NodeWidget{
		{Key: "p", Rect: graph.Rect{X: 24, Y: top, W: 56, H: 86},
			Build: func(vui.NodeWidgetView) ui.Element { return d.knob("P", d.pidP, 0, 5) }},
		{Key: "i", Rect: graph.Rect{X: 102, Y: top, W: 56, H: 86},
			Build: func(vui.NodeWidgetView) ui.Element { return d.knob("I", d.pidI, 0, 5) }},
		{Key: "d", Rect: graph.Rect{X: 180, Y: top, W: 56, H: 86},
			Build: func(vui.NodeWidgetView) ui.Element { return d.knob("D", d.pidD, 0, 5) }},
		{Key: "fader", Rect: graph.Rect{X: 24, Y: top + 98, W: 52, H: 112},
			Build: func(vui.NodeWidgetView) ui.Element { return d.faderControl(d.fader, 0, 1) }},
		{Key: "gauge", Rect: graph.Rect{X: 92, Y: top + 98, W: 218, H: 112},
			Build: func(vui.NodeWidgetView) ui.Element {
				el := d.gauge(d.pidOut)
				ui.Effect(func() {
					d.pidP.Get()
					d.fader.Get()
					el.Repaint()
				})
				return el
			}},
	}
}

// pidOut is the loop output the gauge shows: the proportional term scaled by
// the manual fader.
func (d *iiotDemo) pidOut() float64 {
	return float64(clampf32(float32(d.pidP.Peek()*14+d.fader.Peek()*30), 0, 100))
}

func (d *iiotDemo) scopeWidgets(view vui.NodeView) []vui.NodeWidget {
	if view.Node.Type != iiotWaveformType {
		return nil
	}
	body := view.Body
	// The transport row sits in its own band between the channel rows and the
	// screen. Its height is the segmented control's, so the row cannot spill
	// over the painted trace; its right edge lines up with the screen's.
	return []vui.NodeWidget{
		{Key: "controls", Rect: graph.Rect{X: body.W - 16 - 176, Y: 46, W: 176, H: 32},
			Build: func(vui.NodeWidgetView) ui.Element { return d.scopeControls() }},
	}
}

func (d *iiotDemo) muxWidgets(view vui.NodeView) []vui.NodeWidget {
	if view.Node.Type != iiotMuxType {
		return nil
	}
	body := view.Body
	return []vui.NodeWidget{
		{Key: "add", Rect: graph.Rect{X: 14, Y: body.H - 40, W: body.W - 28, H: 26},
			Build: func(vui.NodeWidgetView) ui.Element { return d.addChannelButton(view.Node.ID) }},
	}
}

// addChannelButton grows the mux by one input, a port and a row of height.
func (d *iiotDemo) addChannelButton(id graph.NodeID) ui.Element {
	b := vui.SecondaryButton("+ 添加通道")
	b.Style(style.Width(style.Fill), style.Height(26))
	b.OnClick(func() {
		n := d.g.Node(id)
		if n == nil || d.muxChannels >= 8 {
			return
		}
		d.muxChannels++
		if _, err := d.g.AddPort(id, graph.PortSpec{
			Key: fmt.Sprintf("in%d", d.muxChannels), Name: string(rune(0x200b)),
			DataType: iiotFloat, Direction: graph.In,
		}); err != nil {
			d.muxChannels--
			return
		}
		size := n.Size
		size.H += 20
		d.g.SetNodeSize(id, size)
		d.st.RefreshGeometry()
	})
	return b
}

func (d *iiotDemo) scopeControls() ui.Element {
	row := ui.Row().Style(style.Gap(6), style.Align(style.Center), style.Justify(style.End))
	row.Children(func() {
		ui.Dynamic(func() {
			if d.paused.Get() {
				vui.SecondaryButton("继续").OnClick(func() { d.paused.Set(false) })
			} else {
				vui.SecondaryButton("暂停").OnClick(func() { d.paused.Set(true) })
			}
		})
		vui.Segmented(d.window, []string{"1s", "5s"}).Label("时间窗")
	})
	return row
}

// knob is a draggable rotary dial with a wheel micro-adjust and a value bubble
// while hovered. The caption and reading under it are painted by the node.
func (d *iiotDemo) knob(caption string, value *ui.Signal[float64], lo, hi float64) ui.Element {
	var dragging, hovered bool
	var startY, startVal float64
	const size = 56
	box := ui.Box().Style(style.Width(size), style.Height(86), style.Cursor(style.CursorPointer))
	box.OnHover(func(in bool) {
		hovered = in
		box.Repaint()
	})
	box.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				return
			}
			dragging = true
			startY, startVal = float64(ev.Y), value.Peek()
		case ui.PointerMove:
			if !dragging {
				return
			}
			v := startVal + (startY-float64(ev.Y))/size*(hi-lo)
			value.Set(math.Max(lo, math.Min(hi, v)))
		case ui.PointerRelease, ui.PointerCancel:
			dragging = false
		}
	})
	box.OnScroll(func(ev ui.ScrollEvent) bool {
		value.Set(math.Max(lo, math.Min(hi, value.Peek()-float64(ev.DY)/240*(hi-lo))))
		return true
	})
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		tk := theme.OfPainter(p)
		const a0, a1 = 2.356, 7.069
		cx, cy, rad := r.X+r.W/2, r.Y+34, r.W/2-7
		frac := clampf32(float32((value.Peek()-lo)/(hi-lo)), 0, 1)
		a := a0 + (a1-a0)*frac

		// Tick marks every quarter of the sweep, drawn outside the track.
		for i := range 5 {
			t := a0 + (a1-a0)*float32(i)/4
			r0, r1 := rad+3, rad+6
			strokeLine(p, cx+r0*float32(math.Cos(float64(t))), cy+r0*float32(math.Sin(float64(t))),
				cx+r1*float32(math.Cos(float64(t))), cy+r1*float32(math.Sin(float64(t))), 1, tk.BorderStrong)
		}
		p.StrokePath(pathPtr(arcPath(cx, cy, rad, a0, a1)), 3, tk.Border)
		p.StrokePath(pathPtr(arcPath(cx, cy, rad, a0, a)), 3, tk.Accent)
		// The needle and its hub read the value directly.
		strokeLine(p, cx, cy, cx+rad*0.74*float32(math.Cos(float64(a))), cy+rad*0.74*float32(math.Sin(float64(a))), 2, tk.TextPrimary)
		p.Fill(ui.Rect{X: cx - 2.5, Y: cy - 2.5, W: 5, H: 5}, tk.TextSecondary, 2.5)

		// Caption above, reading below, both centred on the dial inside the
		// same widget, so a drag repaints the whole unit.
		meta := style.Of(style.FontSize(10))
		read := style.Of(style.FontSize(10), style.FontFeatures("tnum"))
		c := p.ShapeText(caption, meta, 0)
		p.Text(c, cx-c.Width/2, r.Y-1, tk.TextTertiary)
		l := p.ShapeText(fmt.Sprintf("%.2f", value.Peek()), read, 0)
		p.Text(l, cx-l.Width/2, r.Y+r.H-12, tk.TextSecondary)
		if hovered || dragging {
			label := fmt.Sprintf("%.2f", value.Peek())
			ll := p.ShapeText(label, read, 0)
			pill := ui.Rect{X: cx - ll.Width/2 - 7, Y: r.Y - 22, W: ll.Width + 14, H: 17}
			p.Fill(pill, tk.SurfaceRaised.Alpha(0.97), 8)
			p.Border(pill, tk.Border, 1, 8)
			p.Text(ll, pill.X+7, pill.Y+4, tk.TextPrimary)
		}
	})
	ui.Effect(func() {
		value.Get()
		box.Repaint()
	})
	return box
}

// faderControl is a vertical track with ticks; the handle follows a press.
func (d *iiotDemo) faderControl(value *ui.Signal[float64], lo, hi float64) ui.Element {
	var dragging bool
	const h = 104
	set := func(y float32) {
		frac := 1 - float64(y)/h
		value.Set(math.Max(lo, math.Min(hi, lo+frac*(hi-lo))))
	}
	box := ui.Box().Style(style.Width(48), style.Height(h), style.Cursor(style.CursorPointer))
	box.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				dragging = true
				set(ev.Y)
			}
		case ui.PointerMove:
			if dragging {
				set(ev.Y)
			}
		case ui.PointerRelease, ui.PointerCancel:
			dragging = false
		}
	})
	box.OnScroll(func(ev ui.ScrollEvent) bool {
		value.Set(math.Max(lo, math.Min(hi, value.Peek()-float64(ev.DY)/400*(hi-lo))))
		return true
	})
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		tk := theme.OfPainter(p)
		meta := style.Of(style.FontSize(10))
		read := style.Of(style.FontSize(10), style.FontFeatures("tnum"))
		p.Text(p.ShapeText("手动", meta, 0), r.X, r.Y-1, tk.TextTertiary)
		l := p.ShapeText(fmt.Sprintf("%.0f%%", clampf32(float32((value.Peek()-lo)/(hi-lo)), 0, 1)*100), read, 0)
		p.Text(l, r.X+r.W-l.Width, r.Y-1, tk.TextSecondary)
		trackX, trackW := r.X+r.W/2-2, float32(4)
		track := ui.Rect{X: trackX, Y: r.Y + 22, W: trackW, H: r.H - 34}
		p.Fill(track, tk.Border, 2)
		// Five ticks left of the track, the way a panel scales it.
		for i := range 5 {
			y := track.Y + track.H*float32(i)/4
			p.Line(track.X-8, y, track.X-3, y, 1, tk.BorderStrong)
		}
		frac := clampf32(float32((value.Peek()-lo)/(hi-lo)), 0, 1)
		handleY := track.Y + track.H*(1-frac)
		p.Fill(ui.Rect{X: track.X, Y: handleY, W: track.W, H: track.H * frac}, tk.Accent, 2)
		handle := ui.Rect{X: r.X + 6, Y: handleY - 7, W: r.W - 12, H: 14}
		p.Fill(handle, tk.SurfaceRaised, 4)
		p.Border(handle, tk.BorderStrong, 1, 4)
		p.Line(handle.X+4, handleY, handle.X+handle.W-4, handleY, 1.5, tk.TextTertiary)
	})
	ui.Effect(func() {
		value.Get()
		box.Repaint()
	})
	return box
}

// gauge is a half-ring meter with ticks and a needle.
func (d *iiotDemo) gauge(read func() float64) ui.Element {
	return ui.Box().Style(style.Width(218), style.Height(104)).
		Draw(func(p *ui.Painter, r ui.Rect) {
			tk := theme.OfPainter(p)
			const a0, a1 = 3.1416, 6.2832
			cx, cy := r.X+r.W/2, r.Y+r.H-16
			rad := minf32(r.W/2-16, r.H-36)
			frac := clampf32(float32(read())/100, 0, 1)
			col := tk.Success
			if frac > 0.8 {
				col = tk.Error
			} else if frac > 0.6 {
				col = tk.Warning
			}
			// Major ticks every quarter, minor every tenth, outside the track.
			for i := 0; i <= 10; i++ {
				a := a0 + (a1-a0)*float32(i)/10
				len := float32(3)
				c := tk.BorderStrong
				if i%5 == 0 {
					len, c = 6, tk.TextTertiary
				}
				r0, r1 := rad+3, rad+3+len
				strokeLine(p, cx+r0*float32(math.Cos(float64(a))), cy+r0*float32(math.Sin(float64(a))),
					cx+r1*float32(math.Cos(float64(a))), cy+r1*float32(math.Sin(float64(a))), 1, c)
			}
			track := arcPath(cx, cy, rad, a0, a1)
			p.StrokePath(&track, 4, tk.Border)
			fill := arcPath(cx, cy, rad, a0, a0+(a1-a0)*frac)
			p.StrokePath(&fill, 4, col)
			a := a0 + (a1-a0)*frac
			strokeLine(p, cx, cy, cx+rad*0.7*float32(math.Cos(float64(a))), cy+rad*0.7*float32(math.Sin(float64(a))), 2, tk.TextPrimary)
			p.Fill(ui.Rect{X: cx - 2.5, Y: cy - 2.5, W: 5, H: 5}, tk.TextSecondary, 2.5)
			// The caption sits above the arc, its reading at the right end of
			// the same line, so the dial itself stays uncluttered.
			meta := style.Of(style.FontSize(10))
			p.Text(p.ShapeText("回路输出", meta, 0), r.X, r.Y-1, tk.TextTertiary)
			readSt := style.Of(style.FontSize(10), style.FontFeatures("tnum"))
			l := p.ShapeText(fmt.Sprintf("%.0f%%", read()), readSt, 0)
			p.Text(l, r.X+r.W-l.Width, r.Y-1, tk.TextSecondary)
		})
}

// drawIIoTPIDFrame paints the panel around the real controls: a quiet plate
// behind the knobs, and a caption under the fader and the gauge. The controls
// themselves are widgets, so a press on one never starts a node drag.
func drawIIoTPIDFrame(p *ui.Painter, view vui.NodeView, tk *theme.Tokens) {
	body := view.Body
	x, y := float32(body.X), float32(body.Y)
	top := float32(len(portRows(view, graph.In))) * 20
	plate := ui.Rect{X: x + 12, Y: y + top + 12, W: float32(body.W) - 24, H: float32(body.H) - top - 26}
	p.Fill(plate, tk.Surface, theme.RadiusMD)
	p.Border(plate, tk.Border, 1, theme.RadiusMD)
}

func pathPtr(q ui.Path) *ui.Path { return &q }

// strokeLine strokes one segment; Painter.Line only draws axis-aligned bars.
func strokeLine(p *ui.Painter, x0, y0, x1, y1, width float32, c style.Color) {
	var q ui.Path
	q.MoveTo(x0, y0)
	q.LineTo(x1, y1)
	p.StrokePath(&q, width, c)
}

func minf32(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

func arcPath(cx, cy, rad, a0, a1 float32) ui.Path {
	var q ui.Path
	const steps = 36
	for i := 0; i <= steps; i++ {
		a := a0 + (a1-a0)*float32(i)/steps
		x := cx + rad*float32(math.Cos(float64(a)))
		y := cy + rad*float32(math.Sin(float64(a)))
		if i == 0 {
			q.MoveTo(x, y)
		} else {
			q.LineTo(x, y)
		}
	}
	return q
}

// ---------------------------------------------------------------------------
// Wires: type color, focus fade, the three scenarios, and two routings.

func drawIIoTEdge(p *ui.Painter, view vui.EdgeView, d *iiotDemo, tk *theme.Tokens) {
	now := p.Now()
	zoom := float32(view.Zoom)
	col := view.Color
	width := iiotWireW
	if view.From != nil && view.From.DataType == iiotBus {
		width = iiotBusW
	}
	mode := d.modeNow()
	if mode == iiotDisconnect && view.FromNode != nil && view.FromNode.Type == iiotGatewayType {
		// A cut wire keeps its route, greys out and breaks into dashes.
		path := buildIIoTPath(view)
		path.Dash(-float32(now.UnixMilli()%900)/40/zoom, 7/zoom, 6/zoom)
		p.StrokePath(&path, width/zoom, tk.TextTertiary.Alpha(0.5))
		drawIIoTBrokenMark(p, view, tk)
		return
	}
	if mode == iiotOverheat {
		pulse := float32(0.6 + 0.4*math.Sin(float64(now.UnixMilli())/160))
		col = tk.Error.Alpha(pulse)
		if !p.Preferences().ReduceMotion {
			p.AnimationFrameRate(30)
		}
	}
	if view.Selected || view.Hovered {
		col = tk.Accent
		width += 0.6
	}
	if d.routeMode.Peek() == 1 {
		drawIIoTOrtho(p, view, d, col, width/zoom)
	} else {
		path := buildIIoTPath(view)
		p.StrokePath(&path, width/zoom, col)
	}
	dim := d.edgeDim(now, view)
	if dim < 1 {
		path := buildIIoTPath(view)
		p.StrokePath(&path, width/zoom, tk.Canvas.Alpha(1-dim))
		if !p.Preferences().ReduceMotion {
			p.AnimationFrameRate(60)
		}
	}
	// Values ride only the key wires, plus any wire under the pointer or in
	// the selection; a reading on every cord would read as noise.
	if d.keyEdge(view.Edge.ID) || view.Selected || view.Hovered {
		d.edgeLabel(p, view, tk)
	}
}

// keyEdge names the wires whose readings matter at a glance: the loop output
// into the two interlocks, and the bus that feeds the compute zone.
func (d *iiotDemo) keyEdge(id graph.EdgeID) bool {
	e := d.g.Edge(id)
	if e == nil {
		return false
	}
	from, to := d.g.Port(e.From), d.g.Port(e.To)
	if from == nil || to == nil {
		return false
	}
	if from.DataType == iiotBus {
		return true
	}
	tn := d.g.Node(to.Node)
	return tn != nil && tn.Type == iiotThresholdType
}

// edgeLabel draws the live value pill at the route's midpoint.
func (d *iiotDemo) edgeLabel(p *ui.Painter, view vui.EdgeView, tk *theme.Tokens) {
	if view.Path == nil {
		return
	}
	text := ""
	switch {
	case view.From != nil && view.From.DataType == iiotBus:
		text = fmt.Sprintf("BUS ×%d", d.muxChannels)
	case view.From != nil && view.From.DataType == iiotBool:
		text = "OK"
		if d.modeNow() == iiotOverheat {
			text = "TRIP"
		}
	default:
		text = fmt.Sprintf("%.1f", d.rowValue(float64(view.Edge.ID)*0.7, p.Now(), d.modeNow()))
	}
	pos := view.Path.At(0.5)
	st := style.Of(style.FontSize(10), style.FontFeatures("tnum"))
	l := p.ShapeText(text, st, 0)
	pill := ui.Rect{X: float32(pos.X) - l.Width/2 - 7, Y: float32(pos.Y) - 9, W: l.Width + 14, H: 18}
	p.Fill(pill, tk.SurfaceRaised.Alpha(0.94), 9)
	p.Border(pill, tk.Border, 1, 9)
	p.Text(l, pill.X+7, pill.Y+4, tk.TextSecondary)
}

// drawIIoTBrokenMark paints the break on a cut wire: a grey badge with a
// slash, offset from the value pill.
func drawIIoTBrokenMark(p *ui.Painter, view vui.EdgeView, tk *theme.Tokens) {
	if view.Path == nil {
		return
	}
	pos := view.Path.At(0.28)
	cx, cy := float32(pos.X), float32(pos.Y)
	p.Fill(ui.Rect{X: cx - 8, Y: cy - 8, W: 16, H: 16}, tk.SurfaceRaised, 8)
	p.Border(ui.Rect{X: cx - 8, Y: cy - 8, W: 16, H: 16}, tk.Border, 1, 8)
	p.Line(cx-4, cy-4, cx+4, cy+4, 1.6, tk.TextTertiary)
	p.Line(cx+4, cy-4, cx-4, cy+4, 1.6, tk.TextTertiary)
}

// edgeRoute routes every wire as a rounded orthogonal elbow when the switch
// asks for it; nil keeps the editor's bezier.
func (d *iiotDemo) edgeRoute(view vui.EdgeView) graph.Path {
	if d.routeMode.Peek() != 1 {
		return nil
	}
	pts, ok := d.orthoPoints(view.Edge.ID)
	if !ok {
		return nil
	}
	return pointsPath(pts)
}

// orthoStub is the horizontal run a wire keeps before it turns, so the elbow
// clears the port row it left from. orthoLane separates two wires that would
// otherwise share one vertical corridor, which reads as a single line.
const (
	orthoStub = 30.0
	orthoLane = 8.0
)

// orthoPoints builds the elbow route between an edge's ports: horizontal out
// of the source, one vertical channel between the columns, horizontal into the
// target. The channel is chosen from the free stretches of the gap, so a long
// wire no longer cuts through the nodes between its ends, and wires sharing a
// corridor are nudged apart by their order. A wire with no room between the
// columns detours on a lane clear of both nodes.
func (d *iiotDemo) orthoPoints(id graph.EdgeID) ([]graph.Point, bool) {
	return d.orthoPointsAmong(id, d.nodeBodies())
}

// orthoPointsAmong is orthoPoints with the node bodies already gathered, so a
// painter can route every wire of a frame without collecting them per edge.
func (d *iiotDemo) orthoPointsAmong(id graph.EdgeID, blocks []graph.Rect) ([]graph.Point, bool) {
	e := d.g.Edge(id)
	if e == nil {
		return nil, false
	}
	from, to := d.g.Port(e.From), d.g.Port(e.To)
	if from == nil || to == nil {
		return nil, false
	}
	a, b := d.portPoint(from), d.portPoint(to)
	if math.Abs(a.Y-b.Y) < 1 {
		return []graph.Point{a, b}, true
	}
	if route, ok := d.elbowBetween(e, a, b, blocks); ok {
		return route, true
	}
	return d.detourElbow(a, b, blocks), true
}

// nodeBodies returns the world rects a route must not cross. Group frames and
// notes stay out of it: a wire crossing a zone is expected, one crossing a
// card is not.
func (d *iiotDemo) nodeBodies() []graph.Rect {
	nodes := d.g.SortedNodes()
	blocks := make([]graph.Rect, 0, len(nodes))
	for _, n := range nodes {
		if n.Size.W > 0 && n.Size.H > 0 {
			blocks = append(blocks, graph.Rect{X: n.Position.X, Y: n.Position.Y, W: n.Size.W, H: n.Size.H})
		}
	}
	return blocks
}

// elbowBetween routes a wire that has room to turn between its columns. It
// walks the free stretches of the gap and keeps the channel whose route misses
// every node body, preferring the shortest. A gap narrower than two stubs
// takes one channel in its middle; a wire aimed backwards gets no route here.
func (d *iiotDemo) elbowBetween(e *graph.Edge, a, b graph.Point, blocks []graph.Rect) ([]graph.Point, bool) {
	gap := b.X - a.X
	if gap <= 1 {
		return nil, false
	}
	if gap < 2*orthoStub {
		x := a.X + gap/2
		route := []graph.Point{a, graph.Pt(x, a.Y), graph.Pt(x, b.Y), b}
		if routeHits(route, blocks) == 0 {
			return cleanRoute(route), true
		}
		return nil, false
	}
	shift := d.laneShift(e, a.X, b.X)
	y0, y1 := math.Min(a.Y, b.Y), math.Max(a.Y, b.Y)
	var best []graph.Point
	bestScore := math.MaxFloat64
	for _, span := range freeCourses(a.X+orthoStub, b.X-orthoStub, y0, y1, blocks, true) {
		x := (span[0]+span[1])/2 + shift
		x = math.Min(math.Max(x, span[0]+2), span[1]-2)
		route := []graph.Point{a, graph.Pt(x, a.Y), graph.Pt(x, b.Y), b}
		score := float64(routeHits(route, blocks))*1e6 + routeLength(route)
		if score < bestScore {
			best, bestScore = route, score
		}
	}
	if best == nil || routeHits(best, blocks) > 0 {
		return nil, false
	}
	return cleanRoute(best), true
}

// detourElbow routes a wire that cannot turn between its columns: it leaves on
// a stub, crosses above or below both nodes on a clear lane, and comes back in
// on the target's stub. The middle lane is the free stretch closest to the
// wire's own row span, so the detour hugs the two nodes instead of wandering.
func (d *iiotDemo) detourElbow(a, b graph.Point, blocks []graph.Rect) []graph.Point {
	x0, x1 := a.X+orthoStub, b.X-orthoStub
	if x1 < x0 {
		x0, x1 = x1, x0
	}
	y0, y1 := math.Min(a.Y, b.Y), math.Max(a.Y, b.Y)
	var best []graph.Point
	bestScore := math.MaxFloat64
	for _, span := range freeCourses(y0-orthoStub*4, y1+orthoStub*4, x0, x1, blocks, false) {
		y := (span[0] + span[1]) / 2
		if y > y0 && y < y1 {
			continue
		}
		route := []graph.Point{a, graph.Pt(a.X+orthoStub, a.Y), graph.Pt(a.X+orthoStub, y),
			graph.Pt(b.X-orthoStub, y), graph.Pt(b.X-orthoStub, b.Y), b}
		score := float64(routeHits(route, blocks))*1e6 + routeLength(route)
		if score < bestScore {
			best, bestScore = route, score
		}
	}
	if best == nil {
		mid := (a.Y + b.Y) / 2
		best = []graph.Point{a, graph.Pt(a.X+orthoStub, a.Y), graph.Pt(a.X+orthoStub, mid),
			graph.Pt(b.X-orthoStub, mid), graph.Pt(b.X-orthoStub, b.Y), b}
	}
	return cleanRoute(best)
}

// laneShift keeps two wires that leave and arrive on the same columns from
// sharing one vertical line: each takes a lane by its order among them. The
// order follows the edges' own IDs, so the lanes do not swap while a node is
// dragged.
func (d *iiotDemo) laneShift(e *graph.Edge, ax, bx float64) float64 {
	rank, total := 0, 0
	for _, other := range d.g.SortedEdges() {
		of, ot := d.g.Port(other.From), d.g.Port(other.To)
		if of == nil || ot == nil {
			continue
		}
		oa, ob := d.portPoint(of), d.portPoint(ot)
		if math.Abs(oa.X-ax) > 1 || math.Abs(ob.X-bx) > 1 {
			continue
		}
		total++
		if other.ID < e.ID {
			rank++
		}
	}
	return (float64(rank) - float64(total-1)/2) * orthoLane
}

// freeCourses splits [lo, hi] into the stretches a run can use without
// crossing a node body. vertical picks the axis: a vertical run is blocked by
// a body's X extent, a horizontal one by its Y extent; the other axis limits
// which bodies count, so a run beside a card does not see that card.
func freeCourses(lo, hi, cross0, cross1 float64, blocks []graph.Rect, vertical bool) [][2]float64 {
	type span struct{ lo, hi float64 }
	var taken []span
	for _, r := range blocks {
		var a0, a1, c0, c1 float64
		if vertical {
			a0, a1, c0, c1 = r.X, r.Right(), r.Y, r.Bottom()
		} else {
			a0, a1, c0, c1 = r.Y, r.Bottom(), r.X, r.Right()
		}
		if c1 < cross0 || c0 > cross1 || a1 <= lo || a0 >= hi {
			continue
		}
		taken = append(taken, span{math.Max(a0, lo), math.Min(a1, hi)})
	}
	slices.SortFunc(taken, func(p, q span) int {
		switch {
		case p.lo < q.lo:
			return -1
		case p.lo > q.lo:
			return 1
		}
		return 0
	})
	var free [][2]float64
	at := lo
	for _, s := range taken {
		if s.lo > at {
			free = append(free, [2]float64{at, s.lo})
		}
		at = math.Max(at, s.hi)
	}
	if at < hi {
		free = append(free, [2]float64{at, hi})
	}
	return free
}

// routeHits counts the node bodies a route crosses. Segments are axis-aligned,
// so a body blocks one when the segment's fixed coordinate falls inside it on
// one axis and its span overlaps the other.
func routeHits(pts []graph.Point, blocks []graph.Rect) int {
	hits := 0
	for i := 0; i+1 < len(pts); i++ {
		p, q := pts[i], pts[i+1]
		for _, r := range blocks {
			if p.Y == q.Y {
				if p.Y > r.Y+1 && p.Y < r.Bottom()-1 &&
					math.Max(p.X, q.X) > r.X+1 && math.Min(p.X, q.X) < r.Right()-1 {
					hits++
				}
				continue
			}
			if p.X > r.X+1 && p.X < r.Right()-1 &&
				math.Max(p.Y, q.Y) > r.Y+1 && math.Min(p.Y, q.Y) < r.Bottom()-1 {
				hits++
			}
		}
	}
	return hits
}

// routeLength is the Manhattan length a route travels, the cost a channel
// choice is measured by once it is known to be clear.
func routeLength(pts []graph.Point) float64 {
	total := 0.0
	for i := 0; i+1 < len(pts); i++ {
		total += math.Abs(pts[i+1].X-pts[i].X) + math.Abs(pts[i+1].Y-pts[i].Y)
	}
	return total
}

// cleanRoute drops repeated points and points that merely continue a straight
// run, so a route has one corner per real turn and no zero-length segment for
// the corner rounding to trip over.
func cleanRoute(pts []graph.Point) []graph.Point {
	out := make([]graph.Point, 0, len(pts))
	for _, p := range pts {
		if n := len(out); n > 0 && out[n-1] == p {
			continue
		}
		out = append(out, p)
	}
	kept := out[:0]
	for i, p := range out {
		if i > 0 && i+1 < len(out) {
			prev, next := out[i-1], out[i+1]
			if (p.X == prev.X && p.X == next.X) || (p.Y == prev.Y && p.Y == next.Y) {
				continue
			}
		}
		kept = append(kept, p)
	}
	return kept
}

// portPoint mirrors the editor's port rows: left-edge inputs and right-edge
// outputs, 30 down for the header and 20 per row, half a row in.
func (d *iiotDemo) portPoint(p *graph.Port) graph.Point {
	n := d.g.Node(p.Node)
	if n == nil {
		return graph.Point{}
	}
	y := n.Position.Y + 30 + 10 + float64(p.Index)*20
	if p.Direction == graph.Out {
		return graph.Pt(n.Position.X+n.Size.W, y)
	}
	return graph.Pt(n.Position.X, y)
}

func pointsPath(pts []graph.Point) graph.Path {
	path := make(graph.Path, 0, len(pts)-1)
	for i := 0; i < len(pts)-1; i++ {
		path = append(path, graph.Curve{P0: pts[i], P1: pts[i], P2: pts[i+1], P3: pts[i+1]})
	}
	return path
}

// drawIIoTOrtho paints the elbow with rounded corners and a small arc where an
// elbow crosses another elbow's straight run.
func drawIIoTOrtho(p *ui.Painter, view vui.EdgeView, d *iiotDemo, col style.Color, width float32) {
	blocks := d.nodeBodies()
	pts, ok := d.orthoPointsAmong(view.Edge.ID, blocks)
	if !ok {
		return
	}
	var jumps []graph.Point
	for _, other := range d.g.SortedEdges() {
		if other.ID == view.Edge.ID {
			continue
		}
		op, ok := d.orthoPointsAmong(other.ID, blocks)
		if !ok {
			continue
		}
		for i := 0; i < len(pts)-1; i++ {
			if pts[i].Y != pts[i+1].Y {
				continue
			}
			for j := 0; j < len(op)-1; j++ {
				if op[j].X != op[j+1].X {
					continue
				}
				x := op[j].X
				lo, hi := math.Min(pts[i].X, pts[i+1].X), math.Max(pts[i].X, pts[i+1].X)
				ylo, yhi := math.Min(op[j].Y, op[j+1].Y), math.Max(op[j].Y, op[j+1].Y)
				if x > lo+8 && x < hi-8 && pts[i].Y > ylo+4 && pts[i].Y < yhi-4 {
					jumps = append(jumps, graph.Pt(x, pts[i].Y))
				}
			}
		}
	}
	path := roundedElbowPath(pts, 10, jumps, 5)
	p.StrokePath(&path, width, col)
}

// roundedElbowPath walks an elbow polyline, rounding each corner and arcing
// over every crossing point.
func roundedElbowPath(pts []graph.Point, radius float64, jumps []graph.Point, jump float64) ui.Path {
	var q ui.Path
	if len(pts) < 2 {
		return q
	}
	q.MoveTo(float32(pts[0].X), float32(pts[0].Y))
	cur := pts[0]
	for i := 1; i < len(pts)-1; i++ {
		a, b, n := pts[i-1], pts[i], pts[i+1]
		run := math.Min(math.Min(dist(a, b), dist(b, n))/2, radius)
		if run <= 0.5 {
			lineTo(&q, cur, b, jumps, jump)
			cur = b
			continue
		}
		dirIn := unit(b, a)
		dirOut := unit(b, n)
		c1 := graph.Pt(b.X+dirIn.X*run, b.Y+dirIn.Y*run)
		c2 := graph.Pt(b.X+dirOut.X*run, b.Y+dirOut.Y*run)
		// Stop the straight run at the arc's start: drawing on to the corner
		// and then back to c1 leaves the square corner under the arc, which
		// reads as a beak at every turn.
		lineTo(&q, cur, c1, jumps, jump)
		q.QuadTo(float32(b.X), float32(b.Y), float32(c2.X), float32(c2.Y))
		cur = c2
	}
	lineTo(&q, cur, pts[len(pts)-1], jumps, jump)
	return q
}

func lineTo(q *ui.Path, from, to graph.Point, jumps []graph.Point, jump float64) {
	if from.X == to.X {
		q.LineTo(float32(to.X), float32(to.Y))
		return
	}
	lo, hi := math.Min(from.X, to.X), math.Max(from.X, to.X)
	var on []float64
	for _, j := range jumps {
		if j.Y == from.Y && j.X > lo && j.X < hi {
			on = append(on, j.X)
		}
	}
	slices.Sort(on)
	cur := from.X
	for _, x := range on {
		if x-jump <= cur {
			continue
		}
		q.LineTo(float32(x-jump), float32(from.Y))
		q.QuadTo(float32(x), float32(from.Y)-float32(jump*2), float32(x+jump), float32(from.Y))
		cur = x + jump
	}
	q.LineTo(float32(to.X), float32(to.Y))
}

func dist(a, b graph.Point) float64 { return math.Hypot(a.X-b.X, a.Y-b.Y) }

func unit(from, to graph.Point) graph.Point {
	d := dist(from, to)
	if d == 0 {
		return graph.Point{}
	}
	return graph.Pt((to.X-from.X)/d, (to.Y-from.Y)/d)
}

func buildIIoTPath(view vui.EdgeView) ui.Path {
	var q ui.Path
	for i, seg := range view.Path {
		if i == 0 {
			q.MoveTo(float32(seg.P0.X), float32(seg.P0.Y))
		}
		q.CubeTo(
			float32(seg.P1.X), float32(seg.P1.Y),
			float32(seg.P2.X), float32(seg.P2.Y),
			float32(seg.P3.X), float32(seg.P3.Y),
		)
	}
	return q
}
