package main

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	demoui "github.com/vleny/vleny-ui/cmd/internal/demoui"
	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
	"github.com/vleny/vleny-ui/ui/graph"
)

// The gallery's node editor family carries the same canvas into several
// domains. The first sample draws a GitHub Actions workflow graph: a job is a
// node, a `needs` relation is an edge, and the run status lives in the node's
// Data, which the library never interprets. The second, in
// pages_graph_network.go, draws a home network, and the third, in
// pages_graph_comfy.go, a simplified ComfyUI workflow. All keep the model as an
// ordinary graph and adapt only the appearance and the gestures.

type jobStatus uint8

const (
	jobSuccess jobStatus = iota
	jobFailed
	jobRunning
	jobSkipped
)

const (
	jobStatusKey   = "status"
	jobRunnerKey   = "runner"
	jobDurationKey = "duration"
)

const workflowDataType graph.DataTypeID = "workflow"

// nodeDemo is one sample's graph, its registry and the editor's state. A
// sample keeps one for the page's lifetime; the library only projects the
// model it is handed.
type nodeDemo struct {
	g   *graph.Graph
	reg *graph.Registry
	st  *vui.NodeEditorState
	// sel is the node the sample's detail line names, written from the
	// editor's selection event; the detail line follows it as a signal.
	sel *ui.Signal[graph.NodeID]
}

// nodeDemoFor returns the sample key, building it on the first frame that
// draws it. The gallery keys samples by their part ID, so a page that lists
// two samples keeps two independent graphs and viewports.
func (g *gallery) nodeDemoFor(key string, build func() *nodeDemo) *nodeDemo {
	if g.nodeDemos == nil {
		g.nodeDemos = map[string]*nodeDemo{}
	}
	d := g.nodeDemos[key]
	if d == nil {
		d = build()
		g.nodeDemos[key] = d
	}
	return d
}

// addNode creates a node of type id at p, reporting a sample whose registry
// and wiring disagree.
func addNode(g *graph.Graph, r *graph.Registry, id graph.NodeTypeID, p graph.Point) *graph.Node {
	n, err := g.NewNode(r, id, p)
	if err != nil {
		panic(err)
	}
	return n
}

// connect joins from's port to to's port, reporting a sample whose registry
// and wiring disagree.
func connect(g *graph.Graph, r *graph.Registry, from *graph.Node, fromKey string, to *graph.Node, toKey string) {
	fromPort, ok := g.PortByKey(from.ID, fromKey)
	if !ok {
		panic("missing source port")
	}
	toPort, ok := g.PortByKey(to.ID, toKey)
	if !ok {
		panic("missing target port")
	}
	if _, check := g.AddEdge(r, fromPort.ID, toPort.ID); !check.Allowed {
		panic(check.Message)
	}
}

// nodeCanvas is the frame every node editor sample shares: a band naming the
// graph with the zoom controls, the canvas itself, and a hint line. The band's
// left side, the renderers and the hint stay with the sample.
type nodeCanvas struct {
	g     *gallery
	demo  *nodeDemo
	label string
	band  func()
	// bg is the shared background style control. The canvas rebuilds the
	// editor when it changes, since NodeEditorProps are read at bind time.
	bg *ui.Signal[int]
	// actions adds sample-specific controls beside the zoom buttons, such as
	// a run button.
	actions func()
	// editable leaves the canvas's own edits on, for a sample that
	// demonstrates wiring and node insertion rather than only the picture.
	editable bool
	// behavior adds the sample's optional gestures; ReadOnly is set from
	// editable here so a sample cannot open read-only and still edit.
	behavior vui.NodeEditorBehavior
	// labels are the strings the editor itself may draw, such as the add-node
	// palette's heading.
	labels vui.NodeEditorLabels
	// events adds the sample's own editor callbacks, such as hover tracking.
	events func(*vui.NodeEditorEvents)
	// hideTypes keeps the node type's name out of the body, for a sample whose
	// renderer paints its own name.
	hideTypes bool
	// overlay paints the sample's own floating chrome inside the canvas box,
	// such as a console anchored to a corner. The sample positions it itself.
	overlay func()
	// runtime is the sample's run overlay. It is presentation state and is
	// never saved with the graph.
	runtime     *graph.Runtime
	renderers   map[graph.NodeTypeID]vui.NodeRenderer
	decorators  map[graph.NodeTypeID]vui.NodeDecorator
	widgets     map[graph.NodeTypeID]vui.NodeWidgets
	edge        vui.EdgeRenderer
	route       vui.EdgeRoute
	typeColors  map[graph.DataTypeID]style.Color
	groupColors map[string]style.Color
	hint        func() string
}

