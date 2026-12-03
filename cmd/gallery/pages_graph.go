package main

import (
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
	"github.com/vleny/vleny-ui/ui/graph"
)

// nodeDemo is the gallery's node editor sample. The graph, its registry and
// the editor's undo history live here, outside the library, which only
// projects the model it is handed.
type nodeDemo struct {
	g   *graph.Graph
	reg *graph.Registry
	st  *vui.NodeEditorState
}

func newNodeDemo() *nodeDemo {
	r := graph.NewRegistry()
	r.RegisterType(graph.DataType{ID: "number", Name: "Number"})
	r.RegisterNode(graph.NodeType{
		ID: "source", Name: "Source", Version: 1,
		Outputs: []graph.PortSpec{{Key: "out", Name: "Out", DataType: "number"}},
	})
	r.RegisterNode(graph.NodeType{
		ID: "add", Name: "Add", Version: 1,
		Inputs: []graph.PortSpec{
			{Key: "a", Name: "A", DataType: "number", Required: true},
			{Key: "b", Name: "B", DataType: "number", Required: true},
		},
		Outputs: []graph.PortSpec{{Key: "sum", Name: "Sum", DataType: "number"}},
	})
	r.RegisterNode(graph.NodeType{
		ID: "display", Name: "Display", Version: 1,
		Inputs: []graph.PortSpec{{Key: "value", Name: "Value", DataType: "number", Required: true}},
	})

	g := graph.New()
	must := func(n *graph.Node, err error) *graph.Node {
		if err != nil {
			panic(err)
		}
		return n
	}
	a := must(g.NewNode(r, "source", graph.Pt(40, 50)))
	b := must(g.NewNode(r, "source", graph.Pt(40, 210)))
	sum := must(g.NewNode(r, "add", graph.Pt(250, 130)))
	out := must(g.NewNode(r, "display", graph.Pt(470, 130)))
	connect := func(node *graph.Node, fromKey string, to *graph.Node, toKey string) {
		from, ok := g.PortByKey(node.ID, fromKey)
		if !ok {
			panic("missing source port")
		}
		toPort, ok := g.PortByKey(to.ID, toKey)
		if !ok {
			panic("missing target port")
		}
		if _, check := g.AddEdge(r, from.ID, toPort.ID); !check.Allowed {
			panic(check.Message)
		}
	}
	connect(a, "out", sum, "a")
	connect(b, "out", sum, "b")
	connect(sum, "sum", out, "value")
	return &nodeDemo{g: g, reg: r, st: vui.NewNodeEditorState()}
}

func drawNodeEditor(g *gallery, c *ui.Context) {
	if g.nodeDemo == nil {
		g.nodeDemo = newNodeDemo()
	}
	d := g.nodeDemo
	tk := theme.Of(c)
	ui.Column(c).Gap(12).Children(func() {
		ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
			if vui.SecondaryButton(c, "适应视图").Clicked() {
				d.st.Fit(d.g, d.reg)
			}
			if vui.SecondaryButton(c, "缩小").Clicked() {
				d.st.ZoomTo(d.st.View.Normalized().Zoom / 1.25)
			}
			if vui.SecondaryButton(c, "放大").Clicked() {
				d.st.ZoomTo(d.st.View.Normalized().Zoom * 1.25)
			}
			if vui.SecondaryButton(c, "撤销").Disabled(!d.st.CanUndo()).Clicked() {
				d.st.Undo()
			}
			if vui.SecondaryButton(c, "重做").Disabled(!d.st.CanRedo()).Clicked() {
				d.st.Redo()
			}
			if vui.SecondaryButton(c, "禁用所选").Clicked() {
				d.st.SetSelectionDisabled(true)
			}
			vui.Hint(c, "拖动节点、拖角缩放、从端口拉线、框选与滚轮缩放都由控件处理；触屏上单指拖动画布、双指缩放、双击空白添加节点。")
		})
		ui.Box(c).FillWidth().Height(540).Clip().
			Radius(tk.RadiusMD).Border(1, tk.Border).Children(func() {
			vui.NodeEditor(c, vui.NodeEditorProps{
				Graph: d.g, Registry: d.reg, State: d.st,
				Label: "节点画布", HideTypeNames: true,
				AddSearch: true, Resizable: true,
				Labels: vui.NodeEditorLabels{
					Placeholder:    "未知节点",
					Subgraph:       "子图",
					AddTitle:       "添加节点",
					AddPlaceholder: "搜索节点类型",
					AddEmpty:       "没有匹配的节点类型",
				},
			})
		})
	})
}
