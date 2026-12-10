---
title: "图模型"
summary: "ui/graph：节点、端口、边、组、注释、校验、命令与版本化存档。"
entries:
  - "Graph"
  - "Registry"
  - "Runtime"
  - "History"
  - "Selection"
  - "Set"
  - "Rules"
  - "Bundle"
  - "Edge"
  - "Path"
  - "Clipboard"
  - "Command"
  - "GroupState"
  - "SetGroupStatesCommand"
  - "SetNodeGroupsCommand"
  - "SetEdgePointsCommand"
  - "AnnotationState"
  - "SetAnnotationStatesCommand"
  - "CheckConnectExcluding"
  - "Converts"
  - "RaiseNodes"
  - "BoundaryPorts"
  - "BoundaryPortFor"
  - "AddBoundaryPort"
  - "RemoveBoundaryPort"
  - "NewAddBoundaryPort"
  - "NewRemoveBoundaryPort"
  - "NewEmptyGroupCommand"
order: 3
source: "https://github.com/vleny/vleny-ui/blob/main/ui/graph/model.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui/graph"
---

## 用法

`ui/graph` 是不依赖界面的纯模型包：只导入标准库。程序可以单独创建、校验、保存、迁移和执行图，再交给 `NodeEditor` 显示。存档字段见[存档格式](/components/graph/archive/)，类型定义见[类型目录](/components/graph/catalog/)。

模型与画布分开：下面的例子覆盖类型、建图、连接、校验、命令、剪贴板、子图与存档。画布如何接这份模型见 [NodeEditor](/components/graph/nodeeditor/)。

### 类型系统

```go title="types.go"
reg := graph.NewRegistry()
reg.RegisterType(graph.DataType{ID: "number", Name: "Number"})
reg.RegisterNode(graph.NodeType{
	ID: "source", Name: "Source", Category: "Input",
	Outputs: []graph.PortSpec{{Key: "out", Name: "Out", DataType: "number"}},
})
reg.RegisterNode(graph.NodeType{
	ID: "add", Name: "Add", Category: "Math", Version: 1,
	Inputs: []graph.PortSpec{
		{Key: "a", Name: "A", DataType: "number", Required: true},
		{Key: "b", Name: "B", DataType: "number", Required: true},
	},
	Outputs: []graph.PortSpec{{Key: "sum", Name: "Sum", DataType: "number"}},
})
```

`RegisterNode` 会拒绝重复类型 ID 与重复端口键（panic，属于编程错误）；`Version` 为零时归一为 1。端口 `Key` 在节点内稳定，`Name` 只是显示名。

### 建图与端口

```go title="build.go"
g := graph.New()
src, err := g.NewNode(reg, "source", graph.Pt(40, 120))
if err != nil {
	return err
}
sum, err := g.NewNode(reg, "add", graph.Pt(280, 100))
if err != nil {
	return err
}
srcOut, ok := g.PortByKey(src.ID, "out")
if !ok {
	return graph.ErrNoNode
}
sumIn, ok := g.PortByKey(sum.ID, "a")
if !ok {
	return graph.ErrNoNode
}
```

`NewNode` 按类型声明一次建好端口，节点标题取 `NodeType.Name`。之后可以用 `SetNodeTitle`、`SetNodePosition`、`SetNodeSize` 改，它们都会推进图的修订号；直接写 `Node` 字段则不会，画布需要 `RefreshGeometry()` 才能看到。

### 连接规则

```go title="connect.go"
edge, check := g.AddEdge(reg, srcOut.ID, sumIn.ID)
if !check.Allowed {
	return fmt.Errorf("connect: %s", check.Message)
}
```

边只能从输出端口到输入端口。`AddEdge` 会检查方向、重复、端口容量、类型转换与图规则（环、自环等），返回 `ConnectCheck`；`Allowed` 为假时图不变。只检查而不连接时用 `CheckConnect`，改接时用 `CheckConnectExcluding` 忽略旧边。连接规则在 `Graph.SetRules` / `UpdateRules` 里设置，改完会让校验缓存失效。

### 校验

