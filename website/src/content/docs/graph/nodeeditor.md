---
title: "NodeEditor"
summary: "节点画布：绘制图、处理拖动与连线，编辑通过命令历史回写模型。"
entries:
  - "NodeEditor"
  - "NodeEditorProps"
  - "NodeEditorLabels"
  - "NodeRenderer"
  - "NodeView"
  - "NodePortView"
  - "NodeEditorEdgeStyle"
order: 0
source: "https://github.com/vleny/vleny-ui/blob/main/ui/nodeeditor.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#NodeEditor"
---

## 用法

`NodeEditor` 只负责把 `ui/graph` 的模型投影成画面并接住输入：图本身、类型注册表、撤销历史与选中状态都由调用方持有。控件返回 `ui.Element`，不保存业务数据，也不执行图。

```go title="view.go"
reg := graph.NewRegistry()
reg.RegisterType(graph.DataType{ID: "number", Name: "Number"})
reg.RegisterNode(graph.NodeType{
	ID: "source", Name: "Source", Version: 1,
	Outputs: []graph.PortSpec{{Key: "out", Name: "Out", DataType: "number"}},
})

g := graph.New()
g.NewNode(reg, "source", graph.Pt(80, 80))

st := vui.NewNodeEditorState()
vui.NodeEditor(c, vui.NodeEditorProps{
	Graph: g, Registry: reg, State: st, Label: "节点图",
})
```

`State` 为零值时控件会建 `ui.Local` 状态；需要工具栏、快捷键或外部按钮驱动视图时，自己 `NewNodeEditorState()` 并把同一指针传进来。

## 签名

```go title="func" sig
func NodeEditor(c *ui.Context, p NodeEditorProps) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Graph | *graph.Graph | 根图；为空时不画内容，也不接受编辑。 |
| Registry | *graph.Registry | 节点类型、端口类型、转换与迁移；为空时每个节点按占位方式绘制，连接规则放行。 |
| State | *NodeEditorState | 视图、选中、历史与剪贴板；为空时由控件持有。 |
| Runtime | *graph.Runtime | 运行态：活动节点与边、端口值、错误、断点、暂停与当前节点；控件只读，调用方填写，不写入存档。 |
| Extra | any | 原样放进 `NodeView.Extra`，控件不读；渲染器用它取引擎状态或服务。 |
| Label | string | 画布的无障碍名称；空字符串不命名。 |
| ReadOnly | bool | 保留选中、平移与缩放，拒绝一切修改。 |
| HideGrid | bool | 不画网格。 |
| SnapToGrid | bool | 拖动吸附网格；`GridSize` 为零时取 `nodeGridSize`。 |
| DisableSnapAlign | bool | 关闭拖动时对其他节点边缘与中心的对齐参考线。 |
| HideTypeNames | bool | 默认节点主体不显示类型名。 |
| EdgeStyle | NodeEditorEdgeStyle | 连线走向：`NodeEditorEdgeBezier`（默认）或 `NodeEditorEdgeStraight`。 |
| DoubleClickEntersSubgraph | bool | 双击子图宿主进入其定义；关闭时只触发 `OnNodeDoubleClick`。 |
| GridSize | float64 | 网格间距与世界坐标吸附步长；零值取令牌。 |
| MinZoom, MaxZoom | float64 | 缩放上下限；零值取令牌。 |
| Renderers | map[graph.NodeTypeID]NodeRenderer | 按类型替换节点主体。 |
| DefaultRenderer | NodeRenderer | 没有类型条目时的主体渲染器；也为 `nil` 时画默认主体。 |
| TypeColors | map[graph.DataTypeID]ui.Color | 按数据类型覆盖端口与连线颜色。 |
| Labels | NodeEditorLabels | 控件自绘的占位与子图文案。 |
| Events | NodeEditorEvents | 选中、变更、诊断、右键、保存等回调，见[事件与覆盖层](events)。 |

### NodeRenderer

```go title="type" sig
type NodeRenderer func(p *ui.Painter, view NodeView)
```

渲染器在世界坐标下运行，`view.Rect`、`view.Body` 与端口中心都是世界单位。主体区域已经被裁剪；渲染器只画内容，不负责节点边框与端口。

渲染器决定节点里的运行态画成什么样。它读 `view.Runtime`，也可以读 `view.Extra` 或调用方自己的数据，用来画进度、指标等。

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
}
```

`Type` 是注册表解析出的定义，未知类型为 `nil` 且节点按占位绘制。`PortValues` 来自运行态，不在图里。

## 行为与约束

- 控件不构建页面、不提供导航；只绘制交给它的图与槽位。
- 指针以屏幕 DIP 进入，控件用视图逆变换换到世界坐标；平移和缩放不会改写节点位置。
- 只渲染视口内的节点与边，长图滚动与框选不遍历整张图。
- 节点主体、端口、连线与选中轮廓每帧重画；几何只在图修订号或注册表变化时重建。
- 缩得很小时节点退化为单块填充、连线退化为直线，不为看不见的文字和端口付代价。
- 节点渲染器在场景绘制中调用，不能回查捕获的 `ui.Element`，否则浮层重放时会 panic（L-030）。
- 零值可用：零宽、零高不画；`ReadOnly` 下只读操作仍有效；缺失类型不 panic。
