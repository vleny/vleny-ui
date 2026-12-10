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
// typed, colored ports and wires; category-tinted headers; parameters inline
// in the node; a note and collapsible groups; search-to-add and drag-to-connect.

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
// then one row per widget. The sample keeps its own measures because they are
// presentation choices, not kit tokens.
const (
	comfyPadX        float32 = 10
	comfyPortRow     float32 = 20
	comfyRowH        float32 = 30
	comfyRowGap      float32 = 6
	comfyTopGap      float32 = 10
	comfyPreviewH    float32 = 110
	comfyReseedW     float32 = 32
	comfyAfterLabelW float32 = 84
	comfyPromptH     float32 = 96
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
	nums     map[comfyWidgetKey]*ui.Signal[float64]
	texts    map[comfyWidgetKey]*ui.Signal[string]
	picks    map[comfyWidgetKey]*ui.Signal[string]
	rt       graph.Runtime
	phases   []comfyPhase
	run      *ui.Signal[int]
	progress *ui.Signal[float64]
	runToken int
	running  bool
	ctx      *ui.Context
}

func newComfyDemo() *comfyDemo {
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
	}, graph.Sz(250, 144))
	register(graph.NodeType{
		ID: comfyCLIPType, Name: "CLIP Text Encode", Category: "conditioning",
		Inputs:  []graph.PortSpec{port("clip", "clip", comfyClip, true)},
		Outputs: []graph.PortSpec{port("conditioning", "CONDITIONING", comfyCond, false)},
	}, graph.Sz(270, 170))
	register(graph.NodeType{
		ID: comfyLatentType, Name: "Empty Latent Image", Category: "latent",
		Outputs: []graph.PortSpec{port("latent", "LATENT", comfyLat, false)},
	}, graph.Sz(250, 176))
	register(graph.NodeType{
		ID: comfySamplerType, Name: "KSampler", Category: "sampling",
		Inputs: []graph.PortSpec{
			port("model", "model", comfyModel, true),
			port("positive", "positive", comfyCond, true),
			port("negative", "negative", comfyCond, true),
			port("latent_image", "latent_image", comfyLat, true),
		},
		Outputs: []graph.PortSpec{port("latent", "LATENT", comfyLat, false)},
	}, graph.Sz(290, 380))
	register(graph.NodeType{
		ID: comfyVAEDecodeType, Name: "VAE Decode", Category: "vae",
		Inputs: []graph.PortSpec{
			port("samples", "samples", comfyLat, true),
			port("vae", "vae", comfyVAE, true),
		},
		Outputs: []graph.PortSpec{port("image", "IMAGE", comfyImage, false)},
	}, graph.Sz(210, 96))
	register(graph.NodeType{
		ID: comfySaveType, Name: "Save Image", Category: "image",
		Inputs: []graph.PortSpec{port("images", "images", comfyImage, true)},
	}, graph.Sz(270, 226))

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
	negative := add(comfyCLIPType, "Negative Prompt", 350, 252, map[string]any{
		"text": "blurry, lowres, watermark, text",
	})
	latent := add(comfyLatentType, "Empty Latent Image", 40, 356, map[string]any{
		"width": 1024.0, "height": 1024.0, "batch": 1.0,
	})
	sampler := add(comfySamplerType, "KSampler", 680, 160, map[string]any{
		"seed": 123456789.0, "after": "randomize",
		"steps": 25.0, "cfg": 7.0, "denoise": 1.0,
		"sampler": "euler", "scheduler": "normal",
	})
	decode := add(comfyVAEDecodeType, "VAE Decode", 1030, 160, nil)
	save := add(comfySaveType, "Save Image", 1030, 280, map[string]any{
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
		graph.Rect{X: 20, Y: 124, W: 290, H: 432})
	group([]graph.NodeID{positive.ID, negative.ID}, "提示词", "conditioning",
		graph.Rect{X: 330, Y: 20, W: 310, H: 426})
	group([]graph.NodeID{sampler.ID}, "采样", "sampling",
		graph.Rect{X: 660, Y: 124, W: 330, H: 440})
	group([]graph.NodeID{decode.ID, save.ID}, "解码与保存", "image",
		graph.Rect{X: 1010, Y: 124, W: 310, H: 406})

	g.AddAnnotation(&graph.Annotation{
		Text: "SDXL 文生图 · 双击空白搜索节点，从端口拖到空白继续搜索并自动连接。",
		Rect: graph.Rect{X: 30, Y: 8, W: 280, H: 78},
	})

	st := vui.NewNodeEditorState()
	st.Selection.AddNode(sampler.ID)
	// Open on a framing that shows the whole workflow in the wide canvas the
	// page now spans; Fit in the canvas band reframes it on demand.
	st.View = graph.Fit(g.Bounds(r), nodeCanvasGuess(), 40, 0.2, 2)

	d := &comfyDemo{
		nodeDemo: &nodeDemo{g: g, reg: r, st: st, sel: ui.NewSignal(sampler.ID)},
		nums:     map[comfyWidgetKey]*ui.Signal[float64]{},
		texts:    map[comfyWidgetKey]*ui.Signal[string]{},
		picks:    map[comfyWidgetKey]*ui.Signal[string]{},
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
		g.comfy = newComfyDemo()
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
		demo:     d.nodeDemo,
		label:    "ComfyUI 风格文生图工作流",
		bg:       g.comfyBg,
		editable: true,
		behavior: vui.NodeEditorBehavior{
			SnapToGrid:    true,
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
				Bundle:   "打扎带",
				Unbundle: "解扎带",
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
			d.number(n, "seed", 123456789, 0, 1e12, 1).Get(),
			d.number(n, "steps", 25, 1, 150, 1).Get(),
			d.number(n, "cfg", 7, 1, 30, 0.5).Get(),
			d.pick(n, "sampler", "euler").Get(),
			d.pick(n, "scheduler", "normal").Get(),
		)
	case comfyLatentType:
		return fmt.Sprintf("%s · %.0f × %.0f · batch %.0f",
			line,
			d.number(n, "width", 1024, 64, 4096, 8).Get(),
			d.number(n, "height", 1024, 64, 4096, 8).Get(),
			d.number(n, "batch", 1, 1, 16, 1).Get(),
		)
	}
	return line + " · 拖动节点排序，拖动端口连线，Delete 删除；右键连线加点，右键锚点删点。"
}

