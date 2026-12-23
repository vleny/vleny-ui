---
title: "NodeEditor"
summary: "节点画布：绘制图、处理拖动与连线，编辑通过命令历史回写模型。"
entries:
  - "NodeEditor"
  - "NodeEditorProps"
  - "NodeEditorBehavior"
  - "NodeEditorStyle"
  - "NodeEditorLabels"
  - "NodeEditorMenuLabels"
  - "NodeRenderer"
  - "NodeDecorator"
  - "NodeWidget"
  - "NodeWidgets"
  - "NodeWidgetView"
  - "NodeView"
  - "NodePortView"
  - "EdgeView"
  - "EdgeRenderer"
  - "EdgeRoute"
  - "EdgeLabel"
  - "EdgeDash"
  - "EdgeDashResolver"
  - "EdgeMarker"
  - "EdgeMarkers"
  - "EdgeMarkerView"
  - "NodeEditorEdgeStyle"
  - "NodeEditorLinkOptions"
  - "NodeEditorLinkVisibility"
  - "NodeEditorBackground"
  - "NodeEditorBackgroundStyle"
  - "NodeEditorBackgroundColors"
  - "NodeEditorBackgroundRenderer"
  - "NodeEditorBackgroundView"
order: 0
source: "https://github.com/vleny/vleny-ui/blob/main/ui/nodeeditor.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#NodeEditor"
---

## 用法

`NodeEditor` 只做两件事：把 `ui/graph` 的模型投影成画面，把指针与键盘输入变成可撤销的命令。图、类型注册表、撤销历史与选中状态都由调用方持有；控件不保存业务数据，也不执行图。

### 最小接入

类型系统在 `graph.Registry` 里声明，图与注册表由调用方持有；`NewNode` 按类型声明创建节点与端口，`AddEdge` 走图规则。

```go title="types.go"
const (
	number graph.DataTypeID = "number"
	source graph.NodeTypeID = "demo/source"
	add    graph.NodeTypeID = "demo/add"
)

func demoRegistry() *graph.Registry {
	reg := graph.NewRegistry()
	reg.RegisterType(graph.DataType{ID: number, Name: "Number"})
	reg.RegisterNode(graph.NodeType{
		ID: source, Name: "Source", Category: "Input",
		Outputs: []graph.PortSpec{{Key: "out", Name: "Out", DataType: number}},
	})
	reg.RegisterNode(graph.NodeType{
		ID: add, Name: "Add", Category: "Math", Version: 1,
		Inputs: []graph.PortSpec{
			{Key: "a", Name: "A", DataType: number, Required: true},
			{Key: "b", Name: "B", DataType: number, Required: true},
		},
		Outputs: []graph.PortSpec{{Key: "sum", Name: "Sum", DataType: number}},
	})
	return reg
}
```

端口 `Key` 在节点内稳定，复制、粘贴与存档后都不变；输入端口默认只接一条线，输出默认不限，`Required` 只对输入有意义。`Version` 从 1 起；修改端口声明时递增它，并为旧版本注册 `NodeTypeMigration`，旧存档才不会被当成占位节点。`Category` 作为添加面板的次要文字与搜索词，模型不解释；`MaxConnections` 为零时按方向取默认值，用 `graph.MultiConnection` 显式放开。

```go title="document.go"
type document struct {
	g     *graph.Graph
	reg   *graph.Registry
	state *vui.NodeEditorState
	rev   *ui.Signal[uint64]
}

func mustNode(g *graph.Graph, reg *graph.Registry, id graph.NodeTypeID, p graph.Point) *graph.Node {
	n, err := g.NewNode(reg, id, p)
	if err != nil {
		panic(err) // 类型刚在本文件注册，失败是编程错误
	}
	return n
}

func newDocument() *document {
	reg := demoRegistry()
	g := graph.New()

	src := mustNode(g, reg, source, graph.Pt(40, 120))
	sum := mustNode(g, reg, add, graph.Pt(280, 100))
	srcOut, _ := g.PortByKey(src.ID, "out")
	sumIn, _ := g.PortByKey(sum.ID, "a")
	if _, check := g.AddEdge(reg, srcOut.ID, sumIn.ID); !check.Allowed {
		panic(check.Message)
	}

	state := vui.NewNodeEditorState()
	state.Selection.AddNode(sum.ID)
	return &document{g: g, reg: reg, state: state, rev: ui.NewSignal[uint64](0)}
}
```

节点的标题、尺寸与业务参数分别放在 `Title`、`Size` 与 `Data`。`Data` 是 `map[string]any`，模型不解释，适合放执行参数、状态或宿主自己的数据；它随节点一起存档。节点位置是世界坐标，与屏幕无关。初始化时直接改模型即可：还没有历史，也不需要刷新画布。

`NodeEditor` 的根元素是 `Width(Fill)` / `Height(Fill)`，父容器必须给出确定高度。放进会滚动的 `Column` 却不给高度时，画布会塌成零高。

```go title="view.go"
func (d *document) view() {
	ui.Box().
		Style(style.Width(style.Fill), style.Height(560), style.Overflow(style.Clip)).
		Children(func() {
			vui.NodeEditor(vui.NodeEditorProps{
				Graph: d.g, Registry: d.reg, State: d.state,
				AccessibleName: "节点图",
				Events: vui.NodeEditorEvents{
					OnChange: func(vui.NodeEditorChange) {
						d.rev.Set(d.rev.Peek() + 1)
					},
				},
			})
		})
}
```

视图函数只运行一次，`document` 应在外部创建并持有；在视图里 `newDocument()` 会让关闭再打开得到一张新图。`State` 为零值时控件会临时自建一个，但每次重建都会换新视图、丢掉视口与撤销；需要工具栏、快捷键或跨重建保留状态时，自己 `NewNodeEditorState()` 并始终传同一指针。