// The gallery's own bands a sample's canvas gives room to: the toolbar band
// every page carries, the component picker a folded rail puts above the page
// (its select and the air under it), and the gap the sample keeps between its
// rows.
const (
	galleryToolbarHeight float32 = 44
	componentBarHeight   float32 = vui.InlineHeight + 8
	canvasGap            float32 = 12
)

// nodeCanvasHeight is the room a sample's canvas takes from the window: the
// window, less the shell's bands, the page's head, the sample's control rows
// and the hint under the canvas. The page opens scrolled to its section, so
// the canvas runs to the window's bottom edge with the hint under it, and a
// taller window hands the extra room to the canvas. The kit keeps a window at
// 600 or more, which the bands above never eat, so the canvas stays usable;
// the floor only covers a window the kit would not open.
func (g *gallery) nodeCanvasHeight() float32 {
	used := vui.TitleBarRoom() + galleryToolbarHeight + demoui.PageHeaderHeight
	if !g.narrow.Get() {
		used += vui.StatusBarHeight
	}
	if g.folded.Get() || g.narrow.Get() {
		used += componentBarHeight
	}
	// The section title and its gap, the band row, the background row, and the
	// hint under the canvas, each separated by the sample column's gap.
	used += vui.TitleLine + demoui.SectionGap + 2*vui.InlineHeight + 3*canvasGap + vui.MetaLine
	h := ui.Current().Size().Get().Height - used
	if h < 240 {
		return 240
	}
	return h
}

// nodeCanvasGuess estimates the canvas a page opens at, for a sample that
// frames its graph before the first paint knows the real size. 300 covers the
// nav pane and the page's side insets at the gallery's widths.
func (g *gallery) nodeCanvasGuess() graph.Size {
	w := ui.Current().Size().Peek().Width - 300
	if w < 640 {
		w = 640
	}
	return graph.Sz(float64(w), float64(g.nodeCanvasHeight()))
}

func drawNodeCanvas(n nodeCanvas) {
	d := n.demo
	tk := theme.Of()
	ui.Column().Style(style.Gap(canvasGap)).Children(func() {
		ui.Row().Style(style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
			n.band()
			ui.Box().Style(style.Grow(1))
			if n.actions != nil {
				n.actions()
			}
			vui.SecondaryButton("适应视图").OnClick(func() {
				d.st.Fit(d.g, d.reg)
			})
			vui.SecondaryButton("缩小").OnClick(func() {
				d.st.ZoomTo(d.st.View.Normalized().Zoom / 1.25)
			})
			vui.SecondaryButton("放大").OnClick(func() {
				d.st.ZoomTo(d.st.View.Normalized().Zoom * 1.25)
			})
		})
		if n.bg != nil {
			ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
				ui.Text("背景").Style(style.FontSize(vui.MetaSize), style.TextColor(tk.TextTertiary))
				vui.Segmented(n.bg, []string{"线条", "点阵", "十字", "格纸", "无"}).Label("背景风格")
			})
		}
		// The height is read on every layout, so resizing the window reflows the
		// sample without rebuilding the page.
		ui.Box().Style(style.Width(style.Fill), style.Height(n.g.nodeCanvasHeight), style.Overflow(style.Clip), style.Radius(tk.RadiusMD), style.BorderWidth(1), style.BorderColor(tk.Border)).Children(func() {
			if n.bg == nil {
				drawNodeEditor(d, n, vui.NodeEditorBackgroundLines)
			} else {
				ui.DynamicOn(n.bg.Get, func(choice int) {
					drawNodeEditor(d, n, nodeBackgroundStyle(choice))
				})
			}
			if n.overlay != nil {
				n.overlay()
			}
		})
		ui.Dynamic(func() { vui.Hint(n.hint()) })
	})
}

