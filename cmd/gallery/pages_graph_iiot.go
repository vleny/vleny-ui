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
// horn and a stop relay. The graph and the running values are the sample's;
// the canvas only projects what it is handed. Every visual below is painted by
// the sample: node bodies, ports, wires and the mock telemetry are presentation
// state, never graph state.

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

// The mock console drives three scenarios.
const (
	iiotNormal = iota
	iiotOverheat
	iiotDisconnect
)

// iiotFocus is the chain the pointer rests on: the nodes and wires kept at full
// strength while everything else fades. A zero value focuses nothing.
type iiotFocus struct {
	nodes map[graph.NodeID]bool
	edges map[graph.EdgeID]bool
	at    time.Time
}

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

	// rejectPort and rejectAt carry a refused link's flash: the target port,
	// when it happened, and the pointer's x for the shake.
	rejectPort graph.PortID
	rejectAt   time.Time

	muxChannels int
}

func newIIoTDemo() *iiotDemo {
	r := graph.NewRegistry()
	r.RegisterType(graph.DataType{ID: iiotFloat, Name: "Float"})
	r.RegisterType(graph.DataType{ID: iiotBool, Name: "Boolean"})
	r.RegisterType(graph.DataType{ID: iiotBus, Name: "Bus"})
	// A bus carries any scalar; the float edge feeds the interlock inputs
	// through an explicit conversion so the initial wiring passes the rules.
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
		graph.Sz(160, 30+16*20+44))
	register(graph.NodeType{ID: iiotWaveformType, Name: "示波器",
		Inputs: []graph.PortSpec{port("ch1", iiotFloat, graph.In), port("ch2", iiotFloat, graph.In)}},
		graph.Sz(400, 240))
	register(graph.NodeType{ID: iiotPIDType, Name: "PID 控制器",
		Inputs:  []graph.PortSpec{port("pv", iiotFloat, graph.In)},
		Outputs: []graph.PortSpec{port("out", iiotFloat, graph.Out)}},
		graph.Sz(300, 250))
	register(graph.NodeType{ID: iiotMuxType, Name: "总线合并",
		Inputs: []graph.PortSpec{
			port("in1", iiotFloat, graph.In), port("in2", iiotFloat, graph.In),
			port("in3", iiotFloat, graph.In), port("in4", iiotFloat, graph.In),
		},
		Outputs: []graph.PortSpec{bus("bus")}},
		graph.Sz(190, 150))
	register(graph.NodeType{ID: iiotThresholdType, Name: "阈值联锁",
		Inputs:  []graph.PortSpec{port("value", iiotFloat, graph.In)},
		Outputs: []graph.PortSpec{port("ok", iiotBool, graph.Out), port("trip", iiotBool, graph.Out)}},
		graph.Sz(230, 150))
	register(graph.NodeType{ID: iiotMathType, Name: "逻辑",
		Inputs:  []graph.PortSpec{port("in", iiotFloat, graph.In)},
		Outputs: []graph.PortSpec{port("out", iiotFloat, graph.Out)}},
		graph.Sz(110, 76))
	register(graph.NodeType{ID: iiotAlarmType, Name: "声光报警",
		Inputs: []graph.PortSpec{port("trigger", iiotBool, graph.In)}},
		graph.Sz(180, 120))
	register(graph.NodeType{ID: iiotRelayType, Name: "停机继电器",
		Inputs: []graph.PortSpec{port("trigger", iiotBool, graph.In)}},
		graph.Sz(180, 120))

	g := graph.New()
	g.SetRules(graph.Rules{Acyclic: true})

	add := func(t graph.NodeTypeID, name string, x, y float64, data map[string]any) *graph.Node {
		n := addNode(g, r, t, graph.Pt(x, y))
		// The sample paints its own header, so the editor's title stays empty
		// and the name lives in Data where the painter and the detail line read
		// it. A title the editor drew would stay bright inside a faded node.
		n.Title = ""
		n.Data["name"] = name
		for k, v := range data {
			n.Data[k] = v
		}
		return n
	}

	// The plant is laid out wide on purpose: one zone fills most of the canvas
	// at 1:1, and the other two sit beyond it to be panned to, rather than
	// shrinking a whole factory into one unreadable frame.
	//
	// Zone A — field acquisition.
	gw1 := add(iiotGatewayType, "PLC-01 / 网关", 60, 320, map[string]any{"rate": "100 Hz", "latency": "12 ms"})
	gw2 := add(iiotGatewayType, "PLC-02 / 网关", 60, 840, map[string]any{"rate": "50 Hz", "latency": "18 ms"})
	mux := add(iiotMuxType, "数据总线合并", 400, 620, nil)

	// Zone B — edge compute and control.
	avg1 := add(iiotMathType, "AVG", 780, 380, nil)
	avg2 := add(iiotMathType, "AVG", 780, 940, nil)
	scope := add(iiotWaveformType, "高频波形监视", 960, 240, nil)
	pid := add(iiotPIDType, "PID 调节 / 变频器", 980, 820, nil)

	// Zone C — safety interlock.
	thTemp := add(iiotThresholdType, "过温联锁", 1740, 380, map[string]any{"threshold": 85.0, "unit": "°C", "glyph": ">"})
	thPress := add(iiotThresholdType, "超压联锁", 1740, 860, map[string]any{"threshold": 120.0, "unit": "kPa", "glyph": ">"})
	horn := add(iiotAlarmType, "声光报警器", 2090, 380, nil)
	relay := add(iiotRelayType, "紧急停机继电器", 2090, 860, nil)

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
		graph.Rect{X: 30, Y: 260, W: 640, H: 1030})
	group([]graph.NodeID{avg1.ID, avg2.ID, scope.ID, pid.ID}, "B · 边缘计算与控制", "zoneB",
		graph.Rect{X: 720, Y: 180, W: 710, H: 1110})
	group([]graph.NodeID{thTemp.ID, thPress.ID, horn.ID, relay.ID}, "C · 安全联锁执行", "zoneC",
		graph.Rect{X: 1690, Y: 300, W: 640, H: 760})

	// Open on the field zone at 1:1; Fit frames the whole plant when it is
	// asked for, and the canvas pans to the rest.
	st := vui.NewNodeEditorState()
	st.Selection.AddNode(mux.ID)
	st.View = graph.Viewport{Pan: graph.Pt(10, 250), Zoom: 1}

	return &iiotDemo{
		nodeDemo:    &nodeDemo{g: g, reg: r, st: st, sel: ui.NewSignal(pid.ID)},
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
	widgets := map[graph.NodeTypeID]vui.NodeWidgets{}
	for _, t := range types {
		renderers[t] = body
		decorators[t] = decor
	}
	widgets[iiotPIDType] = d.pidWidgets
	widgets[iiotWaveformType] = d.scopeWidgets
	widgets[iiotMuxType] = d.muxWidgets

	drawNodeCanvas(nodeCanvas{
		demo:     d.nodeDemo,
		label:    "工业物联网边缘监控链路",
		bg:       g.nodeBg,
		editable: true,
		behavior: vui.NodeEditorBehavior{
			ZoomOnWheel:   true,
			RaiseOnSelect: true,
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
			ev.OnConnectRejected = func(from, to graph.PortID, _ graph.ConnectCheck) {
				d.rejectPort = to
				d.rejectAt = time.Now()
				d.st.Invalidate()
			}
		},
		route:      d.edgeRoute,
		runtime:    &d.rt,
		hideTypes:  true,
		renderers:  renderers,
		decorators: decorators,
		widgets:    widgets,
		edge:       wire,
		typeColors: map[graph.DataTypeID]style.Color{
			iiotFloat: style.Hex("#4CAF50"),
			iiotBool:  style.Hex("#2196F3"),
			iiotBus:   style.Hex("#9C27B0"),
		},
		groupColors: map[string]style.Color{
			"zoneA": style.Hex("#3F8A70"),
			"zoneB": style.Hex("#4A6FA5"),
			"zoneC": style.Hex("#A65252"),
		},
		band: func() {
			vui.Lucide("cpu", 16, tk.TextSecondary).Style(style.AlignSelf(style.Center))
			ui.Text("IIoT").Style(style.FontSize(vui.BodySize), style.FontWeight(style.Weight(vui.FontWeightSemibold)), style.TextColor(tk.TextPrimary))
			vui.Badge("边缘计算", vui.BadgeProps{})
			vui.Badge("实时链路", vui.BadgeProps{Tone: vui.ToneSuccess})
		},
		actions: d.actions,
		hint:    d.detail,
	})
}