// number returns the sample's value for a numeric widget, creating it from the
// node's initial Data the first time the widget is built.
func (d *comfyDemo) number(n *graph.Node, key string, def, lo, hi, step float64) *ui.Signal[float64] {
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

// comfyRowCaption names the parameter a numeric row shows. The renderer paints
// it at the row's leading edge while the control keeps the value at the
// trailing edge, as ComfyUI lays a sampler's widgets out.
func comfyRowCaption(t graph.NodeTypeID, index int) string {
	switch t {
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
		case 6:
			return "denoise"
		}
	}
	return ""
}

// comfyRowAt is one widget row in body-local world units. The widgets and the
// painted slots share this geometry.
func comfyRowAt(view vui.NodeView, index int) graph.Rect {
	top, inner := comfyTop(view), comfyInner(view)
	h := float32(comfyRowH)
	y := top + float32(index)*(comfyRowH+comfyRowGap)
	if view.Node.Type == comfyCLIPType {
		h = comfyPromptH
	}
	if view.Node.Type == comfySaveType {
		y = top + comfyPreviewH + 12
	}
	return graph.Rect{X: float64(comfyPadX), Y: float64(y), W: float64(inner), H: float64(h)}
}

// comfyRows is the row geometry the widgets build against; the renderer loops
// over comfyRowAt instead, so a paint allocates nothing.
func comfyRows(view vui.NodeView) []graph.Rect {
	count := comfyRowCount(view.Node.Type)
	if count == 0 {
		return nil
	}
	rows := make([]graph.Rect, count)
	for i := range rows {
		rows[i] = comfyRowAt(view, i)
	}
	return rows
}