// drawNodeEditor builds the sample's canvas for one background style.
func drawNodeEditor(d *nodeDemo, n nodeCanvas, bg vui.NodeEditorBackgroundStyle) {
	behavior := n.behavior
	behavior.ReadOnly = !n.editable
	events := vui.NodeEditorEvents{
		OnSelectionChange: func(sel graph.Selection) {
			next := graph.NodeID(0)
			for id := range sel.Nodes.All() {
				next = id
				break
			}
			d.sel.Set(next)
		},
	}
	if n.events != nil {
		n.events(&events)
	}
	vui.NodeEditor(vui.NodeEditorProps{Graph: d.g, Registry: d.reg, State: d.st, Runtime: n.runtime, AccessibleName: n.label, Labels: n.labels, Events: events, Behavior: behavior, Style: vui.NodeEditorStyle{HideTypeNames: n.hideTypes, Background: vui.NodeEditorBackground{Style: bg}, Renderers: n.renderers, Decorators: n.decorators, Widgets: n.widgets, EdgeRoute: n.route, EdgeRenderer: n.edge, TypeColors: n.typeColors, GroupColors: n.groupColors}})
}

// nodeBackgroundStyle maps the gallery's segment order to the kit's styles.
func nodeBackgroundStyle(choice int) vui.NodeEditorBackgroundStyle {
	switch choice {
	case 1:
		return vui.NodeEditorBackgroundDots
	case 2:
		return vui.NodeEditorBackgroundCross
	case 3:
		return vui.NodeEditorBackgroundGraphPaper
	case 4:
		return vui.NodeEditorBackgroundNone
	default:
		return vui.NodeEditorBackgroundLines
	}
}

func newWorkflowDemo() *nodeDemo {
	r := graph.NewRegistry()
	r.RegisterType(graph.DataType{ID: workflowDataType, Name: "Workflow"})

	// The editor paints a port's label inside the node. A workflow graph has
	// no port labels, so every port carries a zero-width name while its key
	// stays readable to the graph and the connection code.
	noLabel := string(rune(0x200b))
	// Three columns of 180 read at 1:1 on the wide canvas the page opens at;
	// a narrow window pans, or the page's fit button reframes the whole graph.
	size := graph.Sz(180, 76)
	in := []graph.PortSpec{{
		Key: "in", Name: noLabel, DataType: workflowDataType,
		MaxConnections: graph.MultiConnection,
	}}
	out := []graph.PortSpec{{Key: "out", Name: noLabel, DataType: workflowDataType}}
	register := func(id graph.NodeTypeID, ins, outs []graph.PortSpec) {
		r.RegisterNode(graph.NodeType{
			ID: id, Name: "Job", Version: 1, Size: size,
			Inputs: ins, Outputs: outs,
		})
	}
	// Four shapes keep every port connected: a root has no input, a leaf has
	// no output, and an isolated job has neither, so no dangling dot suggests
	// a connection that is not there.
	register("wf/root", nil, out)  // build
	register("wf/job", in, out)    // test, security
	register("wf/leaf", in, nil)   // deploy
	register("wf/alone", nil, nil) // lint

	g := graph.New()
	add := func(typeID graph.NodeTypeID, title, status, duration string, x, y float64) *graph.Node {
		n := addNode(g, r, typeID, graph.Pt(x, y))
		n.Title = title
		n.Data[jobStatusKey] = status
		n.Data[jobRunnerKey] = "ubuntu-latest"
		n.Data[jobDurationKey] = duration
		return n
	}
	// Three dependency levels, left to right. The matrix split and the lint
	// job share the first two columns, as the run page lays parallel jobs out.
	add("wf/alone", "lint", "success", "21s", 16, 110)
	build := add("wf/root", "build", "success", "1m 04s", 16, 220)
	test312 := add("wf/job", "test (3.12)", "success", "2m 12s", 234, 140)
	test313 := add("wf/job", "test (3.13)", "failed", "1m 58s", 234, 230)
	security := add("wf/job", "security", "running", "1m 27s", 234, 320)
	deploy := add("wf/leaf", "deploy", "skipped", "", 452, 230)

	connect(g, r, build, "out", test312, "in")
	connect(g, r, build, "out", test313, "in")
	connect(g, r, build, "out", security, "in")
	connect(g, r, test312, "out", deploy, "in")
	connect(g, r, test313, "out", deploy, "in")
	connect(g, r, security, "out", deploy, "in")

	// The layout above is already at 1:1 world units, so the sample opens
	// without moving the viewport; the page's fit button frames the measured
	// canvas.
	st := vui.NewNodeEditorState()
	st.Selection.AddNode(build.ID)
	return &nodeDemo{g: g, reg: r, st: st, sel: ui.NewSignal(build.ID)}
}