```go title="validate.go"
for _, d := range g.Validate(reg) {
	log.Printf("%s %s: %s", d.Severity, d.Code, d.Message)
}
```

`Validate` 只做静态检查：未知类型、占位节点、必需输入未连接、类型不兼容、环等；端口容量与连接合法性由 `CheckConnect` / `AddEdge` 在连接时检查。它不执行图，也不改图；`Message` 是开发者可读的英文，`Code` 是稳定的本地化键。`ErrorCount`、`WarningCount`、`InfoCount` 可直接做汇总。

### 命令与历史

交互编辑都走 `Command` 与 `History`。命令在创建时捕获 `Before` 快照，撤销不依赖调用方再存一份；同一 `gesture` 的连续命令会合并成一步。

```go title="history.go"
var h graph.History

// 新增：先在克隆上建节点，再用命令提交到活动图。
staged := g.Clone()
n, err := staged.NewNode(reg, "source", graph.Pt(560, 120))
if err != nil {
	return err
}
if err := h.Do(g, graph.NewAddNode(staged, n.ID)); err != nil {
	return err
}

// 移动：两帧同一个 gesture 合并为一步。
before := map[graph.NodeID]graph.Point{n.ID: g.Node(n.ID).Position}
after := map[graph.NodeID]graph.Point{n.ID: graph.Pt(600, 160)}
h.Do(g, graph.NewMoveNodes(before, after, "drag-source"))

h.Undo(g) // 退回移动
h.Redo(g) // 再移动
```

`History` 有界，默认保留 100 步；`Dirty()` 从第一次提交起为真，保存后 `MarkSaved()` 复位，`Clear()` 清空两栈。命令分几类：节点与边、组与注释、扎带、参数（`NewSetNodeData`）、连接（`NewConnect`）与子图快照（`NewCollapseCommand` / `NewExpandCommand`）。结构性命令会原子清理依附的边与悬空引用。

### 复制与粘贴

```go title="clipboard.go"
sel := graph.Selection{}
sel.AddNode(sum.ID)
sel.AddEdge(edge.ID)

cb := graph.CopySelection(g, &sel)
res, err := other.Paste(cb, graph.Pt(24, 24))
if err != nil {
	return err
}
_ = res.Nodes // 源 ID → 目标 ID
```

`CopySelection` 深拷贝节点、内部边、组、注释与子图定义；`Paste` 重映射 ID，保留内部边，跨选区的连接记在 `Dangling` 里报告。剪贴板可以编码成独立 JSON（`EncodeClipboard` / `DecodeClipboard`），跨进程传递。

### 子图

一组节点可以收进子图，宿主节点通过代理端口与内部端口保持连接：

```go title="subgraph.go"
cmd, err := graph.NewCollapseCommand(g, []graph.NodeID{a, b}, "Blur", reg)
if err != nil {
	return err
}
if err := h.Do(g, cmd); err != nil {
	return err
}
```

宿主的 `BoundaryPorts` 读代理端口，`AddBoundaryPort` / `RemoveBoundaryPort` 增删；`NewExpandCommand` 把这些连接还原。子图定义随图存档，删除定义时宿主保留 `MissingSubgraph` 并成为占位节点，不会静默丢数据。

### 存档

```go title="save.go"
data, err := graph.Encode(g)
if err != nil {
	return err
}
restored, err := graph.DecodeWith(data, graph.DecodeOptions{Registry: reg})
if err != nil {
	return err
}
_ = restored
```

`Encode` 输出确定顺序的版本化 JSON；读取时未知节点类型成为占位节点，端口与 `Data` 原样保留。迁移、字段含义与跨语言读取见[存档格式](/components/graph/archive/)，把类型声明导出给其他框架见[类型目录](/components/graph/catalog/)。

## 签名

```go title="func" sig
func New() *Graph
func Encode(g *Graph) ([]byte, error)
func Decode(data []byte) (*Graph, error)

func (g *Graph) Node(id NodeID) *Node
func (g *Graph) Nodes() iter.Seq2[NodeID, *Node]
func (g *Graph) EdgesOfNode(id NodeID) []*Edge
func (g *Graph) SetRules(r Rules)
func (g *Graph) UpdateRules(edit func(*Rules))
```

