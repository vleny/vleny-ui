---
title: "事件与覆盖层"
summary: "选中、变更、指针、菜单与诊断回调，以及不改存档的运行态。"
entries:
  - "NodeEditorEvents"
  - "NodeEditorChange"
  - "NodeEditorChangeKind"
  - "NodeEditorPointer"
  - "NodeEditorPointerPhase"
  - "NodeEditorCreate"
  - "NodeEditorMenu"
  - "NodeEditorHover"
order: 2
source: "https://github.com/vleny/vleny-ui/blob/main/ui/nodeeditor.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#NodeEditorEvents"
---

## 用法

回调都是可选的，`nil` 表示不报告。控件从不替调用方保存业务状态：选中变化、图的修改、右键位置与诊断都只交出去。下面是一组常见回调的接法：标脏、状态栏、检查器、保存与右键菜单。

```go title="view.go"
vui.NodeEditor(vui.NodeEditorProps{
	Graph: g, Registry: reg, State: st,
	Events: vui.NodeEditorEvents{
		OnChange: func(ch vui.NodeEditorChange) {
			markDirty()
			status.Set(ch.Label) // 例如「Move」「Connect」「Add node」
		},
		OnSelectionChange: func(sel graph.Selection) {
			summary.Set(selectionText(g, sel))
		},
		OnNodeDoubleClick: func(id graph.NodeID) {
			openInspector(id)
		},
		OnCreateNodeMenu: func(m vui.NodeEditorCreate) {
			showPalette(m.Screen, m.World)
		},
		OnContextMenu: func(m vui.NodeEditorMenu) {
			showEntityMenu(m.Target, m.Screen)
		},
		OnDiagnostics: func(ds []graph.Diagnostic) {
			setProblems(ds)
		},
		OnSave: func() { save(g) },
	},
})
```

### 何时触发

