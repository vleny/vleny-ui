package main

import (
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
	"github.com/vleny/vleny-ui/ui/graph"
)

// The third node editor sample condenses a ComfyUI text-to-image workflow.
// Nothing runs: the graph is data the canvas paints, the widgets are real
// controls that hold their values in the sample, and the queue button plays a
// short highlight over the nodes and wires, the way ComfyUI marks a prompt
// that is executing. What the demo shows is the look and the gestures —
// typed, colored ports and wires; category-tinted headers; compact parameter
// rows whose full controls open in a popover; a note and collapsible groups;
// search-to-add and drag-to-connect.

// Data types carry their own wire color, as ComfyUI colors each socket by the
// kind of value it moves.
const (
	comfyModel graph.DataTypeID = "comfy/model"
	comfyClip  graph.DataTypeID = "comfy/clip"
	comfyVAE   graph.DataTypeID = "comfy/vae"
	comfyCond  graph.DataTypeID = "comfy/conditioning"
	comfyLat   graph.DataTypeID = "comfy/latent"
	comfyImage graph.DataTypeID = "comfy/image"
)

const (
	comfyCheckpointType graph.NodeTypeID = "comfy/checkpoint"
	comfyCLIPType       graph.NodeTypeID = "comfy/clip"
	comfyLatentType     graph.NodeTypeID = "comfy/latent"
	comfySamplerType    graph.NodeTypeID = "comfy/sampler"
	comfyVAEDecodeType  graph.NodeTypeID = "comfy/vae-decode"
	comfySaveType       graph.NodeTypeID = "comfy/save"
)

// The node body is laid out in world units: the editor's port rows come first,
// then one row per widget at the canvas's density. The sample keeps its own
// measures because they are presentation choices, not kit tokens: a 24-high
// row, MetaSize text, and the full control in a popover.
const (
	comfyHeaderH    float32 = 30
	comfyPadX       float32 = 8
	comfyPortRow    float32 = 20
	comfyRowH       float32 = 24
	comfyRowGap     float32 = 2
	comfyTopGap     float32 = 6
	comfyBottom     float32 = 8
	comfyPreviewH   float32 = 96
	comfyPreviewGap float32 = 12
	comfyRowPadX    float32 = 6
	// comfyChipW is the interactive part of a row: the value and its
	// chevron. The caption on its left stays inert, so a press there never
	// opens a panel by accident.
	comfyChipW float32 = 104
	// comfyActionBox is the 24 box of an inline icon action, and
	// comfyActionGap its distance from the row's value chip.
	comfyActionBox float32 = 24
	comfyActionGap float32 = 4
	comfyPanelW    float32 = 240
	// comfyPromptEditorH is the text area the prompt row opens; the node
	// keeps only one line of it.
	comfyPromptEditorH float32 = 120
)

// comfyWidgetKey names one control inside one node. Values live in the sample,
// not the graph, so editing a prompt or a slider never rebuilds the canvas or
// takes the control's focus.
type comfyWidgetKey struct {
	node graph.NodeID
	key  string
}

// comfyPhase is one step of the presentation-only queue: the node that lights
// up, how long it stays lit, and whether the sampling progress bar runs.
type comfyPhase struct {
	node     graph.NodeID
	duration time.Duration
	sampling bool
}

type comfyDemo struct {
	*nodeDemo
	nums  map[comfyWidgetKey]*ui.Signal[float64]
	texts map[comfyWidgetKey]*ui.Signal[string]
	picks map[comfyWidgetKey]*ui.Signal[string]
	// opens holds each row's popover state. One row opens at a time, as a
	// panel anchored to the row that asked for it.
	opens    map[comfyWidgetKey]*ui.Signal[bool]
	rt       graph.Runtime
	phases   []comfyPhase
	run      *ui.Signal[int]
	progress *ui.Signal[float64]
	runToken int
	running  bool
	ctx      *ui.Context
}

// comfyNodeH is a node's height: the header, its port rows, one compact row
// per widget and the body's bottom inset.
func comfyNodeH(ports, rows int) float64 {
	h := comfyHeaderH + float32(ports)*comfyPortRow + comfyBottom
	if rows > 0 {
		h += comfyTopGap + float32(rows)*comfyRowH + float32(rows-1)*comfyRowGap
	}
	return float64(h)
}