## 参数

模型由这些类型组成：

| 类型 | 说明 |
| --- | --- |
| `Graph` | 拥有节点、端口、边、组、注释、扎带、书签、变量与子图；用 `Node`/`Edge` 这类访问器与迭代器读取，修改走方法或命令。 |
| `Bundle` | 扎带：一个锚点与一组成员边。边穿过锚点只为收束画面，不属于连接规则；同一条边可以穿过多个扎带。 |
| `Path` | 一条边的整条路线，由一到多段三次曲线首尾相接。未打扎带时只有一段，穿过扎带后每两个锚点之间各一段。 |
| `Registry` | 数据类型、转换、节点定义与节点类型迁移。`nil` 注册表接受未知类型。 |
| `History` | 有界撤销与重做栈；同一手势的命令会合并。 |
| `Selection` | 各实体 ID 的集合，可克隆、切换与按类型读取。 |
| `Command` | `Apply` / `Revert` / `Label` / `Merge`；所有编辑都能撤销。 |
| `Clipboard` | 跨图复制的内容；粘贴时重映射 ID，保留内部边，以及成员边全部落入选区的扎带。 |
| `Runtime` | 活动节点与边、端口值、错误、断点、暂停与当前节点；独立于存档，不执行图。 |

## 行为与约束

- 实体 map 不导出：用 `Node`、`Port`、`Edge` 等访问器按 ID 读取，用 `Nodes()`、`Edges()` 等迭代器遍历；需要顺序时用 `SortedNodes` 这类方法。图改动必须走 `Graph` 方法、`Command` 或 `History`，否则索引与修订号会落后。
- 结构规则用 `Rules()` 读取，`SetRules` / `UpdateRules` 修改；它们会推进修订号，让画布的校验缓存失效。
- 节点参数用 `NewSetNodeData` 生成命令；同一 `gesture` 的连续修改会合并成一步。
- 组框与成员关系分开存：`Group.Rect`、`Title`、`Color`、`Collapsed` 用 `NewSetGroupStates` 修改，成员的 `Node.Group` 用 `NewSetNodeGroups` 修改；`NewEmptyGroupCommand` 添加空组。组框大小是调用方布局，模型不会按成员自动拟合；画布默认在节点拖动、节点缩放与拖放成员的提交点扩大组框（`Behavior.DisableAutoFitGroups` 可关闭），且只增不减。
- 删除节点会原子清理依附的边与悬空引用；单独删除边不会删除端口。
- 边可以带 `Label`，随图存档；`NodeEditor` 默认画在中点，文本与自绘形态由画布决定。
- 边可以有 `Points` 转折点，随图存档；它们只改变走线与命中，不改变连接。`NewSetEdgePoints` 与 `History` 一起提供可撤销的加点、移点与删点。
- 注释的文本、矩形与颜色可用 `NewSetAnnotationStates` 一起改；`NewMoveAnnotations` 只移动。
- `RaiseNodes` 直接把节点抬到所有其他节点之上，保持相对顺序；它是表现顺序修改，不进历史；需要撤销时由调用方捕获前后状态。
- `CheckConnectExcluding` 在检查时忽略一条旧边，用于“拿起已连接输入换源输出”的改接手势；`Registry.Converts` 只做类型兼容判断，供节点筛选使用。
- 子图宿主的代理端口用 `BoundaryPorts` 读取、`AddBoundaryPort` / `RemoveBoundaryPort` 增删，`NewAddBoundaryPort` / `NewRemoveBoundaryPort` 生成可撤销快照；代理端口与内部端口方向、类型一致，展开时按它们还原连接。
- 连接前可用 `CheckConnect` 得到允许 / 拒绝原因；`Graph.AddEdge` 会再校验一次。
- 序列化带 `schemaVersion` 与节点类型版本；配合注册表读取时，未知类型与已弃用类型成为占位节点，不丢数据。
- `Runtime` 不写入 `Encode` 的结果。
- 模型不是并发安全的；一个图只在一个线程上编辑。