- `OnChange` 在命令应用后立即同步触发，带 `Kind`、`Label`、被触及的节点 / 边与统一的 `Entities`。适合标脏、写状态栏或同步镜像；不要在这里阻塞。
- `OnSelectionChange`、`OnDiagnostics` 与 `OnViewportChange` 在状态刷新时按修订号与上次值去重报告；一次事件或构建可能触发多次刷新，同一修订只报告一次。选中集合是克隆，回调里改它不会改编辑器。
- `OnHover` 只在指针下的实体变化时触发；移到空白或离开画布时 `Target` 为零值。
- `OnNodePointer` 先于画布自己的选择、拖动与连线；返回 `true` 后，这次手势归宿主，编辑器不再处理它。
- 画布快捷键里的保存走 `OnSave`；撤销、复制等已经由控件处理，不需要再绑。
- 没接 `OnContextMenu` 时，实体右键由内置菜单处理，行文案来自 `NodeEditorLabels.Menu`、`AddAnchor`、`RemoveAnchor` 与 `FitGroup`；接了自己的菜单后内置菜单不再弹出。行与目标见 [NodeEditor 的右键菜单](/components/graph/nodeeditor/#右键菜单)。

### 用事件驱动运行态

运行态画在画面上，但不进存档。调用方每执行一步就更新 `graph.Runtime`，再把同一个指针传给 `NodeEditorProps.Runtime`；控件只读，唯一的写是 `ToggleSelectionBreakpoints` 替宿主改断点。

```go title="run.go"
rt := &graph.Runtime{}
vui.NodeEditor(vui.NodeEditorProps{
	Graph: g, Registry: reg, State: st, Runtime: rt,
	Style: vui.NodeEditorStyle{
		Renderers: map[graph.NodeTypeID]vui.NodeRenderer{
			"blur": func(p *ui.Painter, v vui.NodeView) {
				if v.Runtime != nil && v.Runtime.Current == v.Node.ID {
					// 画当前节点的高亮
				}
			},
		},
	},
})
```

`SetActiveNode`、`SetActiveEdge`、`SetPortValue`、`SetError`、`SetBreakpoint`、`SetPaused`、`SetCurrent` 与直接改字段后的 `Touch()` 只推进 `Runtime.Revision`，控件不会因此重绘。宿主更新运行态后要自己请求重绘，例如改动一个被 `ui.Effect` 读取的信号，或调用 `State.Invalidate()`。`Runtime` 不执行图，也不写入 `Encode` 的结果。

## 签名

```go title="type" sig
type NodeEditorEvents struct {
	OnSelectionChange       func(graph.Selection)
	OnChange                func(NodeEditorChange)
	OnNodeDoubleClick       func(graph.NodeID)
	OnAnnotationDoubleClick func(graph.AnnotationID)
	OnGroupTitleDoubleClick func(graph.GroupID)
	OnCreateNodeMenu        func(NodeEditorCreate)
	OnContextMenu           func(NodeEditorMenu)
	OnDiagnostics           func([]graph.Diagnostic)
	OnViewportChange        func(graph.Viewport)
	OnHover                 func(NodeEditorHover)
	OnNodePointer           func(NodeEditorPointer) bool
	OnConnectRejected       func(from, to graph.PortID, check graph.ConnectCheck)
	OnDanglingLinks         func([]graph.Dangling)
	OnSave                  func()
}
```

| 回调 | 触发时机 |
| --- | --- |
| `OnSelectionChange` | 选中集合变化后，在状态刷新时按修订号去重报告。 |
| `OnChange` | 命令提交后报告种类、名称与涉及的节点、边。 |
| `OnNodeDoubleClick` | 双击节点或端口；先于可选的子图进入。 |
| `OnAnnotationDoubleClick` | 双击注释；宿主可在此打开文本编辑。 |
| `OnGroupTitleDoubleClick` | 双击组标题栏；设置后标题栏双击不再折叠组，组框其他位置仍会。 |
| `OnCreateNodeMenu` | 空白处右键优先交给它；或实体右键在 `OnContextMenu` 未设置、内置菜单也没有可执行行时；或 `Links.CreateOnEmpty` 下连线落到空白时。 |
| `OnContextMenu` | 任意右键且已设置时（空白处仍先让给 `OnCreateNodeMenu`）。返回后控件不再弹内置菜单。 |
| `OnDiagnostics` | 静态诊断在空闲帧重算后变化时，附带完整列表。 |
| `OnViewportChange` | 平移、缩放或适应视图后。 |
| `OnHover` | 指针下的实体变化时；移到空白或离开画布时目标为空。 |
| `OnNodePointer` | 节点或端口的按下、移动、抬起；返回 `true` 时控件把该手势交给宿主。 |
| `OnConnectRejected` | 连线校验失败，附带双方端口与原因。 |
| `OnDanglingLinks` | 粘贴或展开后，原本的连接找不到目标。 |
| `OnSave` | `Cmd/Ctrl+S`。保存动作由调用方执行。 |

### NodeEditorChange

```go title="type" sig
type NodeEditorChange struct {
	Kind     NodeEditorChangeKind
	Label    string
	Nodes    []graph.NodeID
	Edges    []graph.EdgeID
	Entities []graph.EntityRef
}
```

`Nodes` 与 `Edges` 保留常用的类型化列表；`Entities` 是所有被触及实体的 `graph.EntityRef`，包括组、注释与扎带，宿主可以统一按 Kind 处理。`Kind` 取值：`NodeEditorChangeAdd`、`Remove`、`Move`、`Resize`、`Connect`、`Disconnect`、`Group`、`Bundle`、`Reroute`、`Collapse`、`Paste`、`Undo`、`Redo`、`Property`、`Clipboard`。`Label` 适合放进状态栏或通知。

### 指针与菜单

```go title="type" sig
type NodeEditorPointer struct {
	Node         graph.NodeID
	Port         graph.PortID
	Phase        NodeEditorPointerPhase
	Button       int
	Clicks       int
	Mods         ui.Modifiers
	World, Local graph.Point
}

type NodeEditorCreate struct {
	World, Screen graph.Point
	SourceNode    graph.NodeID
	SourcePort    graph.PortID
	Direction     graph.Direction
	Edge          graph.EdgeID
}

type NodeEditorMenu struct {
	Target        graph.EntityRef
	World, Screen graph.Point
}

type NodeEditorHover struct {
	Target        graph.EntityRef
	World, Screen graph.Point
}
```

`NodeEditorPointer` 的 `Node` 与 `Port` 分别是节点和端口 ID；从端口拖线时两项都有值。`NodeEditorCreate` 的 `SourceNode` / `SourcePort` 在开启 `Links.CreateOnEmpty` 后由从端口拉出的连线填写，`Direction` 是这条连线源端口的方向，`Edge` 是被改接的旧边（新连线为零）；普通右键空白处这些字段为零。`NodeEditorMenu.Target.Kind` 为 `graph.EntityNone` 表示空白处。`NodeEditorHover.Target` 是命中实体，零 Kind 表示指针已移到空白或离开画布；位置是发生变化时的世界与画布局部坐标，可直接作为提示框锚点。开启 `InlineTextEditing` 时，双击注释或组标题栏由内置文本控件处理，不再发对应的双击回调。

## 行为与约束

- 诊断只在空闲态、图修订号变化后重算，不会在拖动中途逐帧校验。
- 运行态放在 `graph.Runtime`，不进入 `Graph`，序列化时被忽略。
- `Runtime` 不执行图。调用方每执行一步填一次，用 `SetActiveNode`、`SetPortValue` 这类方法，或直接改字段后 `Touch()`；除 `ToggleSelectionBreakpoints` 写断点外，控件只读。
- 节点主体里的运行态外观由渲染器画，`Runtime` 只提供活动、错误、断点、端口值与当前节点。
- `OnNodePointer` 返回 `true` 后，控件不再选择、拖动或连线该节点；宿主负责后续手势。
- 回调在 UI 线程同步执行，不要阻塞。
