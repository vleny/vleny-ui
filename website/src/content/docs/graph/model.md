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

`ui/graph` 是不依赖界面的纯模型包：只导入标准库。程序可以单独创建、校验、保存、迁移和执行图，再交给 `NodeEditor` 显示。存档字段见[存档格式](archive)，类型定义见[类型目录](catalog)。

```go title="model.go"
g := graph.New()
reg := graph.NewRegistry()
reg.RegisterType(graph.DataType{ID: "number", Name: "Number"})
reg.RegisterNode(graph.NodeType{
	ID: "add", Name: "Add", Version: 2,
	Inputs: []graph.PortSpec{
		{Key: "a", Name: "A", DataType: "number", Required: true},
		{Key: "b", Name: "B", DataType: "number", Required: true},
	},
	Outputs: []graph.PortSpec{{Key: "sum", Name: "Sum", DataType: "number"}},
})

node, err := g.NewNode(reg, "add", graph.Pt(40, 40))
if err != nil {
	return err
}

data, err := graph.Encode(g)
if err != nil {
	return err
}
restored, err := graph.Decode(data)
if err != nil {
	return err
}
_ = node
_ = restored
```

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

## 参数与组成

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
- 组框与成员关系分开存：`Group.Rect`、`Title`、`Color`、`Collapsed` 用 `NewSetGroupStates` 修改，成员的 `Node.Group` 用 `NewSetNodeGroups` 修改；`NewEmptyGroupCommand` 添加空组。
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