// actions sits beside the canvas band's zoom buttons: the three mock scenarios
// and the edge-routing switch.
func (d *iiotDemo) actions() {
	ui.Dynamic(func() {
		mode := d.mode.Get()
		ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
			button := func(label string, value int) {
				b := vui.SecondaryButton(label)
				if mode == value {
					b.Disabled(true)
				}
				b.OnClick(func() { d.mode.Set(value) })
			}
			button("巡检", iiotNormal)
			button("过温告警", iiotOverheat)
			button("断线", iiotDisconnect)
		})
	})
	ui.Dynamic(func() {
		vui.Segmented(d.routeMode, []string{"贝塞尔", "正交折线"}).Label("连线走线")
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

// walkFocus collects one node's upstream and downstream chain, both directions,
// so a wire under the pointer lights every hop that feeds or follows it.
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

// dimAt resolves how strongly a node or wire keeps its ink: 1 while nothing is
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
	on := d.focus.edges[view.Edge.ID]
	return d.dimAt(now, on)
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
	// The pause stops at a whole half second of the sample clock, so the trace
	// holds still instead of jumping to the moment the button let go.
	ms := now.UnixMilli()
	return time.UnixMilli(ms - ms%500)
}

func (d *iiotDemo) modeNow() int { return d.mode.Peek() }

// detail names the selected node and otherwise explains the gestures.
func (d *iiotDemo) detail() string {
	n := d.g.Node(d.sel.Get())
	if n == nil {
		return "拖动空白处平移画布，滚轮缩放；悬停节点或连线让上下游链路聚焦；右侧可切换连线走线与三种模拟场景。"
	}
	name, _ := n.Data["name"].(string)
	switch n.Type {
	case iiotPIDType:
		return fmt.Sprintf("%s · P %.2f · I %.2f · D %.2f · 旋钮可拖动，滚轮微调", name, d.pidP.Peek(), d.pidI.Peek(), d.pidD.Peek())
	case iiotThresholdType:
		th, _ := n.Data["threshold"].(float64)
		return fmt.Sprintf("%s · 条件 %v %.0f", name, n.Data["glyph"], th)
	case iiotMuxType:
		return fmt.Sprintf("%s · %d 路输入合并为一条总线", name, d.muxChannels)
	}
	return name + " · 拖动标题移动节点，拖动端口连线，按类型校验拒绝错接。"
}

// ---------------------------------------------------------------------------
// Node bodies

func drawIIoTBody(p *ui.Painter, view vui.NodeView, d *iiotDemo, tk *theme.Tokens) {
	if view.Body.W <= 0 || view.Body.H <= 0 {
		return
	}
	switch view.Node.Type {
	case iiotGatewayType:
		drawIIoTGateway(p, view, tk)
	case iiotWaveformType:
		drawIIoTScope(p, view, d)
	case iiotThresholdType:
		drawIIoTThreshold(p, view, d, tk)
	case iiotAlarmType:
		drawIIoTActuator(p, view, d, tk, true)
	case iiotRelayType:
		drawIIoTActuator(p, view, d, tk, false)
	case iiotPIDType:
		drawIIoTPIDCaption(p, view, tk)
	}
}

// iiotName reads the name the sample keeps in Data.
func iiotName(n *graph.Node) string {
	name, _ := n.Data["name"].(string)
	return name
}

// drawIIoTGateway prints the sampling rate and the latency, whose last digit
// jitters, plus a breathing LED beside every output port.
func drawIIoTGateway(p *ui.Painter, view vui.NodeView, tk *theme.Tokens) {
	body := view.Body
	x, y := float32(body.X), float32(body.Y)
	now := p.Now()
	rate, _ := view.Node.Data["rate"].(string)
	latency, _ := view.Node.Data["latency"].(string)
	size := float32(vui.MetaSize)
	label := style.Of(style.FontSize(size), style.FontFeatures("tnum"))
	p.Text(p.ShapeText(rate, label, 0), x+10, y+8, tk.TextSecondary)
	jitter := int(now.UnixMilli()/250) % 4
	p.Text(p.ShapeText(fmt.Sprintf("%s +%d", latency, jitter), label, 0),
		x+float32(body.W)-74, y+8, tk.TextTertiary)

	// Three-pixel status lamps: every port row carries one, breathing at its
	// own phase so the bank reads as live without strobing in unison.
	for _, pv := range view.Ports {
		if pv.Port.Direction != graph.Out {
			continue
		}
		cx, cy := float32(pv.Center.X)-9, float32(pv.Center.Y)
		phase := float64(now.UnixMilli())/1000 + float64(pv.Port.Index)*0.7
		breath := float32(0.45 + 0.55*(0.5+0.5*math.Sin(phase*2.4)))
		col := tk.Success
		switch pv.Port.Index % 7 {
		case 3, 6:
			col = tk.Warning
		case 5:
			col = tk.Error
		}
		p.Fill(ui.Rect{X: cx, Y: cy - 1.5, W: 3, H: 3}, col.Alpha(breath), 1.5)
	}
	if !p.Preferences().ReduceMotion {
		p.AnimationFrameRate(20)
	}
}

// drawIIoTScope paints the rolling traces. Each trace is a pure function of
// the sample clock, so a paused scope freezes without keeping a buffer.
func drawIIoTScope(p *ui.Painter, view vui.NodeView, d *iiotDemo) {
	body := view.Body
	x, y := float32(body.X), float32(body.Y)
	w, h := float32(body.W), float32(body.H)
	top := float32(len(view.Type.Inputs))*20 + 34
	panel := ui.Rect{X: x + 10, Y: y + top, W: w - 20, H: h - top - 12}
	if panel.W <= 0 || panel.H <= 0 {
		return
	}
	p.Fill(panel, style.Hex("#111417"), 5)
	// A faint grid, then one line per division.
	step := panel.W / 8
	for i := 1; i < 8; i++ {
		p.Line(panel.X+float32(i)*step, panel.Y, panel.X+float32(i)*step, panel.Y+panel.H, 0.5, style.RGBA(255, 255, 255, 0.05))
	}
	p.Line(panel.X, panel.Y+panel.H/2, panel.X+panel.W, panel.Y+panel.H/2, 0.5, style.RGBA(255, 255, 255, 0.08))

	t := float64(d.simTime(p).UnixMilli()) / 1000
	window := 1.0
	if d.window.Peek() == 1 {
		window = 5
	}
	scenario := d.modeNow()
	trace := func(ch int32, col style.Color, amp, bias float64) {
		var path ui.Path
		const n = 96
		for i := 0; i <= n; i++ {
			frac := float64(i) / n
			at := t - window + frac*window
			v := bias + amp*math.Sin(at*6+float64(ch)*1.7) + amp*0.22*math.Sin(at*23)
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
	trace(0, style.Hex("#5DD27A"), 16, 4)
	trace(1, style.Hex("#6EA8FE"), 9, -10)
	if !d.paused.Peek() && !p.Preferences().ReduceMotion {
		p.AnimationFrameRate(30)
	}
}

// drawIIoTPIDCaption lays the P / I / D captions under their knobs; the knobs
// themselves are real controls, built by pidWidgets.
func drawIIoTPIDCaption(p *ui.Painter, view vui.NodeView, tk *theme.Tokens) {
	body := view.Body
	x, y := float32(body.X), float32(body.Y)
	size := float32(vui.MetaSize)
	st := style.Of(style.FontSize(size))
	for i, caption := range []string{"P", "I", "D"} {
		cx := x + 14 + float32(i)*66
		p.Text(p.ShapeText(caption, st, 0), cx+20, y+14, tk.TextTertiary)
	}
	// A caption over the fader and the gauge keeps the row readable even when
	// the widgets are hidden at a far zoom.
	p.Text(p.ShapeText("输出 / 手动", st, 0), x+14, y+90, tk.TextTertiary)
}

func drawIIoTThreshold(p *ui.Painter, view vui.NodeView, d *iiotDemo, tk *theme.Tokens) {
	body := view.Body
	x, y := float32(body.X), float32(body.Y)
	top := float32(len(view.Type.Outputs))*20 + 8
	th, _ := view.Node.Data["threshold"].(float64)
	glyph, _ := view.Node.Data["glyph"].(string)
	unit, _ := view.Node.Data["unit"].(string)
	size := float32(vui.MetaSize)
	ring := ui.Rect{X: x + 10, Y: y + top + 6, W: float32(body.W) - 20, H: 30}
	p.Fill(ring, tk.ErrorSubtle, theme.RadiusSM)
	p.Border(ring, tk.Error.Alpha(0.5), 1, theme.RadiusSM)
	cond := style.Of(style.FontSize(size+1), style.FontFeatures("tnum"))
	p.Text(p.ShapeText(fmt.Sprintf("Temp %s %.0f %s", glyph, th, unit), cond, 0),
		ring.X+8, ring.Y+ring.H/2-(size+1)*0.62, tk.Error)

	if d.modeNow() == iiotOverheat {
		label := style.Of(style.FontSize(size), style.FontWeight(style.Weight(vui.FontWeightSemibold)))
		p.Text(p.ShapeText("越限", label, 0), ring.X+ring.W-34, ring.Y+ring.H/2-size*0.62, tk.Error)
		// The error bubble floats over the node's own frame, the way an alarm
		// surfaces on a plant schematic.
		pulse := float32(0.8 + 0.2*math.Sin(float64(p.Now().UnixMilli())/180))
		callout := ui.Rect{X: x + 6, Y: float32(view.Rect.Y) - 26, W: 148, H: 22}
		p.Fill(callout, tk.Error.Alpha(pulse), 6)
		p.Text(p.ShapeText("联锁动作：紧急停机", style.Of(style.FontSize(size)), 0),
			callout.X+8, callout.Y+4, tk.ErrorOnFill)
		if !p.Preferences().ReduceMotion {
			p.AnimationFrameRate(30)
		}
	}
}

// drawIIoTActuator paints the horn and the relay: a lamp that pulses red on an
// interlock, and the terminal glyph the plant uses for each.
func drawIIoTActuator(p *ui.Painter, view vui.NodeView, d *iiotDemo, tk *theme.Tokens, horn bool) {
	body := view.Body
	cx, cy := float32(body.Center().X), float32(body.Center().Y)+6
	alarm := d.modeNow() == iiotOverheat
	col := tk.Success
	if alarm {
		pulse := float32(0.55 + 0.45*math.Sin(float64(p.Now().UnixMilli())/150))
		col = tk.Error.Alpha(pulse)
		p.AnimationFrameRate(30)
	}
	if horn {
		// A horn cone: trapezoid body and two sound arcs.
		var cone ui.Path
		cone.MoveTo(cx-22, cy-8)
		cone.LineTo(cx-8, cy-8)
		cone.LineTo(cx+10, cy-20)
		cone.LineTo(cx+10, cy+20)
		cone.LineTo(cx-8, cy+8)
		cone.LineTo(cx-22, cy+8)
		cone.Close()
		p.FillPath(&cone, col)
		for _, r := range []float32{16, 24} {
			var arc ui.Path
			for i := 0; i <= 12; i++ {
				a := -0.7 + 1.4*float32(i)/12
				ax := cx + 12 + r*float32(math.Cos(float64(a)))
				ay := cy + r*float32(math.Sin(float64(a)))
				if i == 0 {
					arc.MoveTo(ax, ay)
				} else {
					arc.LineTo(ax, ay)
				}
			}
			p.StrokePath(&arc, 2, col)
		}
	} else {
		// A relay: a contact block and the stop plate.
		box := ui.Rect{X: cx - 24, Y: cy - 18, W: 48, H: 36}
		p.Border(box, col, 2, 4)
		p.Line(cx-24, cy, cx-10, cy, 2, col)
		p.Line(cx+10, cy, cx+24, cy, 2, col)
		stop := ui.Rect{X: cx - 7, Y: cy - 7, W: 14, H: 14}
		p.Fill(stop, col, 2)
	}
	size := float32(vui.MetaSize)
	label := "待命"
	if alarm {
		label = "动作"
	}
	p.Text(p.ShapeText(label, style.Of(style.FontSize(size)), 0),
		cx-14, float32(body.Y)+float32(body.H)-20, tk.TextSecondary)
}

// ---------------------------------------------------------------------------
// Chrome: header tint, type-shaped ports, the refused-link flash and the focus
// fade. The decorator runs after the body, so it is also where a faded node is
// veiled back towards the canvas.

func decorateIIoTNode(p *ui.Painter, view vui.NodeView, d *iiotDemo, tk *theme.Tokens) {
	now := p.Now()
	header := ui.Rect{X: float32(view.Header.X), Y: float32(view.Header.Y), W: float32(view.Header.W), H: float32(view.Header.H)}

	// Header tint by zone, as a plant schematic colors its stages.
	tint := iiotHeaderTint(tk, view.Node.Type)
	full := ui.Rect{X: float32(view.Rect.X), Y: float32(view.Rect.Y), W: float32(view.Rect.W), H: float32(view.Rect.H)}
	if view.Node.Type == iiotMathType {
		// The compact logic node is a bare capsule: no header, no shadow, just
		// a translucent pill with its glyph.
		radius := float32(view.Rect.H) / 2
		p.Fill(full, tk.SurfaceRaised.Alpha(0.55), radius)
		p.Border(full, tk.Border.Alpha(0.6), 1, radius)
		glyph, _ := view.Node.Data["glyph"].(string)
		if glyph == "" {
			glyph = "AVG"
		}
		g := style.Of(style.FontSize(15), style.FontWeight(style.Weight(vui.FontWeightSemibold)))
		p.Text(p.ShapeText(glyph, g, 0), full.X+full.W/2-14, full.Y+full.H/2-7, tk.TextSecondary)
	} else {
		p.FillRadii(header, [4]float32{8, 8, 0, 0}, tint)
		name := style.Of(style.FontSize(12), style.FontWeight(style.Weight(vui.FontWeightSemibold)))
		p.Text(p.ShapeText(iiotName(view.Node), name, 0),
			header.X+10, header.Y+header.H/2-7, tk.TextPrimary)
	}

	// A port wears its data type: a circle for analog, a square for a switch,
	// a hexagon for the bus. The editor's dot stays under it as the hit target.
	ring := float32(6)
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

	// The refused link: a red x over the target port, shaking horizontally as
	// it fades.
	if d.rejectPort != 0 && d.g.Node(view.Node.ID) != nil {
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

	// The focus fade veils every node off the hovered chain. It is painted
	// last, over the editor's frame and the sample's body alike.
	dim := d.nodeDim(now, view.Node.ID)
	if dim < 1 {
		p.Fill(full, tk.Canvas.Alpha(1-dim), 8)
		if !p.Preferences().ReduceMotion {
			p.AnimationFrameRate(60)
		}
	}
}

func iiotHeaderTint(tk *theme.Tokens, t graph.NodeTypeID) style.Color {
	var col style.Color
	switch t {
	case iiotGatewayType:
		col = style.Hex("#3F8A70")
	case iiotWaveformType, iiotPIDType, iiotMathType:
		col = style.Hex("#4A6FA5")
	case iiotThresholdType, iiotAlarmType, iiotRelayType:
		col = style.Hex("#A65252")
	default:
		col = tk.FillSubtle
	}
	if tk.Dark {
		return col.Alpha(0.65)
	}
	return col.Alpha(0.25)
}

// ---------------------------------------------------------------------------
// Real controls inside the nodes: knobs, a fader and a gauge. They are editor
// widgets, so a press on one belongs to the control and never starts a node or
// canvas drag; the drag also keeps its value while the canvas repaints.

func (d *iiotDemo) pidWidgets(view vui.NodeView) []vui.NodeWidget {
	if view.Node.Type != iiotPIDType {
		return nil
	}
	// Widget rects are body-local world units: the body's top-left is (0,0),
	// and the port rows the editor paints take the first rows.
	top := float64(len(view.Type.Inputs))*20 + 10
	return []vui.NodeWidget{
		{Key: "p", Rect: graph.Rect{X: 14, Y: top, W: 48, H: 48},
			Build: func(vui.NodeWidgetView) ui.Element { return d.knob(d.pidP, 0, 5) }},
		{Key: "i", Rect: graph.Rect{X: 80, Y: top, W: 48, H: 48},
			Build: func(vui.NodeWidgetView) ui.Element { return d.knob(d.pidI, 0, 5) }},
		{Key: "d", Rect: graph.Rect{X: 146, Y: top, W: 48, H: 48},
			Build: func(vui.NodeWidgetView) ui.Element { return d.knob(d.pidD, 0, 5) }},
		{Key: "fader", Rect: graph.Rect{X: 14, Y: top + 74, W: 42, H: 92},
			Build: func(vui.NodeWidgetView) ui.Element { return d.faderControl(d.fader, 0, 1) }},
		{Key: "gauge", Rect: graph.Rect{X: 74, Y: top + 74, W: 130, H: 92},
			Build: func(vui.NodeWidgetView) ui.Element { return d.gauge(d.pidOut) }},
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
	return []vui.NodeWidget{
		{Key: "controls", Rect: graph.Rect{X: 10, Y: 8, W: body.W - 20, H: 24},
			Build: func(vui.NodeWidgetView) ui.Element { return d.scopeControls() }},
	}
}

func (d *iiotDemo) muxWidgets(view vui.NodeView) []vui.NodeWidget {
	if view.Node.Type != iiotMuxType {
		return nil
	}
	body := view.Body
	return []vui.NodeWidget{
		{Key: "add", Rect: graph.Rect{X: 10, Y: body.H - 34, W: body.W - 20, H: 24},
			Build: func(vui.NodeWidgetView) ui.Element { return d.addChannelButton(view.Node.ID) }},
	}
}

// addChannelButton grows the mux by one input, a port and a row of height, so
// the node's frame follows its channels.
func (d *iiotDemo) addChannelButton(id graph.NodeID) ui.Element {
	b := vui.SecondaryButton("+ 添加通道")
	b.Style(style.Width(style.Fill), style.Height(24))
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
	row := ui.Row().Style(style.Gap(6), style.Align(style.Center))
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
// while hovered.
func (d *iiotDemo) knob(value *ui.Signal[float64], lo, hi float64) ui.Element {
	var dragging, hovered bool
	var startY, startVal float64
	box := ui.Box().Style(style.Width(48), style.Height(48), style.Cursor(style.CursorPointer))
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
			v := startVal + (startY-float64(ev.Y))/48*(hi-lo)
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
		// Track: 270 degrees from 135 to 405.
		const a0, a1 = 2.356, 7.069
		cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/2-4
		track := arcPath(cx, cy, rad, a0, a1)
		p.StrokePath(&track, 3, tk.Border)
		frac := float32((value.Peek() - lo) / (hi - lo))
		fill := arcPath(cx, cy, rad, a0, a0+(a1-a0)*frac)
		p.StrokePath(&fill, 3, tk.Accent)
		// The pointer line, then the value bubble.
		a := a0 + (a1-a0)*float32(frac)
		p.Line(cx, cy, cx+rad*0.7*float32(math.Cos(float64(a))), cy+rad*0.7*float32(math.Sin(float64(a))), 2, tk.Accent)
		if hovered || dragging {
			label := fmt.Sprintf("%.2f", value.Peek())
			st := style.Of(style.FontSize(10), style.FontFeatures("tnum"))
			l := p.ShapeText(label, st, 0)
			pill := ui.Rect{X: cx - l.Width/2 - 5, Y: r.Y - 16, W: l.Width + 10, H: 16}
			p.Fill(pill, tk.SurfaceRaised.Alpha(0.92), 8)
			p.Text(l, pill.X+5, pill.Y+4, tk.TextPrimary)
		}
	})
	return box
}

// faderControl is a vertical track whose handle follows a press.
func (d *iiotDemo) faderControl(value *ui.Signal[float64], lo, hi float64) ui.Element {
	var dragging bool
	set := func(y, h float32) {
		frac := 1 - float64(y)/float64(h)
		value.Set(math.Max(lo, math.Min(hi, lo+frac*(hi-lo))))
	}
	box := ui.Box().Style(style.Width(42), style.Height(92), style.Cursor(style.CursorPointer))
	box.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				dragging = true
				set(ev.Y, 92)
			}
		case ui.PointerMove:
			if dragging {
				set(ev.Y, 92)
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
		track := ui.Rect{X: r.X + r.W/2 - 3, Y: r.Y + 6, W: 6, H: r.H - 12}
		p.Fill(track, tk.Border, 3)
		frac := float32((value.Peek() - lo) / (hi - lo))
		handleY := track.Y + track.H*(1-frac)
		p.Fill(ui.Rect{X: track.X, Y: handleY, W: track.W, H: track.H * frac}, tk.Accent, 3)
		knob := ui.Rect{X: r.X + 6, Y: handleY - 6, W: r.W - 12, H: 12}
		p.Fill(knob, tk.SurfaceRaised, 4)
		p.Border(knob, tk.BorderStrong, 1, 4)
	})
	return box
}

// gauge is a half-ring meter with a needle.
func (d *iiotDemo) gauge(read func() float64) ui.Element {
	return ui.Box().Style(style.Width(130), style.Height(92)).
		Draw(func(p *ui.Painter, r ui.Rect) {
			tk := theme.OfPainter(p)
			const a0, a1 = 3.1416, 6.2832
			cx, cy, rad := r.X+r.W/2, r.Y+r.H-14, minf32(r.W/2-8, r.H-24)
			track := arcPath(cx, cy, rad, a0, a1)
			p.StrokePath(&track, 5, tk.Border)
			frac := clampf32(float32(read())/100, 0, 1)
			col := tk.Success
			if frac > 0.8 {
				col = tk.Error
			} else if frac > 0.6 {
				col = tk.Warning
			}
			fill := arcPath(cx, cy, rad, a0, a0+(a1-a0)*frac)
			p.StrokePath(&fill, 5, col)
			a := a0 + (a1-a0)*frac
			p.Line(cx, cy, cx+rad*0.78*float32(math.Cos(float64(a))), cy+rad*0.78*float32(math.Sin(float64(a))), 2.2, tk.TextPrimary)
			p.Fill(ui.Rect{X: cx - 3, Y: cy - 3, W: 6, H: 6}, tk.TextSecondary, 3)
			label := style.Of(style.FontSize(10), style.FontFeatures("tnum"))
			text := fmt.Sprintf("%.1f %%", read())
			l := p.ShapeText(text, label, 0)
			p.Text(l, cx-l.Width/2, cy-rad*0.42, tk.TextSecondary)
		})
}

func arcPath(cx, cy, rad, a0, a1 float32) ui.Path {
	var q ui.Path
	const steps = 32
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

func minf32(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

// ---------------------------------------------------------------------------
// Wires: values, focus fade, dashed/red/offline states and the two routings.

func drawIIoTEdge(p *ui.Painter, view vui.EdgeView, d *iiotDemo, tk *theme.Tokens) {
	now := p.Now()
	zoom := float32(view.Zoom)
	col := view.Color
	width := float32(2.2)
	if view.From != nil && view.From.DataType == iiotBus {
		width = 6
	}
	mode := d.modeNow()
	if mode == iiotDisconnect && view.FromNode != nil && view.FromNode.Type == iiotGatewayType {
		// A cut wire keeps its route, greys out and breaks into dashes.
		path := buildIIoTPath(view)
		path.Dash(-float32(now.UnixMilli()%900)/40/zoom, 7/zoom, 6/zoom)
		p.StrokePath(&path, width/zoom, tk.TextTertiary.Alpha(0.5))
		drawIIoTBrokenMark(p, view, tk)
		d.edgeLabel(p, view, d, tk, 0.5)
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

	// The focus fade: a veiled wire is repainted in the canvas color, which
	// keeps its width but drops it behind the chain the pointer follows.
	dim := d.edgeDim(now, view)
	if dim < 1 {
		p.StrokePath(pathOf(view), width/zoom, tk.Canvas.Alpha(1-dim))
		if !p.Preferences().ReduceMotion {
			p.AnimationFrameRate(60)
		}
	}
	d.edgeLabel(p, view, d, tk, 0.5)
}

func pathOf(view vui.EdgeView) *ui.Path {
	q := buildIIoTPath(view)
	return &q
}

// edgeLabel draws the live value pill at the route's midpoint. A key wire
// carries its reading; a bus says how many lanes it merges, a boolean says
// OK / TRIP.
func (d *iiotDemo) edgeLabel(p *ui.Painter, view vui.EdgeView, _ *iiotDemo, tk *theme.Tokens, at float64) {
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
		text = d.edgeValue(view.Edge.ID, p.Now())
	}
	if text == "" {
		return
	}
	pos := view.Path.At(at)
	st := style.Of(style.FontSize(10), style.FontFeatures("tnum"))
	l := p.ShapeText(text, st, 0)
	pill := ui.Rect{X: float32(pos.X) - l.Width/2 - 6, Y: float32(pos.Y) - 8, W: l.Width + 12, H: 16}
	p.Fill(pill, tk.SurfaceRaised.Alpha(0.9), 8)
	p.Border(pill, tk.Border.Alpha(0.7), 1, 8)
	p.Text(l, pill.X+6, pill.Y+4, tk.TextSecondary)
}

// edgeValue is the mock reading of one wire, derived from the clock so it needs
// no buffer and never allocates per frame.
func (d *iiotDemo) edgeValue(id graph.EdgeID, now time.Time) string {
	t := float64(now.UnixMilli()) / 1000
	phase := float64(id) * 0.7
	v := 58 + 12*math.Sin(t*1.7+phase) + 3*math.Sin(t*9+phase)
	switch d.modeNow() {
	case iiotOverheat:
		v = 88 + 10*math.Sin(t*3+phase)
	case iiotDisconnect:
		v = 0
	}
	return fmt.Sprintf("%.1f", v)
}

// drawIIoTBrokenMark paints the break on a cut wire: a small grey badge with a
// slash, offset from the wire so it never covers the value pill.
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

// edgeRoute routes every wire as a rounded orthogonal elbow when the sample's
// switch asks for it; nil keeps the editor's bezier.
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

// orthoPoints builds the elbow route between an edge's ports: out to the right,
// across at the midpoint, then into the target.
func (d *iiotDemo) orthoPoints(id graph.EdgeID) ([]graph.Point, bool) {
	e := d.g.Edge(id)
	if e == nil {
		return nil, false
	}
	from, to := d.g.Port(e.From), d.g.Port(e.To)
	if from == nil || to == nil {
		return nil, false
	}
	a, b := d.portPoint(from), d.portPoint(to)
	stub := 26.0
	if b.X-a.X < 2*stub {
		mx := (a.X + b.X) / 2
		return []graph.Point{a, graph.Pt(mx, a.Y), graph.Pt(mx, b.Y), b}, true
	}
	if math.Abs(a.Y-b.Y) < 1 {
		return []graph.Point{a, b}, true
	}
	mid := (a.Y + b.Y) / 2
	return []graph.Point{a, graph.Pt(a.X+stub, a.Y), graph.Pt(a.X+stub, mid),
		graph.Pt(b.X-stub, mid), graph.Pt(b.X-stub, b.Y), b}, true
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
// elbow crosses another elbow's straight run, the "line jump" a drafting tool
// draws so crossings stay legible.
func drawIIoTOrtho(p *ui.Painter, view vui.EdgeView, d *iiotDemo, col style.Color, width float32) {
	pts, ok := d.orthoPoints(view.Edge.ID)
	if !ok {
		return
	}
	// Crossings this wire must hop: its horizontal runs against other elbows'
	// vertical runs.
	var jumps []graph.Point
	for _, other := range d.g.SortedEdges() {
		if other.ID == view.Edge.ID {
			continue
		}
		op, ok := d.orthoPoints(other.ID)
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
		a, b := pts[i-1], pts[i]
		n := pts[i+1]
		lineTo(&q, cur, b, jumps, jump)
		// Corner at b: shorten both arms by radius and arc through.
		run := math.Min(math.Min(dist(a, b), dist(b, n))/2, radius)
		if run <= 0.5 {
			q.LineTo(float32(b.X), float32(b.Y))
			cur = b
			continue
		}
		dirIn := unit(b, a)
		dirOut := unit(n, b)
		c1 := graph.Pt(b.X+dirIn.X*run, b.Y+dirIn.Y*run)
		c2 := graph.Pt(b.X+dirOut.X*run, b.Y+dirOut.Y*run)
		q.LineTo(float32(c1.X), float32(c1.Y))
		q.QuadTo(float32(b.X), float32(b.Y), float32(c2.X), float32(c2.Y))
		cur = c2
	}
	lineTo(&q, cur, pts[len(pts)-1], jumps, jump)
	return q
}

// lineTo draws one straight run, hopping each jump point that lies on it.
func lineTo(q *ui.Path, from, to graph.Point, jumps []graph.Point, jump float64) {
	if from.X == to.X {
		// Vertical runs never hop in this sketch; the horizontal partner does.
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
		// A half-round bridge over the crossing.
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