func newComfyDemo(gal *gallery) *comfyDemo {
	r := graph.NewRegistry()
	for _, t := range []graph.DataType{
		{ID: comfyModel, Name: "MODEL"},
		{ID: comfyClip, Name: "CLIP"},
		{ID: comfyVAE, Name: "VAE"},
		{ID: comfyCond, Name: "CONDITIONING"},
		{ID: comfyLat, Name: "LATENT"},
		{ID: comfyImage, Name: "IMAGE"},
	} {
		r.RegisterType(t)
	}
	// Port labels are drawn inside the node, so they read as ComfyUI's own
	// lower-case socket names.
	port := func(key, name string, t graph.DataTypeID, required bool) graph.PortSpec {
		return graph.PortSpec{Key: key, Name: name, DataType: t, Required: required}
	}
	register := func(t graph.NodeType, size graph.Size) {
		t.Version = 1
		t.Size = size
		r.RegisterNode(t)
	}
	register(graph.NodeType{
		ID: comfyCheckpointType, Name: "Load Checkpoint", Category: "loaders",
		Outputs: []graph.PortSpec{
			port("model", "MODEL", comfyModel, false),
			port("clip", "CLIP", comfyClip, false),
			port("vae", "VAE", comfyVAE, false),
		},
	}, graph.Sz(250, comfyNodeH(3, 1)))
	register(graph.NodeType{
		ID: comfyCLIPType, Name: "CLIP Text Encode", Category: "conditioning",
		Inputs:  []graph.PortSpec{port("clip", "clip", comfyClip, true)},
		Outputs: []graph.PortSpec{port("conditioning", "CONDITIONING", comfyCond, false)},
	}, graph.Sz(270, comfyNodeH(1, 1)))
	register(graph.NodeType{
		ID: comfyLatentType, Name: "Empty Latent Image", Category: "latent",
		Outputs: []graph.PortSpec{port("latent", "LATENT", comfyLat, false)},
	}, graph.Sz(250, comfyNodeH(1, 3)))
	register(graph.NodeType{
		ID: comfySamplerType, Name: "KSampler", Category: "sampling",
		Inputs: []graph.PortSpec{
			port("model", "model", comfyModel, true),
			port("positive", "positive", comfyCond, true),
			port("negative", "negative", comfyCond, true),
			port("latent_image", "latent_image", comfyLat, true),
		},
		Outputs: []graph.PortSpec{port("latent", "LATENT", comfyLat, false)},
	}, graph.Sz(290, comfyNodeH(4, 7)))
	register(graph.NodeType{
		ID: comfyVAEDecodeType, Name: "VAE Decode", Category: "vae",
		Inputs: []graph.PortSpec{
			port("samples", "samples", comfyLat, true),
			port("vae", "vae", comfyVAE, true),
		},
		Outputs: []graph.PortSpec{port("image", "IMAGE", comfyImage, false)},
	}, graph.Sz(210, comfyNodeH(2, 0)))
	register(graph.NodeType{
		ID: comfySaveType, Name: "Save Image", Category: "image",
		Inputs: []graph.PortSpec{port("images", "images", comfyImage, true)},
	}, graph.Sz(270, comfyNodeH(1, 1)+float64(comfyPreviewH+comfyPreviewGap)))

	g := graph.New()
	// A diffusion workflow feeds forward; a wire back would close a cycle the
	// canvas refuses, as ComfyUI does.
	g.SetRules(graph.Rules{Acyclic: true})

	add := func(t graph.NodeTypeID, title string, x, y float64, data map[string]any) *graph.Node {
		n := addNode(g, r, t, graph.Pt(x, y))
		n.Title = title
		for k, v := range data {
			n.Data[k] = v
		}
		return n
	}
	checkpoint := add(comfyCheckpointType, "Load Checkpoint", 40, 160, map[string]any{
		"ckpt": "sd_xl_base_1.0.safetensors",
	})
	positive := add(comfyCLIPType, "Positive Prompt", 350, 56, map[string]any{
		"text": "cozy cabin in a snowy pine forest at dusk, warm window light, cinematic",
	})
	negative := add(comfyCLIPType, "Negative Prompt", 350, 180, map[string]any{
		"text": "blurry, lowres, watermark, text",
	})
	latent := add(comfyLatentType, "Empty Latent Image", 40, 320, map[string]any{
		"width": 1024.0, "height": 1024.0, "batch": 1.0,
	})
	sampler := add(comfySamplerType, "KSampler", 680, 160, map[string]any{
		"seed": 123456789.0, "after": "randomize",
		"steps": 25.0, "cfg": 7.0, "denoise": 1.0,
		"sampler": "euler", "scheduler": "normal",
	})
	decode := add(comfyVAEDecodeType, "VAE Decode", 1030, 160, nil)
	save := add(comfySaveType, "Save Image", 1030, 260, map[string]any{
		"filename": "ComfyUI",
	})

	connect(g, r, checkpoint, "model", sampler, "model")
	connect(g, r, checkpoint, "clip", positive, "clip")
	connect(g, r, checkpoint, "clip", negative, "clip")
	connect(g, r, checkpoint, "vae", decode, "vae")
	connect(g, r, positive, "conditioning", sampler, "positive")
	connect(g, r, negative, "conditioning", sampler, "negative")
	connect(g, r, latent, "latent", sampler, "latent_image")
	connect(g, r, sampler, "latent", decode, "samples")
	connect(g, r, decode, "image", save, "images")

	// The groups carry the colored frames ComfyUI uses to keep a workflow
	// legible. Membership is the model's; the rectangles are the sample's
	// layout choice. GroupNodes measured the nodes, so the frame is replaced
	// here before the editor ever projects the graph.
	group := func(ids []graph.NodeID, title, color string, rect graph.Rect) {
		gr := g.GroupNodes(ids, title, r)
		if gr == nil {
			return
		}
		gr.Rect = rect
		gr.Color = color
	}
	group([]graph.NodeID{checkpoint.ID, latent.ID}, "加载模型", "loader",
		graph.Rect{X: 20, Y: 124, W: 290, H: 352})
	group([]graph.NodeID{positive.ID, negative.ID}, "提示词", "conditioning",
		graph.Rect{X: 330, Y: 20, W: 310, H: 270})
	group([]graph.NodeID{sampler.ID}, "采样", "sampling",
		graph.Rect{X: 660, Y: 124, W: 330, H: 364})
	group([]graph.NodeID{decode.ID, save.ID}, "解码与保存", "image",
		graph.Rect{X: 1010, Y: 124, W: 310, H: 350})

	g.AddAnnotation(&graph.Annotation{
		Text: "SDXL 文生图 · 双击空白搜索节点，从端口拖到空白继续搜索并自动连接。",
		Rect: graph.Rect{X: 30, Y: 8, W: 280, H: 78},
	})

	st := vui.NewNodeEditorState()
	st.Selection.AddNode(sampler.ID)
	// Open on a framing that shows the whole workflow in the wide canvas the
	// page now spans; Fit in the canvas band reframes it on demand.
	st.View = graph.Fit(g.Bounds(r), gal.nodeCanvasGuess(), 40, 0.2, 2)

	d := &comfyDemo{
		nodeDemo: &nodeDemo{g: g, reg: r, st: st, sel: ui.NewSignal(sampler.ID)},
		nums:     map[comfyWidgetKey]*ui.Signal[float64]{},
		texts:    map[comfyWidgetKey]*ui.Signal[string]{},
		picks:    map[comfyWidgetKey]*ui.Signal[string]{},
		opens:    map[comfyWidgetKey]*ui.Signal[bool]{},
		run:      ui.NewSignal(-1),
		progress: ui.NewSignal(0.0),
	}
	order := []comfyPhase{
		{node: checkpoint.ID, duration: 420 * time.Millisecond},
		{node: positive.ID, duration: 300 * time.Millisecond},
		{node: negative.ID, duration: 300 * time.Millisecond},
		{node: latent.ID, duration: 300 * time.Millisecond},
		{node: sampler.ID, duration: 1200 * time.Millisecond, sampling: true},
		{node: decode.ID, duration: 420 * time.Millisecond},
		{node: save.ID, duration: 500 * time.Millisecond},
	}
	d.phases = order
	return d
}

