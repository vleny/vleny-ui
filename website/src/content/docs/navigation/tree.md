---
title: "Tree"
summary: "树形列表，选中 ID 写回调用方。"
entries:
  - "Tree"
order: 4
source: "https://github.com/vleny/vleny-ui/blob/main/ui/tree.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Tree"
---

层级列表，`*selected` 保存选中行 ID 时显示选中。焦点、Tab、方向键、Home / End、首字母跳转、展开 / 收起和树语义由 MyGo 提供；库负责行的盒子、颜色和箭头。点击行、Enter 或 Space 会把该行 ID 写进 `*selected`，再调用 `onPick`。

## 用法

```go title="view.go"
items := []vui.TreeItem{
	{ID: "src", Label: "src", Icon: "package", Open: &srcOpen, Children: []vui.TreeItem{
		{ID: "src-main", Label: "main.go", Icon: "info"},
		{ID: "src-ui", Label: "ui.go", Icon: "info"},
	}},
	{ID: "readme", Label: "README.md", Icon: "info", Badge: "M"},
}

vui.Tree(c, &selectedID, items, func(id string) {
	openFile(c, id)
}).Label("文件")
```

## 签名

```go title="func" sig
func Tree(c *ui.Context, selected *string, items []TreeItem, onPick func(id string)) ui.Element
```

## 参数

### TreeItem

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| ID | string | 行的 key，在同一棵树里必须唯一。 |
| Label | string | 行文字与无障碍名称。 |
| Icon | string | 内嵌图标名，空字符串不画。树可能来自存档，不存在的名字只丢图标，不 panic。 |
| Open | *bool | 非 `nil` 时把该项变成分支，`Children` 只在展开时构建；方向键和箭头会设置它。 |
| Children | []TreeItem | 子项；`Open` 为 `nil` 的叶节点不会构建它们。 |
| Badge | string | 行尾的视觉提示，对辅助技术隐藏；重要计数写进 `Label`。 |

## 行为与约束

- `selected` 可以和 `onPick` 一起为 `nil`：树仍可导航，只是没有选中行或不报告。
- 每个 item 要有自己的 ID；重复 ID 是重复 key，Tester 会 panic，应用会记日志。
- 没有子项的分支不画箭头；它没有可展开的内容，看起来仍是普通行。
- 返回根元素用调用方的 `Label` 命名整棵树。
