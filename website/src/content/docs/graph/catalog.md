---
title: "类型目录"
summary: "把数据类型、节点定义与转换导出成 JSON，供其他框架读取并实现等价的节点编辑界面。"
entries:
  - "EncodeCatalog"
  - "DecodeCatalog"
  - "CatalogFormat"
  - "CatalogVersion"
order: 5
source: "https://github.com/vleny/vleny-ui/blob/main/ui/graph/catalog.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui/graph#EncodeCatalog"
---

## 用法

存档记录图的实例，类型目录记录这些实例可以引用哪些类型：数据类型的名字、节点类型的名称、分类、默认尺寸、声明端口与转换。两者都是语言无关 JSON，外部框架读同一份目录就能列出节点面板、按声明端口画连线。

### 导出

```go title="catalog.go"
data, err := graph.EncodeCatalog(reg)
if err != nil {
	return err
}
if err := os.WriteFile("catalog.json", data, 0o644); err != nil {
	return err
}
```

`nil` 注册表编码为空目录，不报错。输出按 ID 排序，同一份注册表每次得到相同字节；适合进版本库或做构建产物。

### 在另一个框架里使用

读取方检查 `format` 是否为 `"vleny.nodegraph.catalog"`，再看 `version` 是否高于自己支持的版本。之后可以：

- 用 `nodes` 建节点面板：`name` 作标题，`category` 分组，`size` 作默认尺寸。
- 用每个节点类型的 `inputs` / `outputs` 画端口与端口标签；方向由所在数组决定，端口项本身不重复写 `direction`。
- 用 `conversions` 判断连线是否兼容：`explicit` 为真时允许连接但需要确认，为假时是隐式转换。
- 用 `types` 显示数据类型名称，或做端口着色。

### 读回 Go 注册表

```go title="catalog.go"
reg, err := graph.DecodeCatalog(data)
if err != nil {
	return err
}
```

`DecodeCatalog` 返回的注册表只有声明部分；节点类型迁移是函数，仍由调用方在代码里注册。用它读取图存档时，旧版本节点在补注册迁移前会成为占位节点。

### 目录不包含什么

运行态、视图、选中与迁移函数都不进入目录；画布文案与颜色仍由调用方和主题提供。目录也不解释业务含义，`category`、端口 `default` 与转换规则只是原样保存。

## 签名

```go title="func" sig
const CatalogFormat = "vleny.nodegraph.catalog"
const CatalogVersion = 1

func EncodeCatalog(reg *Registry) ([]byte, error)
func DecodeCatalog(data []byte) (*Registry, error)
```

## 参数

顶层字段：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `format` | string | 固定为 `"vleny.nodegraph.catalog"`，用于区分图存档与剪贴板文档。 |
| `version` | number | 目录格式版本；高于本构建的版本拒绝读取。 |
| `types` | array | 数据类型，按 ID 排序。 |
| `nodes` | array | 节点类型定义，按 ID 排序。 |
| `conversions` | array | 类型转换，先按 `from` 再按 `to` 排序。 |

数据类型：`id`、`name`。

节点类型：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `id` | string | 类型 ID，即存档中节点的 `type`。 |
| `name` | string | 显示名；空时界面可用 `id`。 |
| `version` | number | 当前类型版本，对应节点的 `typeVersion`。 |
| `category` | string | 节点面板的分组文字，模型不解释。 |
| `size` | object | `{"w","h"}` 默认尺寸；缺失或零表示由布局决定。 |
| `inputs` | array | 输入端口声明，见下表。 |
| `outputs` | array | 输出端口声明，字段与输入相同。 |

端口声明：`key`、`name`、`dataType`、`maxConnections`、`required`、`default`。方向不重复写入每个端口：`inputs` 中的端口是输入，`outputs` 中的是输出。

转换：`from`、`to`、`explicit`。`explicit` 为 `true` 时连接允许但需要确认；为 `false` 时隐式转换。

## 行为与约束

- 输出是确定的：数据类型与节点类型按 ID 排序，转换按 `from`、`to` 排序。
- `nil` 注册表编码为空目录，不报错。
- 节点类型迁移不进入目录；`DecodeCatalog` 得到的注册表没有迁移链，旧版本节点读取时成为占位节点，直到调用方补注册迁移。
- 读取是用户输入路径：空 ID、重复数据类型、重复节点类型、空端口键、同一节点类型内重复端口键、重复转换以及 `"*"` 转换都返回错误，不 panic。
- `version` 缺失按 0 处理；负值或 0 在读入时把节点类型 `version` 归一为 1。
- 输出端口的 `required` 在写出与读入时都归一为 `false`，与 `AddPort` 的规则一致。
- `default` 按 JSON 值原样保存；目录不解释业务含义，也不携带执行语义。
- 目录不包含运行态、视图或选中；画布文案与颜色仍由调用方和主题提供。
