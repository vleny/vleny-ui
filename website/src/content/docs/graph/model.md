---
title: "图模型"
summary: "ui/graph：节点、端口、边、组、注释、校验、命令与版本化存档。"
entries:
  - "Graph"
  - "Registry"
  - "Runtime"
  - "History"
  - "Selection"
  - "Bundle"
  - "Path"
  - "Clipboard"
  - "Command"
  - "GroupState"
  - "SetGroupStatesCommand"
  - "SetNodeGroupsCommand"
  - "NewGroup"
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

id, err := g.NewNode(reg, "add", graph.Pt(40, 40))
if err != nil {
	return err
}

data, err := graph.Encode(g)
if err != nil {
	return err
}
restored, err := graph.Decode(data)
```

## 签名

```go title="func" sig
func New() *Graph
func Encode(g *Graph) ([]byte, error)
func Decode(data []byte) (*Graph, error)
```

## 参数与组成

| 类型 | 说明 |
| --- | --- |
| `Graph` | 拥有节点、端口、边、组、注释、扎带、书签、变量与子图；直接读 map，修改走方法或命令。 |
| `Bundle` | 扎带：一个锚点与一组成员边。边穿过锚点只为收束画面，不属于连接规则；同一条边可以穿过多个扎带。 |
| `Path` | 一条边的整条路线，由一到多段三次曲线首尾相接。未打扎带时只有一段，穿过扎带后每两个锚点之间各一段。 |
| `Registry` | 数据类型、转换、节点定义与节点类型迁移。`nil` 注册表接受未知类型。 |
| `History` | 有界撤销与重做栈；同一手势的命令会合并。 |
| `Selection` | 各实体 ID 的集合，可克隆、切换与按类型读取。 |
| `Command` | `Apply` / `Revert` / `Label` / `Merge`；所有编辑都能撤销。 |
| `Clipboard` | 跨图复制的内容；粘贴时重映射 ID，保留内部边，以及成员边全部落入选区的扎带。 |
| `Runtime` | 活动节点与边、端口值、错误、断点、暂停与当前节点；独立于存档，不执行图。 |

## 行为与约束

- 图改动必须走 `Graph` 方法、`Command` 或 `History`，否则空间索引与修订号会落后。
- 节点参数用 `NewSetNodeData` 生成命令；同一 `gesture` 的连续修改会合并成一步。
- 组框与成员关系分开存：`Group.Rect`、`Title`、`Color`、`Collapsed` 用 `NewSetGroupStates` 修改，成员的 `Node.Group` 用 `NewSetNodeGroups` 修改；`NewGroup` 添加空组。
- 删除节点会原子清理依附的边与悬空引用；单独删除边不会删除端口。
- 边可以带 `Label`，随图存档；`NodeEditor` 默认画在中点，文本与自绘形态由画布决定。
- 连接前可用 `CheckConnect` 得到允许 / 拒绝原因；`Graph.AddEdge` 会再校验一次。
- 序列化带 `schemaVersion` 与节点类型版本；配合注册表读取时，未知类型与已弃用类型成为占位节点，不丢数据。
- `Runtime` 不写入 `Encode` 的结果。
- 模型不是并发安全的；一个图只在一个线程上编辑。
