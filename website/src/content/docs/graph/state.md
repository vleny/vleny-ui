---
title: "状态与视图"
summary: "选中、视口、历史与对齐、分布、折叠等编辑动作。"
entries:
  - "NodeEditorState"
  - "NewNodeEditorState"
  - "Invalidate"
  - "RefreshGeometry"
  - "NodeEditorAxis"
  - "NodeEditorAlignment"
  - "AlignSelection"
  - "RaiseSelection"
  - "GroupSelection"
  - "UngroupSelection"
  - "CreateGroup"
  - "FitGroup"
  - "SetGroupTitle"
  - "SetGroupColor"
  - "SetGroupCollapsed"
  - "BeginGroupRegion"
  - "GroupRegionArmed"
  - "CancelGroupRegion"
order: 1
source: "https://github.com/vleny/vleny-ui/blob/main/ui/nodeeditor.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#NodeEditorState"
---

## 用法

`NodeEditorState` 保存一个编辑器的视图与编辑状态。零值可用；把它传给 `NodeEditorProps.State` 后，工具栏、快捷键与画布共享同一份状态。

### 状态里有什么

| 字段 | 内容 | 何时变化 |
| --- | --- | --- |
| `View` | 世界到屏幕的变换：平移与缩放 | 平移、缩放、`Fit`、`CenterOn` |
| `Selection` | 当前图中的节点、边、组、注释与扎带 | 点击、框选、`SelectAll` |
| `History` | 有界撤销栈，与画布共用 | 每次命令提交 |
| `Clipboard` | 最近一次复制，可跨图 | 复制、剪切 |

图本身不在 state 里：同一个 state 可以在子图之间切换，同一张图也可以被两个 state 用不同视口打开。运行态另放 `graph.Runtime`，存档也不读 state。

### 编辑的流程

画布或宿主生成一条 `graph.Command` 后，`History.Do` 应用它并推进图修订号；状态重建受影响的几何与诊断、请求重绘，随后 `OnChange` 立即报告种类与实体。选中、诊断与视口在状态刷新时按修订号去重报告。宿主自己发起的编辑也走这条路，入口是 `Commit`；直接调用 `History.Do` 只改图，不刷新投影、不报告事件。

### 工具栏

```go title="view.go"
st := vui.NewNodeEditorState()
rev := ui.NewSignal[uint64](0) // OnChange 里 rev.Set(rev.Peek() + 1)

toolbar := func() {
	ui.Dynamic(func() {
		rev.Get() // 每次提交后重算按钮可用态
		ui.Row().Style(style.Gap(8)).Children(func() {
			vui.SecondaryButton("适应视图").OnClick(func() {
				st.Fit(g, reg)
			})
			vui.SecondaryButton("撤销").Disabled(!st.CanUndo()).OnClick(func() {
				st.Undo()
			})
			vui.SecondaryButton("重做").Disabled(!st.CanRedo()).OnClick(func() {
				st.Redo()
			})
			vui.SecondaryButton("水平居中").OnClick(func() {
				st.AlignSelection(vui.NodeEditorX, vui.NodeEditorAlignCenter)
			})
		})
	})
}
```

按钮的可用态读取 `CanUndo` / `CanRedo`，它们不是信号；把 `OnChange` 接到一个自增信号，再在 `ui.Dynamic` 里读它，按钮才会随历史更新。视图体只运行一次，直接写 `Disabled(!st.CanUndo())` 会停在打开那一刻的值。

### 程序化编辑

画布之外的按钮、菜单或脚本都可以用 `Commit` 写进同一历史，并触发同一组回调。先在克隆上建节点，避免命令提交前就改了活动图：

```go title="commands.go"
// 新增：在克隆上建，命令捕获后提交到活动图。
staged := g.Clone()
n, err := staged.NewNode(reg, addID, graph.Pt(520, 100))
if err != nil {
	return
}
st.Commit(graph.NewAddNode(staged, n.ID), vui.NodeEditorChangeAdd)

// 连接：两端端口都来自活动图。
from, _ := g.PortByKey(a.ID, "out")
to, _ := g.PortByKey(b.ID, "a")
st.Commit(graph.NewConnect(from.ID, to.ID, reg), vui.NodeEditorChangeConnect)

// 参数：只改 Data，选中保持不变。
st.Commit(graph.NewSetNodeData(g, n.ID,
	map[string]any{"gain": 0.5}, "gain", "Change gain"),
	vui.NodeEditorChangeProperty, n.ID)

// 删除：节点与依附的边一起回退。
st.Commit(graph.NewRemoveNodes(g, st.Selection.NodeIDs()), vui.NodeEditorChangeRemove)
```

