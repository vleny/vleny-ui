---
title: "状态与视图"
summary: "选中、视口、历史与对齐、分布、折叠等编辑动作。"
entries:
  - "NodeEditorState"
  - "NewNodeEditorState"
  - "NodeEditorAxis"
  - "NodeEditorAlignment"
order: 1
source: "https://github.com/vleny/vleny-ui/blob/main/ui/nodeeditor.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#NodeEditorState"
---

## 用法

`NodeEditorState` 是一个编辑器的视图与编辑状态。零值可用；需要从工具栏驱动时，把它传给 `NodeEditorProps.State`，再调用下面的方法。

```go title="view.go"
st := vui.NewNodeEditorState()

toolbar := func(c *ui.Context) {
	if vui.SecondaryButton(c, "适应视图").Clicked() {
		st.Fit(g, reg)
	}
	if vui.SecondaryButton(c, "撤销").Disabled(!st.CanUndo()).Clicked() {
		st.Undo()
	}
	if vui.SecondaryButton(c, "重做").Disabled(!st.CanRedo()).Clicked() {
		st.Redo()
	}
	if vui.SecondaryButton(c, "水平居中").Clicked() {
		st.AlignSelection(vui.NodeEditorX, vui.NodeEditorAlignCenter)
	}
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
| `Reveal(g, reg, target)` | 平移并缩放，使 `graph.EntityRef` 指向的实体可见。 |

视口变化通过 `OnViewportChange` 报告；直接写 `View` 不触发回调。

### 选中与历史

| 方法 | 说明 |
| --- | --- |
| `SelectAll(g)` / `ClearSelection()` | 全选当前图的节点、边、组与注释 / 清空。 |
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
| `ActiveGraph(root)` | 当前正在编辑的图。 |
| `Root()` | 调用方最初传入的根图。 |

进入与退出都会清空选中并请求一次适应视图。

### 编辑动作

| 方法 | 说明 |
| --- | --- |
| `AlignSelection(axis, align)` | 至少两个节点对齐到共享边或中心。 |
| `DistributeSelection(axis)` | 至少三个节点沿轴等距分布，首尾不动。 |
| `SetSelectionDisabled(bool)` | 禁用或启用选中节点。 |
| `SetSelectionBypassed(bool)` | 旁路或恢复选中节点。 |
| `SetSelectionCollapsed(bool)` / `ToggleSelectionCollapsed()` | 折叠或展开节点主体。 |
| `ToggleSelectionBreakpoints(bool)` | 通过运行态覆盖层设置断点；没有 `Runtime` 时无效。 |
| `CollapseSelection(name)` | 把选中节点收进一个子图，`name` 成为宿主标题。 |
| `ExpandSelection()` | 展开选中的子图宿主，放不下的连接经 `OnDanglingLinks` 报告。 |

每个动作都经过 `History`，可撤销；失败时返回 `false`，不改图。`NodeEditorAxis` 取 `NodeEditorX` 或 `NodeEditorY`，`NodeEditorAlignment` 取 `NodeEditorAlignStart`、`NodeEditorAlignCenter` 或 `NodeEditorAlignEnd`。

## 行为与约束

- 状态不是并发安全的；一个编辑器实例只在一个 UI 线程上使用。
- 历史有界，默认保留 100 步；同一手势内的连续移动会合并成一步。
- 对齐与分布只移动选中节点，不移动组与注释。
- 展开多个宿主时使用一次快照命令，要么全成，要么全不动。
- `ReadOnly` 下的编辑动作返回 `false`；选中、视口与复制仍工作。
