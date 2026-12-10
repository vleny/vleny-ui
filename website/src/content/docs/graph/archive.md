---
title: "存档格式"
summary: "图存档的 JSON 结构、字段含义、枚举值与版本迁移规则。"
entries:
  - "Encode"
  - "EncodeIndent"
  - "Decode"
  - "DecodeWith"
  - "DecodeOptions"
  - "Migration"
  - "DefaultMigrations"
  - "CurrentSchemaVersion"
order: 4
source: "https://github.com/vleny/vleny-ui/blob/main/ui/graph/serialize.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui/graph#Encode"
---

## 用法

图存档是一份版本化 JSON，字段为语言无关的 camelCase。别的框架不需要 Go 代码，照字段就能重建节点、端口与连线；Go 程序用 `Encode` / `Decode` 读写同一份文件。

### 保存

```go title="save.go"
data, err := graph.Encode(g)
if err != nil {
	return err
}
if err := os.WriteFile(path, data, 0o644); err != nil {
	return err
}
st.History.MarkSaved()
```

`Encode` 只产生字节；路径、文件权限与冲突策略属于宿主。保存成功后调用 `History.MarkSaved`，`History.Dirty` 才会复位；保存失败时不要复位，否则未落盘的变化会被当成已保存。需要可读的缩进文件用 `EncodeIndent`。

### 读取

```go title="load.go"
g, err := graph.DecodeWith(data, graph.DecodeOptions{Registry: reg})
if err != nil {
	return err
}
```

`Decode` 使用默认迁移与无类型注册表：它不判断节点类型是否存在，原样保留 `type`、端口与 `data`。传入注册表的 `DecodeWith` 才会检查类型、运行节点类型迁移，并把无法解析的节点标成占位节点。

### 迁移

迁移分两层：

- 文档格式迁移用 `Migration`，改的是解码前的原始 JSON 对象，`From` / `To` 是 `schemaVersion`。`DefaultMigrations()` 把未版本化的旧文档升到 1；自定义迁移用 `DecodeOptions.Migrations` 传入，显式空切片表示不迁移。高于 `CurrentSchemaVersion` 的文件直接拒绝，不猜字段。
- 节点类型迁移注册在 `Registry` 里，按节点的 `typeVersion` 升级数据与端口。注册表里没有对应版本链时，节点成为占位节点，数据不丢。

```go title="migrate.go"
reg.RegisterMigration(graph.NodeTypeMigration{
	Type: "blur", From: 1, To: 2,
	Apply: func(g *graph.Graph, n *graph.Node) error {
		if n.Data == nil {
			n.Data = map[string]any{}
		}
		if _, ok := n.Data["radius"]; !ok {
			n.Data["radius"] = 8
		}
		return nil
	},
})
```

节点类型本身也要把 `Version` 声明为 2，迁移链的终点才与定义一致；读取旧文件时，`1 → 2` 的步骤在解码后运行，读完的节点已是当前版本。节点类型版本高于当前定义时同样成为占位节点，避免用新代码误读未来数据。

### 存档里没有的东西

选中、视口、撤销历史与运行态（`Runtime`）都不写入存档：同一份文件可以在两个窗口以不同视图打开，调试覆盖层也不会污染用户保存的图。读取后需要保留这些状态时，由 `NodeEditorState` 与 `graph.Runtime` 各自维护。

## 签名

```go title="func" sig
const CurrentSchemaVersion = 1

func Encode(g *Graph) ([]byte, error)
func EncodeIndent(g *Graph, indent string) ([]byte, error)
func Decode(data []byte) (*Graph, error)
func DecodeWith(data []byte, opts DecodeOptions) (*Graph, error)
func DefaultMigrations() []Migration

type DecodeOptions struct {
	Registry   *Registry
	Migrations []Migration
}

type Migration struct {
	From  int
	To    int
	Apply func(map[string]any) error
}
```

## 参数

顶层字段：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `schemaVersion` | number | 文档版本；缺失按 0 处理，再经迁移升到当前版本。 |
| `rules` | object | 连接策略，见下表；零值时为 `{}`，字段本身仍写出。 |
| `nextId` | number | 下一次分配的实体 ID；重读后保持 ID 不重复。 |
| `nodes` | array | 节点，见「节点」。 |
| `ports` | array | 端口，见「端口」。 |
| `edges` | array | 边，见「边」。 |
| `groups` | array | 组。 |
| `annotations` | array | 注释。 |
| `bundles` | array | 扎带：锚点与成员边，见「扎带」。 |
| `bookmarks` | array | 书签（命名视口）。 |
| `variables` | array | 图级变量。 |
| `subgraphs` | array | 子图定义，`graph` 字段递归同一结构。 |

`rules` 字段：`acyclic`、`allowSelfLoops`、`skipTypeCheck`、`rejectConversions`、`maxFanIn`、`maxFanOut`；布尔字段为 `true` 时写出，数值为零时省略。