`Commit` 的最后一个参数只提示哪些节点的尺寸、标题或端口可能变了：改数据传被改的节点，结构性命令可以省略，状态会重建整张图的几何。命令自带 `Before` 快照，撤销与重做不依赖调用方再保存一份。同一 `gesture` 的连续命令会合并，拖动因此只占一步。`ReadOnly` 下或命令应用失败时返回 `false`，图不变。

## 签名

```go title="type" sig
type NodeEditorState struct {
	View      graph.Viewport
	Selection graph.Selection
	History   graph.History
	Clipboard *graph.Clipboard
}
```

### 视口

| 方法 | 说明 |
| --- | --- |
| `Fit(g, reg)` | 缩放到整张图；`g` 为空时用当前活动图。 |
| `FitSelection(reg)` | 框住选中实体；没有选中时退回整图。 |
| `SelectionBounds(g, reg)` | 选中实体的世界包围盒。 |
| `CenterOn(p)` | 平移视图，使世界点落在画布中心。 |
| `ZoomTo(zoom)` | 以画布中心缩放。 |
| `Reveal(g, reg, target)` | 平移视图，使 `graph.EntityRef` 指向的实体落在画布中心；子图沿宿主节点定位。 |

视口变化通过 `OnViewportChange` 报告；直接写 `View` 后调用 `Invalidate()` 才会报告并重绘。通过 `Graph` 的 setter 或命令改图时，修订号会带着几何一起更新；如果直接写 `Node`、`Edge` 字段，改完调用 `RefreshGeometry()` 强制重建投影。`RefreshGeometry()` 只修画面，不补历史，也不发 `OnChange`。

### 选中与历史

| 方法 | 说明 |
| --- | --- |
| `SelectAll(g)` / `ClearSelection()` | 全选当前图的节点、边、组、注释与扎带 / 清空。 |
| `CanUndo()` / `CanRedo()` | 历史是否还有一步。 |
| `UndoLabel()` / `RedoLabel()` | 下一步的名称，可直接放进按钮文案。 |
| `Undo()` / `Redo()` | 在当前活动图上回退或重做；成功返回 `true`。 |
| `Commit(cmd, kind, nodes...)` | 把调用方的编辑写进同一历史并报告；不清理选中。 |

撤销与重做清空选中，因为实体可能已经不存在；外部若要保留选中，按自己的规则重新设置。