默认手势已经覆盖编辑：拖节点、拖端口连线、空白处拖框选、中键或右键拖动平移、`Space` + 左键拖动平移、`Ctrl/Cmd` + 滚轮缩放、`Delete` 删除、`Ctrl/Cmd+Z` 撤销。完整列表见[键盘与指针](#键盘与指针)。

### 工具栏与历史

画布自己处理快捷键，工具栏只是把同一批 `NodeEditorState` 方法暴露出来。按钮的可用态要在 `ui.Dynamic` 里按信号重建：视图体只运行一次，直接写 `Disabled(!st.CanUndo())` 会停在打开那一刻的值。

```go title="view.go"
func (d *document) toolbar() {
	ui.Dynamic(func() {
		d.rev.Get() // 任何一次提交后重算按钮
		ui.Row().Style(style.Gap(8)).Children(func() {
			vui.SecondaryButton("撤销").Disabled(!d.state.CanUndo()).OnClick(func() {
				d.state.Undo()
			})
			vui.SecondaryButton("重做").Disabled(!d.state.CanRedo()).OnClick(func() {
				d.state.Redo()
			})
			vui.SecondaryButton("适应视图").OnClick(func() {
				d.state.Fit(d.g, d.reg)
			})
			vui.SecondaryButton("框住选中").OnClick(func() {
				d.state.FitSelection(d.reg)
			})
			vui.SecondaryButton("水平居中").OnClick(func() {
				d.state.AlignSelection(vui.NodeEditorX, vui.NodeEditorAlignCenter)
			})
		})
	})
}
```

新增、删除、连接、移动、参数修改都由画布写进 `State.History`；`Undo` / `Redo` 直接驱动它。这些状态方法失败时返回 `false`，通常是因为 `ReadOnly`、选中数量不够或没有可撤销的步骤。

### 背景与外观

画布外观集中在 `Style`，编辑行为集中在 `Behavior`。背景零值是线网格，颜色取主题角色，跟随亮 / 暗外观：

```go title="view.go"
vui.NodeEditor(vui.NodeEditorProps{
	Graph: g, Registry: reg, State: st, AccessibleName: "节点图",
	Style: vui.NodeEditorStyle{
		Background: vui.NodeEditorBackground{
			Style: vui.NodeEditorBackgroundDots,
			Size:  24,
			// 可选：零值字段保持主题角色；LightDark 对让自定义配色也跟随亮 / 暗。
			Colors: vui.NodeEditorBackgroundColors{
				Minor: style.LightDark(style.Hex("#C8CDD4"), style.Hex("#4A4F57")),
			},
		},
	},
})
```

`Size` 是图案间距，也是 `Behavior.SnapToGrid` 的吸附步长。内置风格共用一套 LOD：屏幕间距太密时步长自动加倍，避免低缩放下画爆帧。

需要图片、渐变、等距或任意图案时，用 `Style.BackgroundRenderer` 接管整块画布。它拥有底色，运行时内置风格不再绘制：

```go title="view.go"
Style: vui.NodeEditorStyle{
	BackgroundRenderer: func(p *ui.Painter, v vui.NodeEditorBackgroundView) {
		p.Fill(v.Area, v.Theme.Canvas, 0)
		// v.Visible 是可见世界矩形；v.View.WorldToScreen 返回画布局部坐标，
		// 落到 Painter 上时再加上 v.Area.X / v.Area.Y。回调每帧运行一次，
		// 图片解码与布局不要放在这里。
	},
},
```

### 节点内控件

节点主体里的可编辑控件由 `Style.Widgets` 声明。控件本身是真实的 MyGo 元素，与画布同层并按视口缩放，因此自带焦点、IME、键盘与无障碍角色：

```go title="view.go"
Style: vui.NodeEditorStyle{
	Widgets: map[graph.NodeTypeID]vui.NodeWidgets{
		"blur": func(view vui.NodeView) []vui.NodeWidget {
			enabled := view.Node.Data["enabled"] == true
			return []vui.NodeWidget{{
				Key:  "enabled",
				Rect: graph.Rect{X: 12, Y: 12, W: 140, H: 24},
				Build: func(w vui.NodeWidgetView) ui.Element {
					box := vui.Checkbox(ui.NewSignal(enabled), "Enabled")
					box.OnClick(func() {
						next := !enabled
						w.State.Commit(
							graph.NewSetNodeData(w.Graph, view.Node.ID,
								map[string]any{"enabled": next}, "enabled", "Toggle enabled"),
							vui.NodeEditorChangeProperty, view.Node.ID)
					})
					return box
				},
			}}
		},
	},
},
```

`Rect` 用节点 body 的局部世界坐标：body 左上角是 `(0,0)`，随缩放一起放大。编辑器只构建视口内、未折叠且不是占位节点的控件；低于 `Behavior.WidgetMinZoom` 时整层隐藏，由 `NodeRenderer` 继续画摘要。

控件层有以下约定：

- `Key` 在节点内唯一且非空，决定焦点与本地状态；不要在键里拼随机值。
- `Build` 在挂载或重建时运行一次，必须便宜且不能阻塞；可变的本地状态放信号或节点 `Data`，不要只存在闭包里。
- 编辑走 `NodeEditorState.Commit`，与画布编辑共用一个撤销栈；`Commit` 不清理选中。
- `ReadOnly` 下控件仍然显示，输入整体被忽略；可用 `NodeWidgetView.ReadOnly` 改外观。
- 布局是调用方的事：编辑器只接受矩形，不自动排列；`Rect` 要避开端口行。
- 焦点在控件里时，画布快捷键让给控件，输入框里的 `Cmd/Ctrl+Z` 撤销文字而不是图。

节点主体放的是微控件，密度比常规表单高：行要小，完整控件留给浮层。

- 值行按 24 高排版。端口行由编辑器固定为 20，`Rect` 从端口行下方开始，不要和端口抢位置。
- 字号取 `MetaSize` / `MetaLine`（12/18），不要再往下缩。标签用弱色，读数用正文色并开等宽数字（`FontFeatures("tnum")`），值变化时行宽不跳。
- 静止不铺底色；`FillSubtle` 只在悬停或浮层打开时出现。选中用强调色描边或细条，不用整块填充。
- 视觉可以小，命中区不要低于 24；图标 16 就够，别把整行压窄。悬停、选中与禁用三态在 24 高下仍要单独校验对比。
- 只有读数与 chevron 那一块响应指针，整行不做命中区；标签不接点击，误触不会打开浮层，标签区的拖动仍是画布的。
- 需要选项列表、滑块或校验的编辑，点值块后用 `Popover` 放完整尺寸的 `Select` / `ScrubLabel` / `Input`；节点里只保留读数和一个 chevron。
- 同一节点同时只开一个浮层。浮层仍是窗口层，但取画布的缩放：面板按节点的同一比例绘制，并跟随锚定的行移动；行在节点里缩放时，面板与读数一起放大或缩小。
- 粗指针下不要照搬 24：按触屏行高放大，或只保留打开浮层的入口。

节点主体需要完全自绘时用 `Style.Renderers`；装饰器用 `Style.Decorators` 在内置边框、端口与 body 之后叠画头部、角标或端口外环。两者都在世界坐标下、在场景绘制中运行，只能画，不能回查元素或修改图。

```go title="view.go"
Style: vui.NodeEditorStyle{
	Renderers: map[graph.NodeTypeID]vui.NodeRenderer{
		"blur": func(p *ui.Painter, v vui.NodeView) {
			tk := theme.OfPainter(p)
			p.Text(p.ShapeText("Blur", style.Of(style.FontSize(vui.MetaSize)), 0),
				float32(v.Body.X)+12, float32(v.Body.Y)+10, tk.TextSecondary)
		},
	},
	HideTypeNames: true, // 默认主体不再重复类型名
},
```

### 连线外观

边的标签默认取 `Edge.Label`，画在曲线中点；用 `EdgeLabel` 可以把运行值拼进去，用 `EdgeRenderer` 可以整条自绘：

```go title="view.go"
vui.NodeEditor(vui.NodeEditorProps{
	Graph: g, Registry: reg, State: st, AccessibleName: "节点图",
	Style: vui.NodeEditorStyle{
		// 没有钩子时画 Edge.Label；这里演示换成调用方的运行值。
		EdgeLabel: func(v vui.EdgeView) string {
			if text, ok := values[v.Edge.ID]; ok {
				return text
			}
			return v.Edge.Label
		},
		// 正交连线：照抄 Color 与 Width，命中与选中仍按逻辑路径。
		EdgeRenderer: func(p *ui.Painter, v vui.EdgeView) {
			first, last := v.Path[0].P0, v.Path[len(v.Path)-1].P3
			px, py := float32(first.X), float32(first.Y)
			qx, qy := float32(last.X), float32(last.Y)
			midX := (px + qx) / 2
			var path ui.Path
			path.MoveTo(px, py)
			path.LineTo(midX, py)
			path.LineTo(midX, qy)
			path.LineTo(qx, qy)
			p.StrokePath(&path, v.Width/float32(v.Zoom), v.Color)
		},
	},
})
```

`Path` 的每段与端口中心都是世界坐标，painter 已在视图变换里，直接画即可。`Color` 与 `Width` 是默认连线此刻会用的值，数据类型色、禁用端点透明度、选中 / 悬停 / 运行态覆盖都已解析好；`Width` 以屏幕 DIP 计，除以 `Zoom` 才与默认线一样粗。命中、选中、悬停与框选仍按逻辑曲线，不受自绘形状影响。

只改虚实、不改形状时用 `Style.Dash`。它只描述外观，哪条边虚线、哪条边流动由调用方决定；零值或空 `Pattern` 画实线：

```go title="view.go"
// 模式只声明一次：钩子在每条可见边、每一帧都会运行。
var flowDash = []float32{6, 4}

Style: vui.NodeEditorStyle{
	Dash: func(v vui.EdgeView) vui.EdgeDash {
		if v.Active {
			return vui.EdgeDash{Pattern: flowDash, Speed: -12}
		}
		return vui.EdgeDash{}
	},
},
```

相位由绘制时钟计算，不写入图也不进入存档；窗口要求减弱动效时相位停住。设置 `EdgeRenderer` 后整条边由渲染器接管，`Dash` 不再生效。

### 右键菜单

宿主没有接 `Events.OnContextMenu` 时，鼠标右键与触屏长按会为命中实体打开一套内置菜单。每一行都调用 `NodeEditorState` 已有的公开方法，和快捷键走同一条命令历史；行文案全部来自 `NodeEditorLabels.Menu`，为空的行不出现，`AddAnchor`、`RemoveAnchor`、`FitGroup` 也参与这张菜单。

| 目标 | 行 |
| --- | --- |
| 节点 / 端口 | 复制、剪切、折叠 / 展开、禁用 / 启用、绕过 / 取消绕过、编组、取消编组、置顶、对齐（子菜单）、水平 / 垂直分布、删除 |
| 连线 | 添加锚点（默认开启，`Links.DisableReroute` 关闭）、移除锚点（右键落在锚点上）、打扎带 / 解扎带、删除 |
| 组 | 折叠 / 展开、收紧组框（`FitGroup`）、取消编组、删除 |
| 注释 | 删除 |
| 扎带 | 解扎带、删除 |

一组二选一的行按当前状态只出现一个：选中的节点全部折叠时显示「展开」，全部禁用时显示「启用」。对齐子菜单需要至少两个选中节点，编排「左 / 居中 / 右、上 / 居中 / 下」六行；分布行需要至少三个节点，直接放在菜单里而不是子菜单中，因为它们各自是一次完整的动作。右键同时把命中实体纳入选中：目标已在多选里就保留整组，否则清空后只选它，因此菜单动作和快捷键一样作用于整组选中。空白处仍弹添加节点面板（开启 `Behavior.AddSearch`）或宿主的创建菜单。

```go title="view.go"
vui.NodeEditor(vui.NodeEditorProps{
	Graph: g, Registry: reg, State: st,
	Labels: vui.NodeEditorLabels{
		AddAnchor:    "添加锚点",
		RemoveAnchor: "删除锚点",
		Menu: vui.NodeEditorMenuLabels{
			Copy: "复制", Cut: "剪切", Delete: "删除",
			Collapse: "折叠", Expand: "展开",
			Group: "编组", Ungroup: "取消编组", Raise: "置顶",
			Align: "对齐", AlignLeft: "左对齐", AlignCenter: "水平居中", AlignRight: "右对齐",
			AlignTop: "顶部对齐", AlignMiddle: "垂直居中", AlignBottom: "底部对齐",
			DistributeHorizontally: "水平分布", DistributeVertically: "垂直分布",
		},
	},
})
```

`Behavior.ReadOnly` 下不弹内置菜单。宿主接了自己的 `OnContextMenu` 后控件不再弹内置菜单，可以按 `Target` 与 `Screen` 自建；动作仍可调用 `NodeEditorState` 的方法。

### 连线锚点

锚点编辑默认开启（`Behavior.Links.DisableReroute` 可关闭）：双击连线插入锚点，拖动锚点改变走线，双击锚点删除；指针在连线上停留片刻后，指针处出现一个带加号的圆钮；指针停在圆钮上，按主题的提示延迟在圆钮上方显示 `Labels.AddAnchor` 的文案，点击即插入锚点。右键连线或锚点时，如果宿主没有接 `OnContextMenu`，内置菜单用 `Labels.AddAnchor` 加点、`Labels.RemoveAnchor` 删点。

锚点是连线的表现数据，存在 `graph.Edge.Points` 里，随边存档、复制粘贴；它只改变走线，不改连接关系，也不进入业务逻辑。宿主自己实现菜单时，从 `OnContextMenu` 的 `Target.Edge()` 与 `World` 取边和落点，调用 `State.AddEdgePoint(edge, at)` 加点；删点用 `State.RemoveEdgePoint(edge, index)`，索引取自 `Edge.Points`（可与 `World` 就近匹配）。文案与菜单样式都由宿主决定。

### 小地图

打开 `Behavior.Minimap` 后，画布右下角出现一张小地图：点击或拖动它，就把对应的世界点移到画布中心。它只改视图，不改图，所以 `ReadOnly` 下仍然可用。

### 添加节点

开启 `Behavior.AddSearch` 后，双击空白画布会打开按注册表列出的搜索面板。面板文案由 `Labels` 提供：

```go title="view.go"
vui.NodeEditor(vui.NodeEditorProps{
	Graph: g, Registry: reg, State: st,
	Behavior: vui.NodeEditorBehavior{AddSearch: true},
	Labels: vui.NodeEditorLabels{
		AddTitle:       "添加节点",
		AddPlaceholder: "搜索节点",
		AddEmpty:       "没有匹配的节点",
	},
})
```

面板条目来自 `Registry.NodeTypes()`：标题是 `NodeType.Name`（空时用 ID），次要文字是 `Category`；搜索忽略大小写、按词匹配。选中一条会在双击处的世界坐标插入节点，走 `AddNodeCommand` 与共用历史，并选中新节点。`ReadOnly` 或空注册表不打开面板。

从端口拉线到空白时，还可以让同一个面板接着连线：

```go title="view.go"
Behavior: vui.NodeEditorBehavior{
	AddSearch: true,
	Links: vui.NodeEditorLinkOptions{
		PaletteOnEmpty: true, // 连线落在空白时打开面板
		FilterPalette:  true, // 只列出有可接端口的类型
		AutoConnect:    true, // 选中后自动连到兼容端口
	},
},
```

需要自己的节点面板时，打开 `Links.CreateOnEmpty` 并接 `Events.OnCreateNodeMenu`；回调优先于内置面板，`NodeEditorCreate` 会给出落点的世界 / 屏幕坐标、源端口与被改接的旧边。右键空白处也走同一个回调。

在代码里新增节点同样要经过历史：节点先在克隆上创建，命令提交后再进入活动图。

```go title="commands.go"
func (d *document) addNode(id graph.NodeTypeID, at graph.Point) bool {
	staged := d.g.Clone()
	n, err := staged.NewNode(d.reg, id, at)
	if err != nil {
		return false
	}
	return d.state.Commit(graph.NewAddNode(staged, n.ID), vui.NodeEditorChangeAdd)
}
```

画布打开子图时，活动图是 `State.ActiveGraph()`；程序化新增要对它做同样的克隆与提交，而不是固定使用根图。

### 保存与读取

`graph.Encode` 写出版本化的 JSON，`graph.DecodeWith` 按注册表读回；字段与迁移规则见[存档格式](/components/graph/archive/)。保存完成后调用 `History.MarkSaved`，`Dirty()` 才会复位：

```go title="save.go"
func (d *document) save(path string) error {
	data, err := graph.Encode(d.g)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return err
	}
	d.state.History.MarkSaved()
	return nil
}

func openDocument(path string, reg *graph.Registry) (*document, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	g, err := graph.DecodeWith(data, graph.DecodeOptions{Registry: reg})
	if err != nil {
		return nil, err
	}
	return &document{g: g, reg: reg, state: vui.NewNodeEditorState(), rev: ui.NewSignal[uint64](0)}, nil
}
```

`Cmd/Ctrl+S` 会调用 `Events.OnSave`，保存动作由调用方执行。存档不包含选中、视口、撤销历史与运行态；这些都在 `NodeEditorState` 或 `graph.Runtime` 里。运行中换图时要重建画布（或把编辑器放进以图版本为 key 的 `ui.Dynamic`），因为 `NodeEditorProps` 在绑定时读取；复用同一个 `State` 时，控件会检测根图变化并清空选中。

## 键盘与指针

画布获得焦点后可直接使用这些手势与快捷键。指针为粗粒度（手机、平板）时另见[触屏](#触屏)。

| 操作 | 手势 |
| --- | --- |
| 移动选中实体 / 框选 | 拖动任一选中项；可同时移动节点、组框及其成员、注释与扎带 / 拖动空白 |
| 框选方向 | 从左向右只选完全落入选框的节点、注释与组框，选框是强调色实线；从右向左选与其相交的节点、注释与组框，选框转为绿色虚线；连线不分方向，经过即选中；扎带始终要求完全落入 |
| 连线 / 改接 | 从端口拖到端口；拖动边的目标端改接，`Links.DragFromInput` 可改为从输入端起线 |
| 追加或切换选中 | `Shift`、`Cmd` 或 `Ctrl` + 点击 |
| 平移 | 中键或右键拖动、`Space` + 左键拖动、滚轮；`ZoomOnWheel` 开时滚轮缩放，触控板两指仍平移 |
| 拖动到边缘自动滚屏 | `Behavior.AutoPan` 开时，拖动节点、连线、框选或缩放靠近画布边缘即自动滚动，不必松手 |
| 剪切连线 | `Behavior.CutWires` 开时，`Shift+Alt` + 拖动画布画剪切线，被穿过的连线松开即删；`Escape` 取消 |
| 推开节点 | `Behavior.PushItems` 开时，`Ctrl/Cmd+Shift` + 拖动空白画布：起点之后的节点沿拖动方向整体移动，为布局腾出空间；只移动节点，组框、注释与扎带不动；`Escape` 取消 |
| 缩放 | `Ctrl/Cmd/Alt` + 滚轮、双指捏合；`ZoomOnWheel` 开时普通鼠标滚轮也缩放 |
| 添加节点 / 清空选中 | 双击空白：`AddSearch` 开时打开面板，否则清空选中 |
| 打开节点回调 / 进入子图 | 双击节点或端口；`Behavior.DoubleClickEntersSubgraph` 时进入子图 |
| 右键菜单 | 空白优先 `OnCreateNodeMenu`，其次 `OnContextMenu`，再其次添加面板；实体优先 `OnContextMenu`，未设置时用内置菜单，没有可用行再回退 `OnCreateNodeMenu` |
| 折叠组 / 编辑注释 | 单击组标题前的 chevron，或双击组标题 / 双击注释 |
| 撤销 / 重做 | `Cmd/Ctrl+Z` / `Cmd/Ctrl+Shift+Z` 或 `Cmd/Ctrl+Y` |
| 全选 / 复制 / 剪切 / 粘贴 | `Cmd/Ctrl+A` / `C` / `X` / `V` |
| 删除选中 | `Delete` 或 `Backspace` |
| 成组 / 解组 | `Cmd/Ctrl+G` / `Cmd/Ctrl+Shift+G` |
| 收进子图 / 展开子图 | `Cmd/Ctrl+Alt+G` / `Cmd/Ctrl+Alt+Shift+G` |
| 打扎带 / 解扎带 | `Cmd/Ctrl+B` / `Cmd/Ctrl+Shift+B`；选中扎带时改为把选中的线加入 / 移出 |
| 适应全图 / 适应选中 | `Home`、`F` / `End`、`Shift+F` |
| 100% / 放大 / 缩小 | `Cmd/Ctrl+0` / `=` / `-` |
| 进入选中子图 | `Enter` |
| 微移节点 | 方向键（`Shift` 为十倍步长） |
| 取消手势 / 清空选中 | `Escape` |
| 保存 | `Cmd/Ctrl+S`（调用 `OnSave`） |

## 按任务查

| 场景 | 入口 |
| --- | --- |
| 只读查看或嵌入预览 | `Behavior.ReadOnly`；选中、平移、缩放与复制仍可用。 |
| 右下角总览 | `Behavior.Minimap`。 |
| 拖动吸附网格 | `Behavior.SnapToGrid`，步长取 `Style.Background.Size`。 |
| 改变节点尺寸 | `Behavior.DisableResizable`、`Behavior.MinNodeSize`；组框随 `DisableResizable`，注释用 `DisableResizableAnnotations`。 |
| 框选成组 / 圈出空组 | `NodeEditorState.GroupSelection()` / `BeginGroupRegion()`。 |
| 对齐、分布、置顶 | `AlignSelection`、`DistributeSelection`、`RaiseSelection`；内置右键菜单也有对应行。 |
| 收进子图 / 展开 | `CollapseSelection`、`ExpandSelection`、`EnterSubgraph`。 |
| 束起一组连线 / 增减成员 | `BundleSelection`、`UnbundleSelection`，或 `Cmd/Ctrl+B` / `Cmd/Ctrl+Shift+B`。 |
| 只显示相关连线 | `Behavior.LinkVisibility`：`NodeEditorLinkOnHover` 或 `NodeEditorLinkHidden`。 |
| 连线加点与改道 | 默认开启，`Links.DisableReroute` 关闭；悬停圆钮或右键菜单加点，转折点随边存档。 |
| 在连线上放控件 | `Style.EdgeMarkers`，与节点控件共用可见性与缩放规则。 |
| 按数据类型染色 | `Style.TypeColors`。 |
| 给组框上色 | `Group.Color` + `Style.GroupColors` 映射。 |
| 运行态高亮 | `NodeEditorProps.Runtime`，在渲染器里读 `NodeView.Runtime` / `EdgeView.Active`。 |
| 保存、读取、迁移 | `graph.Encode` / `DecodeWith`，见[存档格式](/components/graph/archive/)。 |
| 导出类型给其他框架 | `graph.EncodeCatalog`，见[类型目录](/components/graph/catalog/)。 |

## 常见问题

- **画布没有高度**：`NodeEditor` 根元素是 `Fill`，父容器必须给确定高度，否则整块塌成 0。
- **视图里新建图**：视图只运行一次；图、注册表与 state 要在外部持有。每次重建都换新 state 会丢掉视口、选中与撤销。
- **直接改字段**：`node.Position = ...` 这类写模型不会推进修订号；画布不知道要重建，历史也不记录。运行期修改走 `Commit` 或 `graph` 命令；确实直接写字段后调用 `RefreshGeometry()`，它只刷新投影，不补历史。
- **初始建图与可撤销编辑混在一起**：`NewNode` / `AddEdge` 直接改图，适合打开文档时建种子数据；打开后的新增、连接、删除要用命令。
- **`OnChange` 里做重活**：回调在 UI 线程同步执行，不要阻塞或长循环；只更新信号或标记脏。
- **在渲染器里回查元素**：`NodeRenderer`、`EdgeRenderer`、`Decorator`、`BackgroundRenderer` 都在绘制中运行，浮层退场的 ghost 会让捕获的元素过期；只画，不改图。
- **坐标空间混淆**：节点控件 `Rect` 是 body 局部世界坐标；渲染器拿到的是世界坐标；`BackgroundRenderer` 在屏幕坐标下运行。缩放、平移不会改写节点位置。
- **`NodeEditorProps` 变了却不重建**：`Behavior`、`Style`、`Graph`、`Registry` 在绑定时读取；切换主题用 `theme.Apply` 不必重建，但切换行为、样式或换图要重建画布。
- **空标签**：`Labels` 里的控件文案默认为空，库不补英文或中文；未知类型只画警告图标。
- **把运行态存进图**：`Runtime` 独立于存档，`Encode` 不写它；断点、活动节点与端口值不要塞进 `Node.Data`。
- **并发**：`Graph`、`Registry`、`NodeEditorState` 都不是并发安全的，一个图只在一个 UI 线程上编辑。


## 扎带

扎带把一组连线在一点束起，像电线被扎带收紧。一条扎带至少束两根线：只选一根线时 `BundleSelection` 什么都不做，右键菜单也不出打扎带一行。每条成员边按进入与离开的顺序分到扎带上的一个位置，在带内并排穿过，因此线束在扎带处与两侧都保持整齐，不会各自向外拱起。同一条边可以穿过多个扎带：两个扎带之间，成员边保持平行，并沿两个锚点的连线拉直，形成一段直带；两个锚点在同一水平线上时，中间就是一条水平线束。扎带是 `ui/graph` 里的独立实体 `graph.Bundle`，记录锚点、成员边和可选的标题与颜色；它只改连线走向，不改变连接关系。

```go title="view.go"
st.Selection.Clear()
st.Selection.AddEdge(edgeA.ID)
st.Selection.AddEdge(edgeB.ID)
// 选中边后按 Cmd+B，或从工具栏调用；锚点落在这些线最密、居中且避开节点与组框的位置。
st.BundleSelection("数据总线")
```

选中扎带后再 `Shift` 加选连线，`Cmd/Ctrl+B` 把这些线加入每一条选中的扎带；锚点、标题与颜色不变，已在其中的成员不会重复加入。`Cmd/Ctrl+Shift+B` 则把选中的线从这些扎带移出，其余成员与锚点不动；成员减到一根时整条扎带解除，剩下那根线保持连接，和删除一根成员线时一样。两步都经过历史，可撤销，并在 `OnChange` 中报告为 `NodeEditorChangeBundle`。

选中边但还没打扎带时，画布用虚线画出这些线将会变成的走线：每条线从端口拐进带上的自己的位置，再拐回端口，带身只是虚线轮廓；已经穿过其他扎带的线也按那些扎带的车道走，预览与按键后的实际走线一致。这样按键前就能看到哪些线会被扎在一起、按什么顺序并排、扎在哪里。同一组线在同一处已经有一条扎带时，`Cmd/Ctrl+B` 会被忽略并改为选中已有的扎带，因此这时不画预览；选中的线穿过扎带时，这些扎带会变色提示 `Cmd/Ctrl+Shift+B` 会撤掉它们。选中或悬停一条扎带时，它的成员边带一层淡色描边，解除前就知道会松开哪些线。

渲染出来的扎带本身是一个横跨线束的小扎带，可以点选、拖动，拖动时所有成员边跟着重新穿过新位置；带、头、尾巴整段都可点中，放大后不用瞄准中心。带宽横穿线束在锚点处的走向：成员线还穿过别的扎带时，取前后两个锚点的连线方向，所以同一段线束上的扎带互相平行、都垂直于线束；单独一条扎带没有相邻锚点，改取成员线在锚点处自己的走向，线弯了或锚点拖到弯处也保持垂直，不会按两端端口连线的角度斜着。拖拽只移动锚点，不提供手动旋转。删除键撤掉选中的扎带，所有增减与解除都只改变捆扎，连线保持连接。选中扎带后 `Selection.BundleIDs()` 能读到它，`OnSelectionChange` 也会报告。

`EdgeView.Bundle` 指向这条边沿行进方向遇到的第一个扎带（可能为空）；自绘 `EdgeRenderer` 可以据此换颜色或标记，但命中与选中仍按 `Path`。成员边的默认标签从路线中点挪到四分之三处，避免标签压住扎带。穿线的顺序按这条边在扎带两侧的位置排列，同向的线不会在带内交叉。

## 触屏

指针为粗粒度（手机、平板）或按下来自手指时，控件按手指而不是鼠标安排命中与手势：

- 单指从空白处拖动平移视图，不再框选；桌面上的空白拖动框选。
- 两指张开或收拢时以两指中点为轴缩放，并跟随中点平移。变换按手势开始时的视图累计计算，手指来回移动不会让画面漂移。
- 端口、连线与节点边缘的命中范围放大，拖动阈值也放大，轻触不会被当成拖动。
- 长按 500 毫秒等同右键：宿主接了 `OnContextMenu` 或 `OnCreateNodeMenu` 时交给宿主；两者都为空且开启 `Behavior.AddSearch` 时，在空白处长按直接打开添加面板。
- 手指在画布上移动时暂不绘制边标签与富文本注释，松开后恢复，把帧时间留给跟手的画面。
- 添加面板在粗粒度指针下每行高 44 DIP，搜索框同高，便于点选。

## 签名

```go title="func" sig
func NodeEditor(p NodeEditorProps) ui.Element
```

## 参数

`NodeEditorProps` 只保留文档与依赖，编辑行为放进 `Behavior`，外观与渲染钩子放进 `Style`。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Graph | *graph.Graph | 根图；为空时不画内容，也不接受编辑。 |
| Registry | *graph.Registry | 节点类型、端口类型、转换与迁移；为空时每个节点按占位方式绘制，连接规则放行。 |
| State | *NodeEditorState | 视图、选中、历史与剪贴板；为空时由控件持有。 |
| Runtime | *graph.Runtime | 运行态：活动节点与边、端口值、错误、断点、暂停与当前节点；除 `NodeEditorState.ToggleSelectionBreakpoints` 写断点外控件只读；调用方填写，不写入存档。 |
| Extra | any | 原样放进 `NodeView.Extra`，控件不读；渲染器用它取引擎状态或服务。 |
| AccessibleName | string | 画布的无障碍名称；空字符串不命名。 |
| Labels | NodeEditorLabels | 控件自绘的占位、子图、添加面板、连线菜单与组收紧按钮文案。 |
| Behavior | NodeEditorBehavior | 可选手势、只读、缩放上下限与小地图等编辑行为。 |
| Style | NodeEditorStyle | 背景、节点与连线渲染器、颜色覆盖与内联控件。 |
| Events | NodeEditorEvents | 选中、变更、诊断、右键、保存等回调，见[事件与覆盖层](/components/graph/events/)。 |

```go title="type" sig
type NodeEditorBehavior struct {
	ReadOnly                    bool
	SnapToGrid                  bool
	DisableSnapAlign            bool
	DisableResizable            bool
	DisableResizableAnnotations bool
	InlineTextEditing           bool
	RaiseOnSelect               bool
	Minimap                     bool
	EdgeStyle                   NodeEditorEdgeStyle
	Links                       NodeEditorLinkOptions
	LinkVisibility              NodeEditorLinkVisibility
	DoubleClickEntersSubgraph   bool
	AddSearch                   bool
	AutoPan                     bool
	CutWires                    bool
	PushItems                   bool
	MinNodeSize                 graph.Size
	MinZoom, MaxZoom            float64
	WidgetMinZoom               float64
}
```

| 字段 | 说明 |
| --- | --- |
| ReadOnly | 保留选中、平移与缩放，拒绝一切修改；悬停节点与端口不再显示编辑光标，端口也不画连接提示环。 |
| ZoomOnWheel | 普通鼠标刻度滚轮以指针为锚缩放；`Precise` 触控板滚动仍平移，`Shift` 与横向滚动平移，`Ctrl/Cmd/Alt` 始终缩放。零值关闭，滚轮默认平移。 |
| SnapToGrid | 拖动与缩放吸附网格；`Style.Background.Size` 为零时取 `nodeGridSize`。 |
| DisableSnapAlign | 关闭拖动时对其他节点边缘与中心的对齐参考线。 |
| DisableResizable | 关闭节点与组框的缩放。默认节点在悬停或单选、组在单选时显示四角与上下边中点手柄。 |
| DisableAutoFitGroups | 关闭组框自动扩容。默认在节点拖动、节点缩放或节点加入组时，在提交时把仍包含这些节点的组框扩大到成员外接范围（含标题栏与内边距）；只增不减，收紧仍用 `FitGroup`。 |
| DisableResizableAnnotations | 关闭注释缩放。默认单选注释时显示缩放框与手柄；与节点的 `Behavior.DisableResizable` 分开。 |
| InlineTextEditing | 双击注释或组标题时在画布上打开真实文本控件；关闭时只发对应的双击回调。 |
| RaiseOnSelect | 按下节点时把它的 `Z` 抬高到最上层；表现顺序修改，不进撤销历史。 |
| Minimap | 右下角显示小地图；点击或拖动平移视图，不编辑图。 |
| EdgeStyle | 连线走向：`NodeEditorEdgeBezier`（默认）、`NodeEditorEdgeStraight` 或 `NodeEditorEdgeStep`（直角折线：出端口水平、中段垂直、进目标水平）。 |
| Links | 连线手势选项：空白处创建、自动连接、类型过滤、从输入端起线、空拖删除与 reroute；零值保持原行为。 |
| LinkVisibility | 连线可见性：`NodeEditorLinkAlways`（默认）、`NodeEditorLinkOnHover` 或 `NodeEditorLinkHidden`；隐藏的线不画也不参与命中。 |
| DoubleClickEntersSubgraph | 双击子图宿主进入其定义；关闭时只触发 `OnNodeDoubleClick`。 |
| AddSearch | 双击空白画布打开搜索添加面板；默认关闭，双击只清空选中。 |
| AutoPan | 拖动节点、连线、框选、组区域或调整尺寸时，指针靠近画布边缘就向该方向滚动视口，离边缘越深滚动越快；离边 36 DIP 内生效，小画布自动收缩边距。默认关闭。 |
| CutWires | 开启后 `Shift+Alt` + 拖动画布画剪切线，松开时被穿过的连线一次性删除并进撤销历史；只删线，不动节点、组框与注释。默认关闭。 |
| PushItems | 开启后 `Ctrl/Cmd+Shift` + 拖动空白画布，起点之后的节点沿拖动方向整体推开或收拢，松开一次性进撤销历史；方向取位移较大的轴，`SnapToGrid` 时按网格取整。只移动节点，组框、注释与扎带不动，组框仍按默认规则扩容。默认关闭。 |
| MinNodeSize | 缩放的最小尺寸，世界单位；零值保留标题与所有端口行。 |
| MinZoom, MaxZoom | 缩放上下限；零值取令牌。 |
| WidgetMinZoom | 低于此缩放不构建内联控件；零值取令牌。 |

```go title="type" sig
type NodeEditorStyle struct {
	Background         NodeEditorBackground
	BackgroundRenderer NodeEditorBackgroundRenderer
	HideTypeNames      bool
	Renderers          map[graph.NodeTypeID]NodeRenderer
	DefaultRenderer    NodeRenderer
	Decorators         map[graph.NodeTypeID]NodeDecorator
	DefaultDecorator   NodeDecorator
	Widgets            map[graph.NodeTypeID]NodeWidgets
	DefaultWidgets     NodeWidgets
	EdgeMarkers        EdgeMarkers
	EdgeRoute          EdgeRoute
	EdgeRenderer       EdgeRenderer
	EdgeLabel          EdgeLabel
	Dash               EdgeDashResolver
	TypeColors         map[graph.DataTypeID]style.Color
	GroupColors        map[string]style.Color
}
```

| 字段 | 说明 |
| --- | --- |
| Background | 内置背景：风格、间距、格纸主格数与颜色覆盖；零值是线网格。 |
| BackgroundRenderer | 完全接管背景（含底色），优先于 `Background`。 |
| HideTypeNames | 默认节点主体不显示类型名。 |
| Renderers / DefaultRenderer | 按类型替换节点主体；没有条目或为 `nil` 时画默认主体。 |
| Decorators / DefaultDecorator | 在节点 chrome 上叠画头部、角标与端口装饰；只做绘制。 |
| Widgets / DefaultWidgets | 按类型在节点 body 里放真实控件。 |
| EdgeMarkers | 在可见连线上放可交互控件；与节点控件共用可见性、缩放与重建规则。 |
| EdgeRoute | 改写每条边在绘制、命中与标签前使用的路由；配合自绘形状弯开连线的渲染器。 |
| EdgeRenderer | 替换每条边的连线、箭头与标签；命中、选中与悬停按 `EdgeRoute` 的路由，未设置时为逻辑曲线。 |
| EdgeLabel | 解析默认中点标签的文本；为空时用 `Edge.Label`，返回空串不画。 |
| Dash | 默认连线的虚线与流动；零值或空 `Pattern` 画实线。 |
| TypeColors | 按数据类型覆盖端口与连线颜色。 |
| GroupColors | 把组的 `Color` 键映射到组框与标题栏的色调；控件不解释键本身。 |

### NodeEditorBackground

```go title="type" sig
type NodeEditorBackground struct {
	Style      NodeEditorBackgroundStyle
	Size       float64
	MajorEvery int
	Colors     NodeEditorBackgroundColors
}
```

`Style` 取 `NodeEditorBackgroundLines`（零值）、`NodeEditorBackgroundNone`、`NodeEditorBackgroundDots`、`NodeEditorBackgroundCross` 或 `NodeEditorBackgroundGraphPaper`。`Size` 是世界间距，零值取 `nodeGridSize`，同时作为吸附步长。`MajorEvery` 只作用于格纸风格，零值取 `nodeGridMajorEvery`。`Colors` 覆盖主题颜色。

### NodeEditorBackgroundColors

```go title="type" sig
type NodeEditorBackgroundColors struct {
	Fill  style.Color
	Minor style.Color
	Major style.Color
}
```

`Fill` 是底色，零值取主题的 canvas；`Minor` 是线、点或十字的颜色，零值取主题的 hairline；`Major` 是格纸粗线的颜色，零值取主题的 border。任一字段都可以传 `style.LightDark` 对，让自定义配色也分亮 / 暗。

### NodeEditorBackgroundView 与 NodeEditorBackgroundRenderer

```go title="type" sig
type NodeEditorBackgroundView struct {
	Area     ui.Rect
	Visible  graph.Rect
	View     graph.Viewport
	Theme    *theme.Tokens
	GridSize float64
	Size     graph.Size
}

type NodeEditorBackgroundRenderer func(p *ui.Painter, view NodeEditorBackgroundView)
```

渲染器在屏幕坐标下运行：`Area` 是画布矩形，`Visible` 是可见世界矩形，`View` 用来做世界与屏幕的换算，`Theme` 是当前亮 / 暗解析结果（只读快照）。它每帧运行一次，**必须便宜**，不能回查元素或修改图。非 `nil` 时控件不再画内置底色与图案。

### NodeEditorLabels

```go title="type" sig
type NodeEditorLabels struct {
	Placeholder    string
	Subgraph       string
	AddTitle       string
	AddPlaceholder string
	AddEmpty       string
	AddAnchor      string
	RemoveAnchor   string
	FitGroup       string
	Menu           NodeEditorMenuLabels
}
```

每个字段都可由调用方留空；空字符串表示不画那一行，控件不补英文或中文。`Placeholder` 标未知类型的节点，`Subgraph` 是折叠生成的子图标题。`AddTitle` 同时作添加面板的无障碍名，`AddPlaceholder` 是搜索框的占位，`AddEmpty` 在搜索没有命中时显示。`AddAnchor` 是右键连线的加点行，也是悬停加点圆钮的提示；`RemoveAnchor` 是右键锚点的删点行。`FitGroup` 同时作组标题栏收紧按钮的无障碍名、提示与组菜单的行。`Menu` 见下节。

### NodeEditorMenuLabels

```go title="type" sig
type NodeEditorMenuLabels struct {
	Copy                   string
	Cut                    string
	Delete                 string
	Collapse               string
	Expand                 string
	Disable                string
	Enable                 string
	Bypass                 string
	Unbypass               string
	Group                  string
	Ungroup                string
	Raise                  string
	Align                  string
	AlignLeft              string
	AlignCenter            string
	AlignRight             string
	AlignTop               string
	AlignMiddle            string
	AlignBottom            string
	DistributeHorizontally string
	DistributeVertically   string
	Bundle                 string
	Unbundle               string
}
```

内置右键菜单的行文案。一行只在文案非空且动作适用于命中实体时出现，所以可以只填自己需要的子集；`Copy`、`Cut`、`Delete` 操作整个选中，`Collapse` / `Expand`、`Disable` / `Enable`、`Bypass` / `Unbypass` 按当前状态二选一，`Bundle` / `Unbundle` 作用于选中的连线与扎带。`Align` 是子菜单标题，子菜单的六行是 `AlignLeft` / `AlignCenter` / `AlignRight` 与 `AlignTop` / `AlignMiddle` / `AlignBottom`，只作用于选中的节点；`DistributeHorizontally` / `DistributeVertically` 是排在菜单里的两行，分别等价于 `DistributeSelection(vui.NodeEditorX)` 与 `DistributeSelection(vui.NodeEditorY)`。全部留空且 `AddAnchor`、`RemoveAnchor`、`FitGroup` 也为空时不构建内置菜单。

### NodeRenderer

```go title="type" sig
type NodeRenderer func(p *ui.Painter, view NodeView)
```

渲染器在世界坐标下运行，`view.Rect`、`view.Body` 与端口中心都是世界单位。主体区域已经被裁剪；渲染器只画内容，不负责节点边框与端口。

渲染器决定节点里的运行态画成什么样。它读 `view.Runtime`，也可以读 `view.Extra` 或调用方自己的数据，用来画进度、指标等。

### EdgeView、EdgeRenderer 与 EdgeLabel

```go title="type" sig
type EdgeView struct {
	Edge             *graph.Edge
	Path             graph.Path
	From, To         *graph.Port
	FromNode, ToNode *graph.Node
	Bundle           *graph.Bundle
	Selected         bool
	Hovered          bool
	Active           bool
	Disabled         bool
	Color            style.Color
	Width            float32
	Zoom             float64
	Label            string
	Waypoints        []graph.Point
}

type EdgeRenderer func(p *ui.Painter, view EdgeView)
type EdgeRoute func(view EdgeView) graph.Path
type EdgeLabel func(view EdgeView) string
```

`Path` 的每段与端口中心都是世界坐标：painter 已在视图变换里，渲染器直接用这些值画，不需要再换算。`Color` 与 `Width` 是默认连线此刻会用的值——数据类型色、禁用端点透明度、选中 / 悬停 / 运行态覆盖都已解析好；自绘只改形状时照抄即可。`Width` 以屏幕 DIP 计，painter 在世界单位里，`Width / Zoom` 得到与默认线一致的屏幕粗细。`Label` 是解析后的文本：没有 `EdgeLabel` 时取 `Edge.Label`。`Waypoints` 是这条边的世界坐标转折点；`EdgeRenderer` 会替换连线本身，但编辑手柄仍由控件绘制。

`EdgeRenderer` 替换整条边的连线、箭头与默认标签。它在所有缩放都运行，需要分级显示时自己看 `Zoom`；命中、选中、悬停与框选仍用缓存的逻辑曲线，不受自绘形状影响；要让交互跟着自绘形状走，接上 `EdgeRoute`。接上渲染器时 `Label` 在所有缩放都是解析后的文本。`EdgeLabel` 不设置时默认画 `Edge.Label`；返回空串不画。只有默认标签受 LOD 限制：缩放低于 `nodeEdgeLODZoom` 时不解析，与连线的退化阈值一致。

`EdgeRoute` 在布局时改写连线的路由。它拿到默认连线会用的 `EdgeView`，`Path` 是编辑器已算好的路由（端口、折叠端与转折点都已并入），返回的路径替换它；返回 `nil` 保持默认。之后绘制、命中、悬停、选中、标签与连线上的 inline 控件都沿返回的路径工作，所以把连线从端口弯开的自绘渲染器，交互也落在用户看到的线上。

它只改线，不改端口：端口点、端口悬停环和拖线起点仍在端口中心。经过束线的边不调用回调、保持编辑器路由，保证成员的 lane 对齐；转折点手柄只在返回路径经过该点时显示和命中，仍要加点 / 拖点的宿主应让路由穿过 `View.Waypoints`。整图适应视图会并上已绘制路由的边界，不会被弯出节点范围的线裁掉。路由随布局缓存，回调拿到的 `EdgeView` 是布局时的快照，选中、悬停与缩放都不会让它重算；换回调后要调用 `NodeEditorState.RefreshGeometry`。回调要保持便宜。

### EdgeDash

```go title="type" sig
type EdgeDash struct {
	Pattern []float32
	Speed   float32
	Offset  float32
}

type EdgeDashResolver func(view EdgeView) EdgeDash

// NodeEditorProps.Style.Dash
Dash EdgeDashResolver
```

`Dash` 只描述默认连线的外观，不解释原因：哪条边虚线、哪条边流动，由调用方按自己的语义决定，可以是执行引擎的运行态、选中、校验结果，或 `Extra` 里的任意状态。返回零值或空 `Pattern` 画实线。`Pattern` 是交替的实线与空隙长度，`Offset` 是相位，`Speed` 是每秒推进的 DIP 数，符号决定方向；三者都按屏幕 DIP 计，缩放时观感不变。

当至少一条可见边的 `Pattern` 全为正、`Speed` 非零时，编辑器按固定帧率请求重绘，不做逐边状态；窗口要求减弱动效时相位停住，也不再请求帧。`Pattern` 为空或含非正长度时按实线画，只有 `Speed` 不产生动画。相位由绘制时钟计算，虚线本身不写入图、不进入存档。设置 `EdgeRenderer` 后整条边由渲染器接管，`Dash` 不生效。

```go title="view.go"
// 模式只声明一次：钩子在每条可见边、每一帧都会运行。
var flowDash = []float32{6, 4}

vui.NodeEditor(vui.NodeEditorProps{
	Graph: g, Registry: reg, State: st, AccessibleName: "节点图",
	Style: vui.NodeEditorStyle{
		// 运行态只是这里的一种用法，换成任何宿主状态都可以。
		Dash: func(v vui.EdgeView) vui.EdgeDash {
			if v.Active {
				return vui.EdgeDash{Pattern: flowDash, Speed: -12}
			}
			return vui.EdgeDash{}
		},
	},
})
```

### NodeView 与 NodePortView

```go title="type" sig
type NodeView struct {
	Node        *graph.Node
	Rect, Header, Body graph.Rect
	Ports       []NodePortView
	Selected    bool
	Collapsed   bool
	Disabled    bool
	Placeholder bool
	Runtime     *graph.Runtime
	Labels      NodeEditorLabels
	Type        *graph.NodeType
	PortValues  map[graph.PortID]any
	Extra       any
}

type NodePortView struct {
	Port      *graph.Port
	Center    graph.Point
	Connected bool
	Value     any
	HasValue  bool
	Color     style.Color
	Hovered   bool
}
```

`Type` 是注册表解析出的定义，未知类型为 `nil` 且节点按占位绘制。`PortValues` 来自运行态，不在图里。`Color` 是默认端口点解析后的颜色，`Hovered` 表示指针当前在这个端口上，供装饰器复用。

### NodeWidget 与 NodeWidgetView

```go title="type" sig
type NodeWidget struct {
	Key   string
	Rect  graph.Rect
	Build func(w NodeWidgetView) ui.Element
}

type NodeWidgetView struct {
	View     NodeView
	Rect     graph.Rect
	Local    graph.Rect
	Zoom     float64
	ReadOnly bool
	State    *NodeEditorState
	Graph    *graph.Graph
}
```

`Key` 在节点内唯一且必须非空；它决定控件的焦点与本地状态。`Rect` 是节点 body 的局部世界坐标。`Build` 在控件挂载或重建时运行一次，返回的控件会成为画布的真实子元素，因此自带焦点、IME、键盘与可访问角色。`NodeWidgetView.Rect` 是换算后的绝对世界矩形，`Local` 是声明的局部矩形，`ReadOnly` 与 `Zoom` 供控件调整外观；`State` 用来把修改写回历史；`Graph` 是当前活动图，子图内不必再猜根图。

### NodeEditorLinkOptions

```go title="type" sig
type NodeEditorLinkOptions struct {
	CreateOnEmpty  bool
	PaletteOnEmpty bool
	FilterPalette  bool
	AutoConnect    bool
	DragFromInput  bool
	DetachOnEmpty  bool
	DisableReroute bool
}
```

锚点编辑默认开启，因为转折点只改走线、不改连接；`DisableReroute` 关闭它。其余字段的零值保持原有手势：新连线落到空白不做事，只有边的目标端能改接，从已连接输入起线仍会新建一条线。逐项打开后：

- `CreateOnEmpty`：连线落在空白时向 `OnCreateNodeMenu` 发送带 `SourceNode`、`SourcePort` 和 `Direction` 的 `NodeEditorCreate`。宿主回调优先于内置面板。
- `PaletteOnEmpty`：没有宿主创建回调时，在落点打开内置添加面板；不要求同时开启 `Behavior.AddSearch`。
- `FilterPalette`：面板只列出拥有可接端口的节点类型，按数据类型与转换判断。
- `AutoConnect`：从面板选中节点后，连到与源端口兼容的第一个端口；是一次复合命令，和添加节点一起撤销。改接时先移除拖动前的旧边。
- `DragFromInput`：按下只有一个连接线的输入端口，拿起这条线并换源输出；多连接输入仍按新连线处理。
- `DetachOnEmpty`：改接拖到空白画布时删除旧边。落点已打开面板或发送创建事件时不触发，避免与后续创建冲突。
- `DisableReroute`：关闭双击连线加点、拖动点移动、双击点删除、悬停加点圆钮与右键锚点菜单。默认开启，因为这些手势只改走线、不改连接；已经存在的转折点总是参与绘制与选路，这个开关只控制编辑手势。

### NodeEditorLinkVisibility

`NodeEditorLinkAlways`（零值）画全部连线；`NodeEditorLinkOnHover` 只画选中、运行中、悬停的线，以及指针所在节点/端口相连的线；`NodeEditorLinkHidden` 只画选中与运行中的线。隐藏的线不画、不标签、不参与命中与框选；扎带随其成员线一起隐藏。

### NodeDecorator

```go title="type" sig
type NodeDecorator func(p *ui.Painter, view NodeView)
```

装饰器在完整 LOD 下运行，顺序在默认边框、端口和 body 渲染器之后、标题文字之前，因此可以给头部重新着色，也可以画角标、帮助图标和端口外环；`NodeRenderer` 仍只负责 body。它不替换任何内置部件，要完全接管节点外观时应由宿主绘制。装饰器只绘制，不能回查元素或修改图；颜色可用 `theme.OfPainter(p)` 取当前快照。`NodePortView.Color` 与 `Hovered` 可直接复用。

### EdgeMarker 与 EdgeMarkers

```go title="type" sig
type EdgeMarker struct {
	Key   string
	At    float64
	Size  graph.Size
	Build func(EdgeMarkerView) ui.Element
}

type EdgeMarkers func(view EdgeView) []EdgeMarker

type EdgeMarkerView struct {
	View     EdgeView
	Rect     graph.Rect
	At       float64
	Zoom     float64
	ReadOnly bool
	State    *NodeEditorState
	Graph    *graph.Graph
}
```

`At` 是沿路径的比例（0 在起点，1 在终点），`Size` 是控件的世界尺寸；`Rect` 是落在该点的绝对世界矩形。控件与节点控件一样是画布的同层真实元素，自带焦点、指针与键盘处理，因此按下标记不会开始拖动或连线。它只在可见边、达到 `WidgetMinZoom` 且内联控件重建时构建；`EdgeLabel` 已解析的文本放在 `View.Label`。`HitTest` 由控件自身接收，滚轮与双指缩放会转给画布。`Behavior.LinkVisibility` 为 `NodeEditorLinkOnHover` 时，标记只在重建那一刻可见的边上出现；悬停才显示的线不会即时补建标记。

## 行为与约束

- 控件不构建页面、不提供导航；只绘制交给它的图与槽位。
- 背景画在节点与连线之下，随视图平移、缩放；线宽、点半径与十字臂按屏幕 DIP 保持大小。
- 内置风格共用一套 LOD：屏幕间距低于 `nodeGridMinSpacing` 时步长加倍；线数或交点标记数超过上限时再按五倍放大，避免低缩放画爆帧。
- `Style.Background.Size` 同时是 `Behavior.SnapToGrid` 的步长。
- 颜色零值取主题角色，亮 / 暗自动；覆盖色可传 `style.LightDark` 对。`Style.BackgroundRenderer` 非 `nil` 时它拥有整个背景（包括底色），内置风格不再绘制。
- `Style.BackgroundRenderer` 在屏幕空间运行，适合同步绘制；图片解码、纹理上传与布局不能放进回调。
- 指针以屏幕 DIP 进入，控件用视图逆变换换到世界坐标；平移和缩放不会改写节点位置。
- 只渲染视口内的节点与边，长图滚动与框选不遍历整张图。
- 节点主体、端口、连线与选中轮廓每帧重画；几何只在图修订号或注册表变化时重建。
- 缩得很小时节点退化为单块填充、连线退化为直线，不为看不见的文字和端口付代价。
- 节点缩放默认开启，且只在节点未被折叠时给出手柄：四角同时改宽高，上下边中点只改高；左右边留给端口，宽度从四角改变。`Behavior.DisableResizable` 可关闭。
- 手柄是屏幕大小的圆点，静息时浅底带描边，悬停或拖动时为强调色并带一层光晕；按屏幕 DIP 保持大小，缩放画布不改变抓取面积；节点在屏幕上小到放不下独立手柄时不显示。
- 按住 `Shift` 拖角保持起始宽高比，只作用于单个节点；多选时各节点按同一增量缩放。
- 西侧与北侧手柄移动被拖的边，另一侧保持不动；某个节点缩到最小值后停住，不会越过。
- `MinNodeSize` 为零时，默认最小高度保留标题与端口行；显式设置的两个分量各自覆盖默认。
- `Behavior.SnapToGrid` 开启时被拖动的边吸附网格。拖动过程中的每一帧写入同一个 gesture，整段缩放一次撤销。
- 松开时发出一次 `NodeEditorChangeResize`，`Nodes` 是被缩放的节点；`Escape` 取消并回到按下时的尺寸，不发变更。
- `ReadOnly` 下不显示也不接受手柄；`Behavior.DisableResizable` 为非零值时手柄与缩放都不存在，注释缩放另由 `Behavior.DisableResizableAnnotations` 控制。
- 组框画在节点与连线之下；标题栏或组框边缘可拖动整组，单击标题栏前的 chevron 或双击标题栏折叠或展开。组框内部仍是画布，拖动那里照常框选或平移。
- 节点、端口与连线总是先拿命中，组框不会挡住它们；`NodeEditorState.BeginGroupRegion` 待命后可在空白处拖出矩形直接建空组。折叠后只画标题栏，跨组连线锚定到标题栏朝向另一端的一侧，展开时按原端口恢复。
- 组框缩放手柄与节点手柄同样按屏幕 DIP 保持大小，只在单选一个展开的组时出现；最小尺寸是成员外接范围加标题栏与内边距，不会压住标题栏或盖住成员。
- 多选后拖动任一选中项会整体平移：选中的组框连同成员、注释框与扎带锚点一起移动；松手时再加入成员变化与组框扩容，共用同一个 gesture，一次撤销。无修饰键单击多选中的成员时，按下保留整组以便拖动，松手未移动才收窄为单选。
- 节点拖动时，指针所在的组框会描边提示；释放后拖动的节点加入该组。指针不在任何组框内时，中心离开原组框的节点被移出。成员归属只改节点 `Group` 字段，不断开也不重连边。拖动已选中的组框不算节点投放，指针所在的组框不会吞掉一起拖动的其他节点。
- 默认开启组框自动扩容：节点拖动、节点缩放或节点加入组在提交时扩大仍包含这些节点的组框，只增不减；手动留出的空白保留，收紧仍用 `FitGroup`。设置 `Behavior.DisableAutoFitGroups` 后组框保持调用方的布局。拖动过程中不改框，松开时一次落位，移动、成员与框变化共用一条历史。
- 设置 `Labels.FitGroup` 后，展开的组标题栏在悬停或单选该组时，右侧出现收紧按钮；点击等同 `FitGroup(id)`。按钮按屏幕 DIP 保持大小，触屏、`ReadOnly` 与标题栏过小时不显示。
- 组框颜色只来自 `GroupColors` 映射：调用方给 `Group.Color` 一个键，控件用映射出的颜色染组框与标题栏，缺失时保持主题默认。
- 边的标签默认画在曲线中点上方的小胶囊上，用主题令牌填充与描边；文本为空或缩放低于连线 LOD 时不画。
- 设置 `EdgeRenderer` 后默认连线、箭头与标签都不再绘制；自定义渲染器在所有缩放运行，命中与选中按 `EdgeRoute` 的路由，未设置时为逻辑曲线。
- `EdgeRoute` 返回的路径同时决定绘制、命中、悬停、标签与 inline 控件的位置；它只在布局变化时重算，不因选中、悬停或缩放改路由。
- `Dash` 只改变默认连线的虚线相位，颜色、线宽、箭头、命中与选中都不变；模式里有非正长度时按实线画。
- 连线转折点随边存档，参与路径、命中、标签与扎带；`Links.DisableReroute` 只关闭双击加点、悬停圆钮、右键菜单、拖动与双击删点的手势。
- 转折点画成菱形手柄，与圆形端口区分开；悬停或拖动时填满强调色。圆钮与手柄都按屏幕 DIP 保持大小；指针离开连线、开始拖动或打开菜单时圆钮隐藏，圆钮只在 `ReadOnly` 为零且 `Links.DisableReroute` 为零时出现。
- 内置右键菜单只在宿主没有接 `OnContextMenu` 且至少有一行文案非空时提供；`ReadOnly` 下不提供。宿主接了自己的菜单后不再弹内置菜单，可调用 `NodeEditorState` 的公开方法（如 `AddEdgePoint`、`RemoveEdgePoint`）实现同样的动作。
- `EdgeRenderer` 替换连线外观但不替换转折点手柄；自定义渲染器可从 `EdgeView.Waypoints` 读取路线点自己绘制。
- 隐藏连线时不画标签、不参与命中与框选；`OnHover` 在目标变化时报告实体，离开画布时报告空目标。
- 节点装饰器在所有内置绘制之后、标题文字之前运行；它不裁剪到 body，跨出节点框的绘制由宿主负责。
- 节点 resize 与 note resize 都不进入文本编辑；双击注释通过 `OnAnnotationDoubleClick` 交给宿主，组标题双击通过 `OnGroupTitleDoubleClick` 交给宿主。
- `InlineTextEditing` 打开时，双击注释或组标题栏会出现真实文本控件：注释用多行输入，`Cmd/Ctrl+Enter` 提交，`Escape` 取消；组标题用单行输入，回车提交。失焦也提交，提交与取消都回到同一历史。
- `RaiseOnSelect` 直接改节点 `Z`，不进入撤销；需要可撤销的置顶时用 `RaiseSelection`。
- 节点渲染器在场景绘制中调用，不能回查捕获的 `ui.Element`，否则浮层重放时会 panic。
- 节点控件是与画布同层的真实元素，随视口平移、缩放与节点拖动；指针落在控件上时由控件接管，画布不再开始拖动或连线。
- 只构建视口内、未折叠、非占位节点的控件；低于 `WidgetMinZoom` 时整层不构建，避免为看不见的小控件付代价。
- `ReadOnly` 下控件仍然显示，但输入被整体忽略；`NodeWidgetView.ReadOnly` 也可用于改外观。
- 控件里的编辑走 `NodeEditorState.Commit`，与画布编辑共用一个撤销栈；`Commit` 不清理选中。
- 控件 builder 在挂载或重建时运行一次，必须便宜且不能阻塞；可变状态放在 `ui.NewSignal` 或 `Node.Data`，不要存进 builder 的闭包。
- 控件布局是调用方的事：编辑器只接受矩形，不自动排列；端口行仍由节点主体绘制，`Rect` 应避开它们。
- 焦点在控件里时，画布快捷键让给控件（输入框里的 `Cmd+Z` 撤销文字，而不是图）。
- 小地图按内容包围盒等比缩放并居中，节点画成小色块，选中的节点用强调色；视口没有覆盖全部内容时画出当前视口框。
- 小地图是画布的同层真实元素，指针落在上面时不会开始拖动、框选或连线；它只取指针，不抢键盘焦点。
- 点击或拖动小地图把对应世界点移到画布中心；平移不算编辑，`ReadOnly` 下仍工作。小地图上的滚轮被忽略，不会变成画布手势。
- 图没有节点、画布还没有尺寸或 `Behavior.Minimap` 为零值时不构建小地图；组与注释只参与包围盒，不单独绘制。
- `Behavior.AddSearch` 只把双击空白画布接到搜索面板；双击节点、端口、组与注释仍走原有行为。`ReadOnly` 与空注册表都不打开面板。
- 面板按指针的世界位置锚定，靠近画布边缘时翻到另一侧并夹回画布内；它挂在画布的同层兄弟元素上，不进入 `Draw` 回调。
- 条目来自 `Registry.NodeTypes()`，标题是 `NodeType.Name`（空时用 ID），次要文字是 `Category`，没有分类时用 ID。筛选规则与命令面板相同：忽略大小写、按词匹配；不额外过滤或排序。
- 选中一条会在面板打开的世界坐标插入一个节点，走 `AddNodeCommand` 与共用的 `History`，发出 `NodeEditorChangeAdd`、选中新节点并让键盘焦点回到画布；一次撤销即可移除。
- 搜索框持有焦点时画布快捷键不触发；`Escape` 或面板外的按下关闭面板，都不改图。
- 零值可用：零宽、零高不画；`ReadOnly` 下只读操作仍有效；缺失类型不 panic；`EdgeRenderer`、`EdgeLabel` 与 `Dash` 为 `nil` 时画默认连线与 `Edge.Label`。
