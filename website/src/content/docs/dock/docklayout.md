---
title: "DockLayout"
summary: "带 schema 版本的分栏树、边缘面板、浮窗与最大化标签组。"
kind: "类型"
order: 1
source: "https://github.com/vleny/vleny-ui/blob/main/ui/dock.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#DockLayout"
---
一份完整的停靠布局：分栏与标签组的树、贴边面板、浮窗，以及被最大化的标签组。调用方持有它，可以直接用 `encoding/json` 序列化。

## 签名

```go title="type" sig
type DockLayout struct {
    Version   int
    Root      *DockNode
    Borders   []DockBorder
    Floating  []DockFloat
    Maximized string
}
```

## 用法

```go title="view.go"
layout := &vui.DockLayout{
	Root: vui.NewDockTabset(vui.DockTab{ID: "files", Title: "文件"}),
}
data, err := vui.DockEncode(layout)
if err == nil {
	app.savedLayout = data
}

back, err := vui.DockDecode(app.savedLayout, vui.DockMigrations{
	// 旧版本存档需要的迁移步骤，按源版本登记。
})
if err == nil {
	layout = back
}
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Version | int | 存档的 schema 版本。`0` 表示编号之前的旧形态，按当前版本读取；`DockEncode` 写 `DockSchemaVersion`。 |
| Root | *DockNode | 分栏与标签组的树；`nil` 时 dock 只画边缘与浮窗。 |
| Borders | []DockBorder | 贴边的面板；每边最多一个。 |
| Floating | []DockFloat | 浮窗，按顺序画在树与边缘之上。 |
| Maximized | string | 单独显示的标签组 ID；空字符串表示不最大化。 |

## 版本与迁移

```go title="type"
const DockSchemaVersion = 1

type DockMigration func(raw map[string]any) (map[string]any, error)
type DockMigrations map[int]DockMigration

func DockEncode(l *DockLayout) ([]byte, error)
func DockDecode(data []byte, m DockMigrations) (*DockLayout, error)
func DockValidate(l *DockLayout) error
func DockClone(l *DockLayout) *DockLayout
```

| 函数 | 说明 |
| --- | --- |
| `DockEncode` | 校验后按当前版本序列化；重复 ID 等无法再读回的结构返回错误，不写文档。 |
| `DockDecode` | 读取任意旧版本：按版本递增运行 `DockMigrations` 的步骤，再校验、修正下标与比例。缺步骤、版本过新、重复 ID 都是错误。 |
| `DockValidate` | 只报告真正无法绘制的问题：重复的非空 ID、同一边的重复边界面板、负版本号。 |
| `DockClone` | 深拷贝，用来保存命名视角或“重置为默认”，不与当前布局共享节点。 |

迁移步骤拿到的是解码后的 JSON 对象，在进入 `DockLayout` 之前运行；这样新版本删掉的字段也还能读到。键是源版本，例如将来从 1 升到 2 就登记 `1`。

- 结构不带运行时状态，所有字段都可序列化；保存与恢复由调用方负责，持久化格式用 `DockEncode`/`DockDecode`。
- 拖放会改写这份结构，所以传给 `Dock` 的应该是调用方持有的指针，而不是每帧新建的值。