func drawWorkflowGraph(g *gallery) {
	d := g.nodeDemoFor("workflow", newWorkflowDemo)
	tk := theme.Of()
	jobRenderer := func(p *ui.Painter, view vui.NodeView) {
		drawWorkflowJob(p, view, tk)
	}
	edgeRenderer := func(p *ui.Painter, view vui.EdgeView) {
		drawWorkflowEdge(p, view, tk)
	}
	drawNodeCanvas(nodeCanvas{
		g:     g,
		demo:  d,
		label: "GitHub Actions 工作流图",
		bg:    g.nodeBg,
		// The sample reads as a picture, but it still takes the editor's
		// selection and pan gestures.
		behavior: vui.NodeEditorBehavior{ZoomOnWheel: true, AutoPan: true, CutWires: true, PushItems: true},
		band: func() {
			vui.Lucide("git-branch", 16, tk.TextSecondary).Style(style.AlignSelf(style.Center))
			ui.Text("CI").Style(style.FontSize(vui.BodySize), style.FontWeight(style.Weight(vui.FontWeightSemibold)), style.TextColor(tk.TextPrimary))
			vui.Badge("main", vui.BadgeProps{})
			ui.Text("#128").Style(style.FontSize(vui.MetaSize), style.TextColor(tk.TextTertiary))
			vui.Badge("进行中", vui.BadgeProps{Tone: vui.ToneWarning}).Style(style.AlignSelf(style.Center))
		},
		renderers: map[graph.NodeTypeID]vui.NodeRenderer{
			"wf/root": jobRenderer, "wf/job": jobRenderer,
			"wf/leaf": jobRenderer, "wf/alone": jobRenderer,
		},
		edge: edgeRenderer,
		typeColors: map[graph.DataTypeID]style.Color{
			// The graph anchors an edge on a port dot. A run graph shows only
			// the wire, so the dot itself stays invisible while its hit target
			// and hover ring still work.
			workflowDataType: style.RGBA(0, 0, 0, 0),
		},
		hint: func() string { return jobDetail(d.g, d.sel.Get()) },
	})
}

// jobDetail names the selected job the way a run page summarises one, and
// falls back to the gestures the canvas accepts.
func jobDetail(g *graph.Graph, id graph.NodeID) string {
	n := g.Node(id)
	if n == nil {
		return "点击作业查看详情；右键拖动平移画布，滚轮缩放，拖动空白处框选，Ctrl+Shift 拖动空白推开节点。"
	}
	status := jobStatusText(jobStatusOf(n))
	line := n.Title + " · " + status
	if d := nodeData(n, jobDurationKey); d != "" {
		line += " · " + d
	}
	return line + " · " + nodeData(n, jobRunnerKey)
}

// nodeData reads a string a sample kept in a node's opaque Data, and reads
// nothing from a missing node.
func nodeData(n *graph.Node, key string) string {
	if n == nil {
		return ""
	}
	s, _ := n.Data[key].(string)
	return s
}

func jobStatusOf(n *graph.Node) jobStatus {
	switch nodeData(n, jobStatusKey) {
	case "failed":
		return jobFailed
	case "running":
		return jobRunning
	case "skipped":
		return jobSkipped
	default:
		return jobSuccess
	}
}

func jobStatusText(s jobStatus) string {
	switch s {
	case jobFailed:
		return "Failed"
	case jobRunning:
		return "Running"
	case jobSkipped:
		return "Skipped"
	default:
		return "Success"
	}
}