func drawComfyGraph(g *gallery) {
	if g.comfy == nil {
		g.comfy = newComfyDemo(g)
	}
	d := g.comfy
	tk := theme.Of()
	renderer := func(p *ui.Painter, view vui.NodeView) { drawComfyBody(p, view, d) }
	decorator := func(p *ui.Painter, view vui.NodeView) { tintComfyHeader(p, view) }
	edge := func(p *ui.Painter, view vui.EdgeView) { drawComfyEdge(p, view) }
	all := map[graph.NodeTypeID]vui.NodeRenderer{
		comfyCheckpointType: renderer, comfyCLIPType: renderer,
		comfyLatentType: renderer, comfySamplerType: renderer,
		comfyVAEDecodeType: renderer, comfySaveType: renderer,
	}
	widgets := map[graph.NodeTypeID]vui.NodeWidgets{
		comfyCheckpointType: d.widgets, comfyCLIPType: d.widgets,
		comfyLatentType: d.widgets, comfySamplerType: d.widgets,
		comfyVAEDecodeType: d.widgets, comfySaveType: d.widgets,
	}
	decorators := map[graph.NodeTypeID]vui.NodeDecorator{
		comfyCheckpointType: decorator, comfyCLIPType: decorator,
		comfyLatentType: decorator, comfySamplerType: decorator,
		comfyVAEDecodeType: decorator, comfySaveType: decorator,
	}
	drawNodeCanvas(nodeCanvas{
		g:        g,
		demo:     d.nodeDemo,
		label:    "ComfyUI 风格文生图工作流",
		bg:       g.comfyBg,
		editable: true,
		behavior: vui.NodeEditorBehavior{
			ZoomOnWheel:   true,
			AutoPan:       true,
			RaiseOnSelect: true,
			AddSearch:     true,
			// Keep the parameters mounted past the kit's default cut-off:
			// a small window frames the whole workflow lower than 50%, and
			// an empty slab reads worse than a tiny control.
			WidgetMinZoom: 0.3,
			Links: vui.NodeEditorLinkOptions{
				PaletteOnEmpty: true,
				FilterPalette:  true,
				AutoConnect:    true,
				DragFromInput:  true,
				DetachOnEmpty:  true,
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
				Copy:     "复制",
				Cut:      "剪切",
				Delete:   "删除",
				Collapse: "折叠",
				Expand:   "展开",
				Disable:  "禁用",
				Enable:   "启用",
				Bypass:   "绕过",
				Unbypass: "取消绕过",
				Group:    "编组",
				Ungroup:  "取消编组",
				Raise:    "置顶",
				Align:    "对齐",
				// 对齐子菜单按选中数量出现：两个节点才有子菜单，三个才有分布行。
				AlignLeft:              "左对齐",
				AlignCenter:            "水平居中",
				AlignRight:             "右对齐",
				AlignTop:               "顶部对齐",
				AlignMiddle:            "垂直居中",
				AlignBottom:            "底部对齐",
				DistributeHorizontally: "水平分布",
				DistributeVertically:   "垂直分布",
				Bundle:                 "打扎带",
				Unbundle:               "解扎带",
			},
		},
		runtime:    &d.rt,
		renderers:  all,
		decorators: decorators,
		widgets:    widgets,
		edge:       edge,
		typeColors: map[graph.DataTypeID]style.Color{
			comfyModel: style.Hex("#B39DDB"),
			comfyClip:  style.Hex("#FFD54F"),
			comfyVAE:   style.Hex("#FF8A80"),
			comfyCond:  style.Hex("#FFB74D"),
			comfyLat:   style.Hex("#F48FB1"),
			comfyImage: style.Hex("#64B5F6"),
		},
		groupColors: map[string]style.Color{
			"loader":       style.Hex("#5C7FA6"),
			"conditioning": style.Hex("#B07A3F"),
			"sampling":     style.Hex("#5B6FB0"),
			"image":        style.Hex("#3F8A70"),
		},
		band: func() {
			vui.Lucide("workflow", 16, tk.TextSecondary).Style(style.AlignSelf(style.Center))
			ui.Text("ComfyUI").Style(style.FontSize(vui.BodySize), style.FontWeight(style.Weight(vui.FontWeightSemibold)), style.TextColor(tk.TextPrimary))
			vui.Badge("SDXL", vui.BadgeProps{})
			vui.Badge("文生图", vui.BadgeProps{Tone: vui.ToneSuccess})
		},
		actions: func() { d.queueButton() },
		hint:    func() string { return d.detail() },
	})
}