func (d *comfyDemo) widgets(view vui.NodeView) []vui.NodeWidget {
	n := view.Node
	rows := comfyRows(view)
	if len(rows) == 0 {
		return nil
	}
	at := func(i int) vui.NodeWidget {
		return vui.NodeWidget{Key: fmt.Sprintf("row-%d", i), Rect: rows[i]}
	}
	makeWidget := func(i int, key string, build func() ui.Element) vui.NodeWidget {
		w := at(i)
		w.Key = key
		w.Build = func(vui.NodeWidgetView) ui.Element { return build() }
		return w
	}
	number := func(i int, key, caption string, def, lo, hi, step float64, format func(float64) string, width float32) vui.NodeWidget {
		sig := d.number(n, key, def, lo, hi, step)
		return makeWidget(i, key, func() ui.Element {
			// The caption is painted on the row by the renderer; the control
			// carries only the value, right-aligned, so a parameter reads as a
			// label and a number at opposite ends of one field.
			return vui.ScrubLabel(sig, lo, hi, step, vui.ScrubLabelProps{
				Label: caption, Format: format, Width: width,
			}).Style(style.Justify(style.End))
		})
	}
	full := func(i int) float32 { return float32(rows[i].W) }

	switch n.Type {
	case comfyCheckpointType:
		sel := d.pick(n, "ckpt", "sd_xl_base_1.0.safetensors")
		return []vui.NodeWidget{makeWidget(0, "ckpt", func() ui.Element {
			return vui.Select(sel, []vui.SelectOption[string]{
				{Value: "sd_xl_base_1.0.safetensors", Label: "sd_xl_base_1.0"},
				{Value: "sd_xl_refiner_1.0.safetensors", Label: "sd_xl_refiner_1.0"},
				{Value: "dreamshaper_8.safetensors", Label: "dreamshaper_8"},
			}, vui.SelectProps{Width: full(0)})
		})}
	case comfyCLIPType:
		text := d.text(n, "text", "")
		return []vui.NodeWidget{makeWidget(0, "text", func() ui.Element {
			area := vui.TextArea(text, vui.TextAreaProps{Placeholder: "输入提示词"})
			return area.Style(style.Height(comfyPromptH))
		})}
	case comfyLatentType:
		return []vui.NodeWidget{
			number(0, "width", "width", 1024, 64, 4096, 8, comfyWhole, full(0)),
			number(1, "height", "height", 1024, 64, 4096, 8, comfyWhole, full(1)),
			number(2, "batch", "batch_size", 1, 1, 16, 1, comfyWhole, full(2)),
		}
	case comfySamplerType:
		seed := d.number(n, "seed", 123456789, 0, 1e12, 1)
		after := d.pick(n, "after", "randomize")
		sampler := d.pick(n, "sampler", "euler")
		scheduler := d.pick(n, "scheduler", "normal")
		reseed := makeWidget(0, "reseed", func() ui.Element {
			button := vui.IconButton(ui.ButtonBase(), vui.Icon("refresh-cw"), vui.ActionIconProps{Title: "换一个随机种子"})
			button.OnClick(func() { seed.Set(float64(rand.Int64N(1_000_000_000))) })
			return button
		})
		reseed.Rect = graph.Rect{
			X: rows[0].X + float64(full(0)-comfyReseedW),
			Y: rows[0].Y, W: float64(comfyReseedW), H: rows[0].H,
		}
		afterWidget := makeWidget(1, "after", func() ui.Element {
			return vui.Select(after, []vui.SelectOption[string]{
				{Value: "fixed", Label: "固定"},
				{Value: "randomize", Label: "随机"},
				{Value: "increment", Label: "递增"},
				{Value: "decrement", Label: "递减"},
			}, vui.SelectProps{Width: full(1) - comfyAfterLabelW})
		})
		afterWidget.Rect = graph.Rect{
			X: rows[1].X + float64(comfyAfterLabelW),
			Y: rows[1].Y, W: float64(full(1) - comfyAfterLabelW), H: rows[1].H,
		}
		seedWidget := number(0, "seed", "seed", 123456789, 0, 1e12, 1, comfyWhole,
			full(0)-comfyReseedW-comfyRowGap)
		return []vui.NodeWidget{
			seedWidget, reseed, afterWidget,
			number(2, "steps", "steps", 25, 1, 150, 1, comfyWhole, full(2)),
			number(3, "cfg", "cfg", 7, 1, 30, 0.5, comfyTenth, full(3)),
			makeWidget(4, "sampler", func() ui.Element {
				return vui.Select(sampler, []vui.SelectOption[string]{
					{Value: "euler", Label: "euler"},
					{Value: "euler_ancestral", Label: "euler_ancestral"},
					{Value: "dpmpp_2m", Label: "dpmpp_2m"},
					{Value: "dpmpp_sde", Label: "dpmpp_sde"},
					{Value: "heun", Label: "heun"},
				}, vui.SelectProps{Width: full(4)})
			}),
			makeWidget(5, "scheduler", func() ui.Element {
				return vui.Select(scheduler, []vui.SelectOption[string]{
					{Value: "normal", Label: "normal"},
					{Value: "karras", Label: "karras"},
					{Value: "exponential", Label: "exponential"},
					{Value: "simple", Label: "simple"},
				}, vui.SelectProps{Width: full(5)})
			}),
			number(6, "denoise", "denoise", 1, 0, 1, 0.01, comfyHundredth, full(6)),
		}
	case comfySaveType:
		file := d.text(n, "filename", "ComfyUI")
		return []vui.NodeWidget{makeWidget(0, "filename", func() ui.Element {
			return vui.Input(file, vui.InputProps{Placeholder: "文件名前缀"}).Element
		})}
	}
	return nil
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

// drawComfyBody paints the quiet widget slots and, for the sampler, the
// progress bar ComfyUI shows while a node runs, plus a small image preview on
// the save node.
func drawComfyBody(p *ui.Painter, view vui.NodeView, d *comfyDemo) {
	body := view.Body
	if body.W <= 0 || body.H <= 0 {
		return
	}
	tk := theme.OfPainter(p)
	bodyX, bodyY := float32(body.X), float32(body.Y)
	for i := range comfyRowCount(view.Node.Type) {
		row := comfyRowAt(view, i)
		r := ui.Rect{
			X: bodyX + float32(row.X), Y: bodyY + float32(row.Y),
			W: float32(row.W), H: float32(row.H),
		}
		p.Fill(r, tk.FillSubtle, 4)
	}
	size := float32(vui.MetaSize)
	for i := range comfyRowCount(view.Node.Type) {
		caption := comfyRowCaption(view.Node.Type, i)
		if caption == "" {
			continue
		}
		row := comfyRowAt(view, i)
		p.Text(p.ShapeText(caption, style.Of(style.FontSize(size)), 0),
			bodyX+float32(row.X)+4, bodyY+float32(row.Y)+comfyRowH/2-size*0.62, tk.TextTertiary)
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