`Commit` 用于画布之外的编辑，例如节点内控件改参数；完整示例见[程序化编辑](#程序化编辑)。它把命令写进同一历史，报告 `OnChange`，但不清理选中；`ReadOnly` 下返回 `false`。

### 子图导航

| 方法 | 说明 |
| --- | --- |
| `EnterSubgraph(g, node)` | 打开子图宿主节点的定义。 |
| `ExitSubgraph()` | 关闭最内层定义。 |
| `Path()` | 由外到内的宿主节点 ID。 |
| `ActiveGraph(fallback...)` | 当前正在编辑的图；没有绑定根图时才用可选的 fallback。 |
| `Root()` | 调用方最初传入的根图。 |

进入与退出都会清空选中并请求一次适应视图。

### 编辑动作

| 方法 | 说明 |
| --- | --- |
| `AlignSelection(axis, align)` | 至少两个节点对齐到共享边或中心。 |
| `RaiseSelection()` | 把选中节点抬到所有其他节点之上，保持相对顺序；一次撤销可还原。 |
| `DistributeSelection(axis)` | 至少三个节点沿轴等距分布，首尾不动。 |
| `SetSelectionDisabled(bool)` | 禁用或启用选中节点。 |
| `SetSelectionBypassed(bool)` | 旁路或恢复选中节点。 |
| `SetSelectionCollapsed(bool)` / `ToggleSelectionCollapsed()` | 折叠或展开节点主体。 |
| `ToggleSelectionBreakpoints(bool)` | 通过运行态覆盖层设置断点；没有 `Runtime` 时无效。 |
| `CollapseSelection(name)` | 把选中节点收进一个子图，`name` 成为宿主标题。 |
| `ExpandSelection()` | 展开选中的子图宿主，放不下的连接经 `OnDanglingLinks` 报告。 |
| `BundleSelection(title)` | 把选中的边打成一条新扎带，锚点沿成员线取样，取线束最密、靠近中段且避开节点与组框的位置，`title` 可空；同时选中扎带时，改为把这些边加入每一条选中的扎带（`title` 只用于新建）。至少需要一条边。同一组线同一位置已有扎带时改为选中它，不再新建。 |
| `UnbundleSelection()` | 同时选中扎带和线时，把选中的线从这些扎带移出，最后一根线移出后空扎带删除；只选中扎带时撤掉这些扎带；只选中线时，撤掉这些线穿过的每一个扎带。连线保持连接。 |
| `AddEdgePoint(id, at)` | 在连线 `id` 的世界坐标 `at` 处插入一个转折点（锚点），投影到当前走线并按走向排序；只改路线，不改连接，可撤销。 |
| `RemoveEdgePoint(id, index)` | 删除连线 `id` 的第 `index` 个转折点并选中该连线；只改路线，不改连接，可撤销。 |

每个动作都经过 `History`，可撤销；失败时返回 `false`，不改图。`NodeEditorAxis` 取 `NodeEditorX` 或 `NodeEditorY`，`NodeEditorAlignment` 取 `NodeEditorAlignStart`、`NodeEditorAlignCenter` 或 `NodeEditorAlignEnd`。接好 `NodeEditorLabels.Menu` 里的对齐与分布行后，右键菜单用同一批方法；这些行按选中数量出现，至少两个节点才有对齐子菜单，至少三个才有分布行。

### 分组

| 方法 | 说明 |
| --- | --- |
| `GroupSelection()` | 把选中节点放进新组并选中组框。 |
| `UngroupSelection()` | 删除选中组，保留全部节点与连线。 |
| `CreateGroup(rect, title)` | 在给定世界矩形新建空组；之后可把节点拖进去。 |
| `FitGroup(id)` | 把组框收紧到成员外接范围，留出标题栏与内边距。 |
| `SetGroupTitle(id, title)` / `SetGroupColor(id, color)` | 改名或设置调色板键；键由 `NodeEditorProps.Style.GroupColors` 解释。 |
| `SetGroupCollapsed(id, collapsed)` | 折叠或展开组框。 |
| `BeginGroupRegion()` / `CancelGroupRegion()` | 待命「圈出区域」：下一次在空白处拖动直接画出空组。`GroupRegionArmed()` 查询是否待命。 |

组只是画布上的分区与归属：成员关系记在节点的 `Group` 字段，端口、连线与图数据都不变。建组、改框、改名、改色、折叠与成员进出共用同一历史，一次撤销完整回退。

## 行为与约束

- 状态不是并发安全的；一个编辑器实例只在一个 UI 线程上使用。
- 历史有界，默认保留 100 步；同一手势内的连续移动会合并成一步。
- 对齐与分布只移动选中节点，不移动组与注释。
- 拖动组标题栏或组框边缘会同时移动组框与成员；组框内部仍是画布，拖动那里照常框选或平移。成员节点相对组框的位置保持不变。
- `BeginGroupRegion()` 待命后，在空白处拖出矩形即建空组并选中；按到节点、端口或连线会取消待命并照常处理，`Escape` 取消，过短的拖动视为点击。
- 组框缩放手柄只在单选一个展开的组时出现，最小尺寸是成员外接范围加标题栏与内边距；折叠组没有手柄。
- 节点拖入组框后释放即加入，指针不在任何组框内时，中心已离开原组框的节点会被移出；拖动中目标组框描边提示。
- 默认开启组框自动扩容：拖动或缩放成员、以及成员加入组后，组框在提交时扩大到成员外接范围并保留手动留出的空白，不会自动收缩；收紧仍用 `FitGroup(id)`，移动、成员与框变化共用一条历史。`Behavior.DisableAutoFitGroups` 可关闭自动扩容。键盘微调、对齐、分布与程序化移动不触发，需要时显式调用 `FitGroup(id)`。
- 设置 `Labels.FitGroup` 后，悬停展开组的标题栏或单选该组时，标题栏右侧出现收紧按钮，点击等同 `FitGroup(id)`；触屏与只读下不显示。
- 折叠组只占标题栏：成员与组内连线隐藏，跨组连线锚定到标题栏两侧，展开后回到原端口位置。
- 空组的包围盒只有组框本身；所有分组操作在 `ReadOnly` 下返回 `false`。
- 扎带的初始锚点沿成员线取样，取线束最密、靠近中段且避开节点、组框与注释的位置，之后可以拖动；取样只读未绑扎的路线，所以同一组线再打一次扎带仍落在原处，改为选中已有的那条。拖动与撤销都走历史，成员边跟着重新穿过新位置。同一条边可以穿过多个扎带，两个扎带之间保持平行线束。扎带只影响画布走向，不影响连接、校验或执行。
- 展开多个宿主时使用一次快照命令，要么全成，要么全不动。
- `ReadOnly` 下的编辑动作返回 `false`；选中、视口与复制仍工作。