// queueButton draws the one action the sample adds to the shared band. While
// the presentation runs it shows the step and refuses a second press.
func (d *comfyDemo) queueButton() {
	ui.Dynamic(func() {
		step := d.run.Get()
		if step < 0 {
			vui.PrimaryButton("排队运行").OnClick(func() { d.queue() })
			return
		}
		label := fmt.Sprintf("运行中 %d/%d", step+1, len(d.phases))
		vui.SecondaryButton(label).Disabled(true)
	})
}

// queue plays the execution highlight. It changes only the runtime overlay,
// which is not saved in the graph and carries no execution: the goal is to
// show how a host marks the node and wires it is working on.
func (d *comfyDemo) queue() {
	if d.running {
		return
	}
	d.running = true
	d.runToken++
	d.ctx = ui.Current()
	d.rt.ClearRun()
	d.progress.Set(0)
	d.run.Set(0)
	d.st.Invalidate()
	d.step(d.runToken, 0)
}

func (d *comfyDemo) step(token, index int) {
	if token != d.runToken {
		return
	}
	if index >= len(d.phases) {
		// Hold the finished path for a beat, then clear it, as a run panel
		// settles after the last node.
		d.ctx.After(450*time.Millisecond, func() { d.finish(token) })
		return
	}
	phase := d.phases[index]
	d.rt.SetActiveNode(phase.node, true)
	for _, e := range d.incoming(phase.node) {
		d.rt.SetActiveEdge(e, true)
	}
	d.run.Set(index)
	d.st.Invalidate()
	if phase.sampling {
		const ticks = 10
		for i := 1; i <= ticks; i++ {
			tick, at := i, time.Duration(i)*phase.duration/ticks
			d.ctx.After(at, func() {
				if token != d.runToken {
					return
				}
				d.progress.Set(float64(tick) / ticks)
				d.st.Invalidate()
			})
		}
	}
	d.ctx.After(phase.duration, func() { d.step(token, index+1) })
}

func (d *comfyDemo) finish(token int) {
	if token != d.runToken {
		return
	}
	d.rt.ClearRun()
	d.progress.Set(0)
	d.run.Set(-1)
	d.running = false
	d.st.Invalidate()
}

// incoming lists the wires that enter a node, so a phase lights the path that
// feeds it.
func (d *comfyDemo) incoming(id graph.NodeID) []graph.EdgeID {
	var out []graph.EdgeID
	for _, e := range d.g.EdgesOfNode(id) {
		if p := d.g.Port(e.To); p != nil && p.Node == id {
			out = append(out, e.ID)
		}
	}
	return out
}

