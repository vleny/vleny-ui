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

`NodeEditorState` 是一个编辑器的视图与编辑状态。零值可用；需要从工具栏驱动时，把它传给 `NodeEditorProps.State`，再调用下面的方法。

```go title="view.go"
st := vui.NewNodeEditorState()

toolbar := func() {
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
}
```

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

视口变化通过 `OnViewportChange` 报告；直接写 `View` 后调用 `Invalidate()` 才会报告并重绘。通过 `Graph` 的 setter 或命令改图时，修订号会带着几何一起更新；如果直接写 `Node`、`Edge` 字段，改完调用 `RefreshGeometry()` 强制重建投影。

### 选中与历史

| 方法 | 说明 |
| --- | --- |
| `SelectAll(g)` / `ClearSelection()` | 全选当前图的节点、边、组、注释与扎带 / 清空。 |
| `CanUndo()` / `CanRedo()` | 历史是否还有一步。 |
| `UndoLabel()` / `RedoLabel()` | 下一步的名称，可直接放进按钮文案。 |
| `Undo()` / `Redo()` | 在当前活动图上回退或重做；成功返回 `true`。 |
| `Commit(cmd, kind, nodes...)` | 把调用方的编辑写进同一历史并报告；不清理选中。 |

撤销与重做清空选中，因为实体可能已经不存在；外部若要保留选中，按自己的规则重新设置。

`Commit` 用于画布之外的编辑，例如节点内控件改参数：`cmd` 可以是 `graph.NewSetNodeData`，`nodes` 传尺寸、标题或端口可能变化的节点（数据编辑传被改的节点即可），历史、`OnChange` 与撤销都会覆盖它。`ReadOnly` 下返回 `false`。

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
| `BundleSelection(title)` | 在选中边端口中点的平均处打一条扎带，`title` 可空；至少需要一条边。同一组线同一位置已有扎带时改为选中它，不再新建。 |
| `UnbundleSelection()` | 撤掉选中的扎带；没有选中扎带时，撤掉选中线穿过的每一个扎带。连线保持连接。 |

每个动作都经过 `History`，可撤销；失败时返回 `false`，不改图。`NodeEditorAxis` 取 `NodeEditorX` 或 `NodeEditorY`，`NodeEditorAlignment` 取 `NodeEditorAlignStart`、`NodeEditorAlignCenter` 或 `NodeEditorAlignEnd`。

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
- 组框缩放手柄只在单选一个展开的组时出现，最小尺寸不小于成员的外接范围；折叠组没有手柄。
- 节点拖入组框后释放即加入，指针不在任何组框内时，中心已离开原组框的节点会被移出；拖动中目标组框描边提示。
- 折叠组只占标题栏：成员与组内连线隐藏，跨组连线锚定到标题栏两侧，展开后回到原端口位置。
- 空组的包围盒只有组框本身；所有分组操作在 `ReadOnly` 下返回 `false`。
- 扎带的锚点取所选边端口中点的平均，之后可以拖动；拖动与撤销都走历史，成员边跟着重新穿过新位置。同一条边可以穿过多个扎带，两个扎带之间保持平行线束。扎带只影响画布走向，不影响连接、校验或执行。
- 展开多个宿主时使用一次快照命令，要么全成，要么全不动。
- `ReadOnly` 下的编辑动作返回 `false`；选中、视口与复制仍工作。