节点：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `id` | number | 节点 ID，非零且在同一层图内唯一。 |
| `type` | string | 节点类型 ID；未知类型读入后成为占位节点。 |
| `typeVersion` | number | 保存时的类型版本，用于节点类型迁移。 |
| `title` | string | 标题。 |
| `position` | object | `{"x","y"}`，世界坐标。 |
| `size` | object | `{"w","h"}`；缺失或零表示按类型默认与内容排版。 |
| `z` | number | 叠放次序。 |
| `collapsed` | bool | 折叠后只画标题栏。 |
| `disabled` | bool | 禁用。 |
| `bypassed` | bool | 旁路。 |
| `placeholder` | bool | 类型或版本无法解析；端口与数据保留。 |
| `group` | number | 所属组 ID。 |
| `subgraph` | number | 托管的子图定义 ID。 |
| `missingSubgraph` | number | 定义已缺失时保留的原引用。 |
| `boundary` | array | `{"hostPort","innerPort"}`，宿主代理端口到子图内部端口的映射。 |
| `ports` | array | 该节点端口 ID 的顺序列表。 |
| `data` | object | 节点参数，模型不解释，按 JSON 原样保存。 |

端口：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `id` | number | 端口 ID，非零且唯一。 |
| `node` | number | 所属节点 ID。 |
| `key` | string | 节点内稳定键，复制与序列化后仍有效。 |
| `name` | string | 显示名；空时界面回退到 `key`。 |
| `direction` | number | `1` 为输入，`2` 为输出。 |
| `dataType` | string | 数据类型 ID；`"*"` 匹配任意类型，缺失表示未声明。 |
| `maxConnections` | number | 连接上限；`-1` 表示不限。`AddPort` 把 0 归一为 1（输入）或 `-1`（输出）。 |
| `required` | bool | 输入必须连接；输出恒为 `false`。 |
| `index` | number | 同一方向内的序号。 |
| `default` | any | 未连接时使用的默认值。 |

边：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `id` | number | 边 ID，非零且唯一。 |
| `from` | number | 起点端口 ID，必须是输出端口。 |
| `to` | number | 终点端口 ID，必须是输入端口。 |
| `label` | string | 可选标签，由画布决定是否绘制。 |
| `points` | array | 可选转折点，每项 `{"x","y"}`，从 `from` 到 `to` 顺序排列；只影响走线与命中，不改变连接。 |

组、注释、扎带、书签与变量：

| 实体 | 字段 |
| --- | --- |
| `groups` | `id`、`title`、`rect`（`x`/`y`/`w`/`h`）、`color`、`collapsed` |
| `annotations` | `id`、`text`、`rect`、`color`、`anchor`（锚定节点 ID） |
| `bundles` | `id`、`at`（锚点 `x`/`y`）、`title`、`color`、`edges`（成员边 ID 数组） |
| `bookmarks` | `id`、`name`、`position`、`zoom` |
| `variables` | `name`、`type`、`default`、`exposed`、`scope` |
| `subgraphs` | `id`、`name`、`graph`（递归的完整存档，含自己的 `schemaVersion` 与 `nextId`） |

## 行为与约束

- 输出是确定的：节点、端口、边等实体按 ID 排序，`encoding/json` 保证对象键有序。
- `Graph` 实现了 `MarshalJSON` / `UnmarshalJSON`，直接 `json.Marshal(g)` 也得到完整文档；`Encode` / `EncodeIndent` 仍是首选，因为它们把 nil 图变成显式错误。
- 文件版本高于 `CurrentSchemaVersion` 时拒绝读取，不猜测字段。
- 迁移函数在字段解码前修改原始 JSON 对象，可以读取后续版本删掉的字段；`DecodeOptions.Migrations` 为 `nil` 时用 `DefaultMigrations`，显式的空切片表示不迁移。嵌套子图定义也走同一条迁移链。
- 用 `DecodeWith` 传入注册表时，未知节点类型、找不到迁移链或迁移失败会把节点标为 `placeholder`，端口与 `data` 原样保留，不静默删除；无注册表的 `Decode` 不判断类型，保留原字段。
- 读入后校验结构引用：端口必须属于其节点，节点列出的端口必须存在且归属一致，边的两端端口必须存在。违反时整份文档报错。
- 引用修复只用于非用户数据：节点指向的组不存在时清空 `group`；子图定义缺失时写入 `missingSubgraph` 并标为占位。
- 扎带不是连接：指向已不存在边的成员被丢弃，同一扎带内重复的成员只保留一次；成员全部丢失后保留空扎带（`AddBundle` 也允许空扎带）。一条边可以出现在多个扎带里。
- `Decode` 不替调用方执行图策略校验；环、类型不兼容、必需输入未连接等由 `Validate` 报告。
- 选中、视口、撤销历史与运行态（`Runtime`）不写入存档。
- 子图定义递归保存完整图；宿主节点的 `boundary` 指向宿主端口与内部端口，读取方按此还原折叠前的连接。
- `nextId` 只用于保持 ID 分配连续；缺失时按当前最大 ID 重建。