// detail reports the selected node the way a queue panel summarises one, and
// otherwise spells out the gestures the sample enables.
func (d *comfyDemo) detail() string {
	n := d.g.Node(d.sel.Get())
	if n == nil {
		return "双击空白搜索节点；右键节点、连线或组打开菜单；从端口拖到空白继续搜索并自动连接；数字左右拖动改值。队列只演示执行高亮。"
	}
	line := n.Title
	if def, ok := d.reg.Node(n.Type); ok && def.Category != "" {
		line += " · " + def.Category
	}
	switch n.Type {
	case comfySamplerType:
		return fmt.Sprintf("%s · seed %.0f · steps %.0f · cfg %.1f · %s/%s",
			line,
			d.number(n, "seed", 123456789).Get(),
			d.number(n, "steps", 25).Get(),
			d.number(n, "cfg", 7).Get(),
			d.pick(n, "sampler", "euler").Get(),
			d.pick(n, "scheduler", "normal").Get(),
		)
	case comfyLatentType:
		return fmt.Sprintf("%s · %.0f × %.0f · batch %.0f",
			line,
			d.number(n, "width", 1024).Get(),
			d.number(n, "height", 1024).Get(),
			d.number(n, "batch", 1).Get(),
		)
	}
	return line + " · 拖动节点排序，拖动端口连线，Delete 删除；右键连线加点，右键锚点删点。"
}