// drawWorkflowJob paints a job's body under the editor's title bar: a status
// mark, the status and the runner on two quiet lines. The body is in world
// units, so every size scales with the viewport.
func drawWorkflowJob(p *ui.Painter, view vui.NodeView, tk *theme.Tokens) {
	body := view.Body
	if body.W <= 0 || body.H <= 0 {
		return
	}
	n := view.Node
	status := jobStatusOf(n)
	icon := float32(15)
	cx := float32(body.X) + 12 + icon/2
	cy := float32(body.Center().Y)
	drawJobStatus(p, tk, status, cx, cy, icon)

	textX := cx + icon/2 + 9
	size := float32(vui.MetaSize)
	first := jobStatusText(status)
	if d := nodeData(n, jobDurationKey); d != "" {
		first += " · " + d
	}
	top := float32(body.Center().Y) - 13
	textStyle := style.Of(style.FontSize(size))
	p.Text(p.ShapeText(first, textStyle, 0), textX, top-size*0.62, tk.TextSecondary)
	p.Text(p.ShapeText(nodeData(n, jobRunnerKey), textStyle, 0), textX, top+13-size*0.62, tk.TextTertiary)
}

// drawJobStatus draws the mark GitHub puts before a job name. A running job
// turns an arc, so the renderer asks for the next frame while it is visible.
func drawJobStatus(p *ui.Painter, tk *theme.Tokens, status jobStatus, cx, cy, size float32) {
	r := size / 2
	rect := ui.Rect{X: cx - r, Y: cy - r, W: size, H: size}
	switch status {
	case jobFailed:
		p.Fill(rect, tk.ErrorFill, r)
		var x ui.Path
		x.MoveTo(cx-r*0.36, cy-r*0.36)
		x.LineTo(cx+r*0.36, cy+r*0.36)
		x.MoveTo(cx+r*0.36, cy-r*0.36)
		x.LineTo(cx-r*0.36, cy+r*0.36)
		p.StrokePath(&x, size*0.13, tk.ErrorOnFill)
	case jobRunning:
		now := p.Now()
		start := float32(now.UnixMilli()%1000) / 1000 * 2 * math.Pi
		arc := ui.Path{}
		const steps = 24
		for i := 0; i <= steps; i++ {
			a := start + 1.5*math.Pi*float32(i)/steps
			x := cx + r*0.78*float32(math.Cos(float64(a)))
			y := cy + r*0.78*float32(math.Sin(float64(a)))
			if i == 0 {
				arc.MoveTo(x, y)
			} else {
				arc.LineTo(x, y)
			}
		}
		p.StrokePath(&arc, size*0.15, tk.Warning)
		if !p.Preferences().ReduceMotion {
			p.AnimationFrameRate(30)
		}
	case jobSkipped:
		p.Fill(rect, tk.TextTertiary, r)
		var slash ui.Path
		slash.MoveTo(cx-r*0.34, cy+r*0.34)
		slash.LineTo(cx+r*0.34, cy-r*0.34)
		p.StrokePath(&slash, size*0.12, tk.SurfaceRaised)
	default:
		p.Fill(rect, tk.Success, r)
		var check ui.Path
		check.MoveTo(cx-r*0.4, cy)
		check.LineTo(cx-r*0.08, cy+r*0.32)
		check.LineTo(cx+r*0.42, cy-r*0.3)
		p.StrokePath(&check, size*0.13, tk.SuccessForeground)
	}
}

// drawWorkflowEdge paints a dependency as a quiet line, the way a run graph
// does: no arrow and no data-type colour, but the editor's hover and selection
// still read on top of it.
func drawWorkflowEdge(p *ui.Painter, view vui.EdgeView, tk *theme.Tokens) {
	col := tk.BorderStrong
	width := float32(1.5)
	switch {
	case view.Selected || view.Hovered:
		col, width = tk.Accent, 2.2
	case view.Active:
		col, width = tk.Success, 2.2
	}
	var route ui.Path
	for i, c := range view.Path {
		if i == 0 {
			route.MoveTo(float32(c.P0.X), float32(c.P0.Y))
		}
		route.CubeTo(
			float32(c.P1.X), float32(c.P1.Y),
			float32(c.P2.X), float32(c.P2.Y),
			float32(c.P3.X), float32(c.P3.Y),
		)
	}
	p.StrokePath(&route, width/float32(view.Zoom), col)
}