// number returns the sample's value for a numeric widget, creating it from the
// node's initial Data the first time the widget is built.
func (d *comfyDemo) number(n *graph.Node, key string, def float64) *ui.Signal[float64] {
	id := comfyWidgetKey{node: n.ID, key: key}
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

func (d *comfyDemo) text(n *graph.Node, key, def string) *ui.Signal[string] {
	id := comfyWidgetKey{node: n.ID, key: key}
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

func (d *comfyDemo) pick(n *graph.Node, key, def string) *ui.Signal[string] {
	id := comfyWidgetKey{node: n.ID, key: key}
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

// comfyTop is where the first widget row starts: below the port rows the
// editor paints inside the body.
func comfyTop(view vui.NodeView) float32 {
	rows := 0
	if view.Type != nil {
		rows = max(len(view.Type.Inputs), len(view.Type.Outputs))
	}
	return float32(rows)*comfyPortRow + comfyTopGap
}

func comfyInner(view vui.NodeView) float32 { return float32(view.Rect.W) - 2*comfyPadX }

// comfyRowCount is how many widget rows a node type lays out, which is also
// where the painted slots stop.
func comfyRowCount(t graph.NodeTypeID) int {
	switch t {
	case comfyCheckpointType, comfyCLIPType, comfySaveType:
		return 1
	case comfyLatentType:
		return 3
	case comfySamplerType:
		return 7
	}
	return 0
}

// comfyRowCaption names the parameter a row shows. The renderer paints it at
// the row's leading edge while the widget keeps the value at the trailing
// edge, so a parameter reads as a label and a reading at opposite ends of one
// row.
func comfyRowCaption(t graph.NodeTypeID, index int) string {
	switch t {
	case comfyCheckpointType:
		return "ckpt"
	case comfyCLIPType:
		return "prompt"
	case comfyLatentType:
		return [...]string{"width", "height", "batch_size"}[index]
	case comfySamplerType:
		switch index {
		case 0:
			return "seed"
		case 1:
			return "生成后"
		case 2:
			return "steps"
		case 3:
			return "cfg"
		case 4:
			return "sampler"
		case 5:
			return "scheduler"
		case 6:
			return "denoise"
		}
	case comfySaveType:
		return "filename"
	}
	return ""
}

// comfyRowAt is one widget row in body-local world units. The widgets and the
// painted captions share this geometry.
func comfyRowAt(view vui.NodeView, index int) graph.Rect {
	top, inner := comfyTop(view), comfyInner(view)
	h := comfyRowH
	y := top + float32(index)*(comfyRowH+comfyRowGap)
	if view.Node.Type == comfySaveType {
		y = top + comfyPreviewH + comfyPreviewGap
	}
	return graph.Rect{X: float64(comfyPadX), Y: float64(y), W: float64(inner), H: float64(h)}
}

// comfyChipAt is the interactive part of a row: the trailing value and its
// chevron. endInset leaves room for an inline action, as the sampler's seed
// row does for its reseed button.
func comfyChipAt(view vui.NodeView, index int, endInset float32) graph.Rect {
	row := comfyRowAt(view, index)
	return graph.Rect{
		X: row.X + row.W - float64(endInset) - float64(comfyChipW),
		Y: row.Y, W: float64(comfyChipW), H: row.H,
	}
}

// comfyActionAt is a row's trailing 24 box, where an inline action sits.
func comfyActionAt(view vui.NodeView, index int) graph.Rect {
	row := comfyRowAt(view, index)
	return graph.Rect{
		X: row.X + row.W - float64(comfyActionBox),
		Y: row.Y, W: float64(comfyActionBox), H: row.H,
	}
}

func (d *comfyDemo) widgets(view vui.NodeView) []vui.NodeWidget {
	n := view.Node
	if comfyRowCount(n.Type) == 0 {
		return nil
	}
	widget := func(key string, rect graph.Rect, build func() ui.Element) vui.NodeWidget {
		return vui.NodeWidget{Key: key, Rect: rect, Build: func(vui.NodeWidgetView) ui.Element { return build() }}
	}
	valueRow := func(i int, key, caption string, value func() string, panel func()) vui.NodeWidget {
		return widget(key, comfyChipAt(view, i, 0), func() ui.Element {
			return d.valueRow(n, key, caption, value, panel)
		})
	}
	number := func(i int, key, caption string, def, lo, hi, step float64, format func(float64) string) vui.NodeWidget {
		sig := d.number(n, key, def)
		return valueRow(i, key, caption, func() string { return format(sig.Get()) }, func() {
			comfyPanel(caption, func() {
				vui.ScrubLabel(sig, lo, hi, step, vui.ScrubLabelProps{
					Label: caption, Format: format, Width: comfyPanelW,
				})
			})
		})
	}
	selectRow := func(i int, key, caption string, sig *ui.Signal[string], options []vui.SelectOption[string]) vui.NodeWidget {
		return valueRow(i, key, caption, func() string { return comfyOptionLabel(sig.Get(), options) }, func() {
			comfyPanel(caption, func() {
				vui.Select(sig, options, vui.SelectProps{Width: comfyPanelW})
			})
		})
	}

	switch n.Type {
	case comfyCheckpointType:
		sel := d.pick(n, "ckpt", "sd_xl_base_1.0.safetensors")
		return []vui.NodeWidget{selectRow(0, "ckpt", "ckpt", sel, []vui.SelectOption[string]{
			{Value: "sd_xl_base_1.0.safetensors", Label: "sd_xl_base_1.0"},
			{Value: "sd_xl_refiner_1.0.safetensors", Label: "sd_xl_refiner_1.0"},
			{Value: "dreamshaper_8.safetensors", Label: "dreamshaper_8"},
		})}
	case comfyCLIPType:
		text := d.text(n, "text", "")
		return []vui.NodeWidget{valueRow(0, "text", "prompt", text.Get, func() {
			comfyPanel("prompt", func() {
				vui.TextArea(text, vui.TextAreaProps{Placeholder: "输入提示词"}).
					Style(style.Width(comfyPanelW), style.Height(comfyPromptEditorH))
			})
		})}
	case comfyLatentType:
		return []vui.NodeWidget{
			number(0, "width", "width", 1024, 64, 4096, 8, comfyWhole),
			number(1, "height", "height", 1024, 64, 4096, 8, comfyWhole),
			number(2, "batch", "batch_size", 1, 1, 16, 1, comfyWhole),
		}
	case comfySamplerType:
		seed := d.number(n, "seed", 123456789)
		after := d.pick(n, "after", "randomize")
		sampler := d.pick(n, "sampler", "euler")
		scheduler := d.pick(n, "scheduler", "normal")
		afterOptions := []vui.SelectOption[string]{
			{Value: "fixed", Label: "固定"},
			{Value: "randomize", Label: "随机"},
			{Value: "increment", Label: "递增"},
			{Value: "decrement", Label: "递减"},
		}
		samplerOptions := []vui.SelectOption[string]{
			{Value: "euler", Label: "euler"},
			{Value: "euler_ancestral", Label: "euler_ancestral"},
			{Value: "dpmpp_2m", Label: "dpmpp_2m"},
			{Value: "dpmpp_sde", Label: "dpmpp_sde"},
			{Value: "heun", Label: "heun"},
		}
		schedulerOptions := []vui.SelectOption[string]{
			{Value: "normal", Label: "normal"},
			{Value: "karras", Label: "karras"},
			{Value: "exponential", Label: "exponential"},
			{Value: "simple", Label: "simple"},
		}
		seedWidget := widget("seed", comfyChipAt(view, 0, comfyActionBox+comfyActionGap), func() ui.Element {
			return d.valueRow(n, "seed", "seed", func() string { return comfyWhole(seed.Get()) }, func() {
				comfyPanel("seed", func() {
					vui.ScrubLabel(seed, 0, 1e12, 1, vui.ScrubLabelProps{
						Label: "seed", Format: comfyWhole, Width: comfyPanelW,
					})
				})
			})
		})
		reseed := widget("reseed", comfyActionAt(view, 0), func() ui.Element {
			button := vui.ActionIcon(vui.Icon("refresh-cw"), vui.ActionIconProps{
				Size: vui.Small, Title: "换一个随机种子",
			})
			button.OnClick(func() { seed.Set(float64(rand.Int64N(1_000_000_000))) })
			return button
		})
		return []vui.NodeWidget{
			seedWidget, reseed,
			selectRow(1, "after", "生成后", after, afterOptions),
			number(2, "steps", "steps", 25, 1, 150, 1, comfyWhole),
			number(3, "cfg", "cfg", 7, 1, 30, 0.5, comfyTenth),
			selectRow(4, "sampler", "sampler", sampler, samplerOptions),
			selectRow(5, "scheduler", "scheduler", scheduler, schedulerOptions),
			number(6, "denoise", "denoise", 1, 0, 1, 0.01, comfyHundredth),
		}
	case comfySaveType:
		file := d.text(n, "filename", "ComfyUI")
		return []vui.NodeWidget{valueRow(0, "filename", "filename", file.Get, func() {
			comfyPanel("filename", func() {
				vui.Input(file, vui.InputProps{Placeholder: "文件名前缀"}).Style(style.Width(comfyPanelW))
			})
		})}
	}
	return nil
}

// comfyOptionLabel reads the short label of the selected value.
func comfyOptionLabel(value string, options []vui.SelectOption[string]) string {
	for _, o := range options {
		if o.Value == value {
			return o.Label
		}
	}
	return value
}

func (d *comfyDemo) openSignal(n *graph.Node, key string) *ui.Signal[bool] {
	id := comfyWidgetKey{node: n.ID, key: key}
	if s := d.opens[id]; s != nil {
		return s
	}
	s := ui.NewSignal(false)
	d.opens[id] = s
	return s
}

// toggleOpen opens one row's panel and closes any other, so two rows never
// leave two panels floating over the same node.
func (d *comfyDemo) toggleOpen(n *graph.Node, key string) {
	id := comfyWidgetKey{node: n.ID, key: key}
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

// valueRow is the interactive chip at the end of a row: the value, a chevron
// and the surface that appears only while the pointer rests on it or its panel
// is open. The caption beside it is painted by the renderer, so a press there
// stays the canvas's and never opens a panel by accident.
func (d *comfyDemo) valueRow(n *graph.Node, key, caption string, value func() string, panel func()) ui.Element {
	open := d.openSignal(n, key)
	row := ui.ButtonBase().Style(
		style.Width(style.Fill), style.Height(comfyRowH),
		style.PaddingX(comfyRowPadX), style.Gap(4),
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
			style.SingleLine(true), style.MinWidth(0),
			style.FontFeatures("tnum"), style.FontSize(vui.MetaSize),
			style.FixedLineHeight(vui.MetaLine), style.TextColor(theme.TextPrimary),
		)
		ui.Icon(vui.Icon("chevron-down")).Style(
			style.Width(12), style.Height(12), style.NoShrink(true),
			style.TextColor(theme.TextTertiary),
		).AccessHidden(true)
	})
	vui.Popover(row, open, vui.PopoverProps{Label: caption}, panel)
	return row
}

// comfyPanel is the popover's body: the row's name and the full-size control
// the node body has no room for.
func comfyPanel(caption string, control func()) {
	ui.Column().Style(style.Width(comfyPanelW), style.Gap(6)).Children(func() {
		ui.Text(caption).Style(
			style.FontSize(vui.MetaSize), style.FixedLineHeight(vui.MetaLine),
			style.TextColor(theme.TextTertiary),
		)
		control()
	})
}

func comfyWhole(v float64) string     { return fmt.Sprintf("%.0f", v) }
func comfyTenth(v float64) string     { return fmt.Sprintf("%.1f", v) }
func comfyHundredth(v float64) string { return fmt.Sprintf("%.2f", v) }

// comfyCategoryColor is the header tint of one node category. ComfyUI colors a
// node's title bar by what the node does, and the canvas keeps that cue.
func comfyCategoryColor(category string) (style.Color, bool) {
	switch category {
	case "loaders":
		return style.Hex("#5C7FA6"), true
	case "conditioning":
		return style.Hex("#B07A3F"), true
	case "latent":
		return style.Hex("#A0528C"), true
	case "sampling":
		return style.Hex("#5B6FB0"), true
	case "vae":
		return style.Hex("#A65252"), true
	case "image":
		return style.Hex("#3F8A70"), true
	}
	return style.Color{}, false
}

// tintComfyHeader lays the category color over the header the editor already
// painted. The title is painted after the decorator, so it stays on top.
func tintComfyHeader(p *ui.Painter, view vui.NodeView) {
	if view.Type == nil {
		return
	}
	col, ok := comfyCategoryColor(view.Type.Category)
	if !ok {
		return
	}
	tk := theme.OfPainter(p)
	if !tk.Dark {
		col = col.Alpha(0.28)
	} else {
		col = col.Alpha(0.72)
	}
	header := view.Header
	r := ui.Rect{X: float32(header.X), Y: float32(header.Y), W: float32(header.W), H: float32(header.H)}
	p.FillRadii(r, [4]float32{8, 8, 0, 0}, col)
}

// drawComfyBody paints the row captions and, for the sampler, the progress bar
// ComfyUI shows while a node runs, plus a small image preview on the save node.
// The rows carry no surface at rest; only the value chip lights under the
// pointer or its panel.
func drawComfyBody(p *ui.Painter, view vui.NodeView, d *comfyDemo) {
	body := view.Body
	if body.W <= 0 || body.H <= 0 {
		return
	}
	tk := theme.OfPainter(p)
	bodyX, bodyY := float32(body.X), float32(body.Y)
	size := float32(vui.MetaSize)
	for i := range comfyRowCount(view.Node.Type) {
		caption := comfyRowCaption(view.Node.Type, i)
		if caption == "" {
			continue
		}
		row := comfyRowAt(view, i)
		p.Text(p.ShapeText(caption, style.Of(style.FontSize(size)), 0),
			bodyX+float32(row.X)+comfyRowPadX, bodyY+float32(row.Y)+comfyRowH/2-size*0.62, tk.TextTertiary)
	}
	if view.Node.Type == comfySaveType {
		top, inner := comfyTop(view), comfyInner(view)
		drawComfyPreview(p, ui.Rect{
			X: bodyX + comfyPadX, Y: bodyY + top,
			W: inner, H: comfyPreviewH,
		})
	}
	if view.Node.Type == comfySamplerType && view.Runtime != nil && view.Runtime.ActiveNodes[view.Node.ID] {
		frac := float32(d.progress.Peek())
		if frac > 0 {
			track := ui.Rect{
				X: bodyX + 1, Y: bodyY + float32(body.H) - 5,
				W: float32(body.W) - 2, H: 4,
			}
			p.Fill(track, tk.FillSubtle, 2)
			fill := track
			fill.W *= frac
			p.Fill(fill, tk.Success, 2)
		}
	}
}

// drawComfyPreview paints a thumbnail-sized landscape in the save node: sky,
// moon, pines, snow and a lit cabin window. It is decoration the sample owns,
// in image colors rather than UI roles.
func drawComfyPreview(p *ui.Painter, r ui.Rect) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	const radius = 5
	p.Clip(r, radius, func() {
		p.Fill(r, style.Hex("#1B2A4A"), 0)
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H * 0.52}, style.Hex("#243A63"), 0)
		moon := r.H * 0.16
		p.Fill(ui.Rect{X: r.X + r.W*0.72, Y: r.Y + r.H*0.14, W: moon, H: moon}, style.Hex("#F2E9C9"), moon/2)
		// Two ridges of snow, then the dark pines along the far one.
		var far ui.Path
		far.MoveTo(r.X, r.Y+r.H*0.62)
		far.LineTo(r.X+r.W*0.24, r.Y+r.H*0.44)
		far.LineTo(r.X+r.W*0.46, r.Y+r.H*0.6)
		far.LineTo(r.X+r.W*0.7, r.Y+r.H*0.4)
		far.LineTo(r.X+r.W, r.Y+r.H*0.58)
		far.LineTo(r.X+r.W, r.Y+r.H)
		far.LineTo(r.X, r.Y+r.H)
		far.Close()
		p.FillPath(&far, style.Hex("#B7C6DB"))
		var near ui.Path
		near.MoveTo(r.X, r.Y+r.H*0.78)
		near.LineTo(r.X+r.W*0.3, r.Y+r.H*0.64)
		near.LineTo(r.X+r.W*0.62, r.Y+r.H*0.8)
		near.LineTo(r.X+r.W, r.Y+r.H*0.7)
		near.LineTo(r.X+r.W, r.Y+r.H)
		near.LineTo(r.X, r.Y+r.H)
		near.Close()
		p.FillPath(&near, style.Hex("#EDF1F7"))
		pine := func(x, base, h float32) {
			var t ui.Path
			t.MoveTo(x, base-h)
			t.LineTo(x-h*0.28, base)
			t.LineTo(x+h*0.28, base)
			t.Close()
			p.FillPath(&t, style.Hex("#2E4638"))
		}
		pine(r.X+r.W*0.12, r.Y+r.H*0.76, r.H*0.3)
		pine(r.X+r.W*0.2, r.Y+r.H*0.78, r.H*0.38)
		pine(r.X+r.W*0.86, r.Y+r.H*0.75, r.H*0.32)
		// The cabin: dark walls, a snow-covered roof and one warm window.
		cabin := ui.Rect{X: r.X + r.W*0.42, Y: r.Y + r.H*0.62, W: r.W * 0.2, H: r.H * 0.22}
		p.Fill(cabin, style.Hex("#4A3B33"), 1)
		var roof ui.Path
		roof.MoveTo(cabin.X-r.W*0.03, cabin.Y)
		roof.LineTo(cabin.X+cabin.W/2, cabin.Y-r.H*0.1)
		roof.LineTo(cabin.X+cabin.W+r.W*0.03, cabin.Y)
		roof.Close()
		p.FillPath(&roof, style.Hex("#F5F7FA"))
		win := ui.Rect{X: cabin.X + cabin.W*0.32, Y: cabin.Y + cabin.H*0.34, W: cabin.W * 0.3, H: cabin.H * 0.36}
		p.Fill(win, style.Hex("#FFC86B"), 1)
	})
	p.Border(r, style.Hex("#0E1626").Alpha(0.5), 1, radius)
}

// drawComfyEdge paints only the wire: ComfyUI has no arrowheads, so the type
// color and a soft underlay carry it. Hit-testing, selection and the run
// highlight still use the editor's logical path.
func drawComfyEdge(p *ui.Painter, view vui.EdgeView) {
	zoom := float32(view.Zoom)
	col := view.Color
	width := float32(2.4)
	if view.Active {
		width = 2.8
	}
	path := func() ui.Path {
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
	under := path()
	p.StrokePath(&under, (width+4)/zoom, col.Alpha(0.16))
	line := path()
	p.StrokePath(&line, width/zoom, col)
}
