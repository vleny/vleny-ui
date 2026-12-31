---
title: "Tree"
summary: "树形列表，选中 ID 写回调用方。"
entries:
  - "Tree"
order: 5
source: "https://github.com/vleny/vleny-ui/blob/main/ui/tree.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Tree"
---

## 用法

层级列表，`*ui.Signal[string]` 保存选中行 ID 时显示选中，`*ui.Set[string]` 保存展开的分支。焦点、Tab、方向键、Home / End、首字母跳转、展开 / 收起和树语义由 MyGo 提供；库负责行的盒子、颜色和箭头。点击行、Enter 或 Space 选中该行并调用 `OnActivate`。

```go title="view.go"
selected := ui.NewSignal("src")
open := ui.NewSet("src")

items := []vui.TreeItem{
	{ID: "src", Label: "src", Icon: "package", Children: []vui.TreeItem{
		{ID: "src-main", Label: "main.go", Icon: "info"},
		{ID: "src-ui", Label: "ui.go", Icon: "info"},
	}},
	{ID: "readme", Label: "README.md", Icon: "info", Badge: "M"},
}

vui.Tree(items, nil, nil, nil).Select(selected).Expanded(open).
	OnActivate(func(item vui.TreeItem) { openFile(item.ID) }).
	Label("文件")
```

## 签名

```go title="func" sig
func Tree(roots []TreeItem, key func(TreeItem) string, children func(TreeItem) []TreeItem, row func(item TreeItem, r ui.TreeRow)) *ui.TreeElement[TreeItem, string]
```

## 参数

### TreeItem

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| ID | string | 行的 key，在同一棵树里必须唯一。 |
| Label | string | 行文字与无障碍名称。 |
| Icon | string | 内嵌图标名，空字符串不画。树可能来自存档，不存在的名字只丢图标，不 panic。 |
| Children | []TreeItem | 子项；`nil` 时不画展开箭头，空切片仍可展开。 |
| Badge | string | 行尾的视觉提示，对辅助技术隐藏；重要计数写进 `Label`。 |

### 数据与行

| 参数 | 类型 | 说明 |
| --- | --- | --- |
| key | func(TreeItem) string | 行的稳定键；`nil` 用 `TreeItem.ID`。 |
| children | func(TreeItem) []TreeItem | 子项来源；`nil` 用 `TreeItem.Children`。 |
| row | func(TreeItem, ui.TreeRow) | 行内容；`nil` 画库的图标、文字与徽标。 |

## 行为与约束

- 展开状态是调用方的 `*ui.Set[string]`，用 `.Expanded(set)` 传入；不传时树自持展开集合，调用方读不到。
- 选中状态是调用方的 `*ui.Signal[string]`，用 `.Select(selected)` 传入；多选用 `.SelectMany(*ui.Set[string])`。
- 每个 item 要有自己的 ID；重复 ID 是同父重复 key，MyGo 会记日志并在 Inspector 报出，不会 panic。
- 条目是否变化用 `TreeItem.Equal` 比较：ID、Label、Icon、Badge 与按序的子项都相同才算未变，相等的条目保留原行；`nil` 子项（叶）与空切片（空分支）不相等。
- `Children` 为 `nil` 的叶节点不画箭头；空切片仍是空分支，可以展开。展开箭头在行尾，与 [Collapsible](/components/navigation/collapsible/) 的披露标记同一位置。
- 行有悬停填充与按下填充；选中行是低调填充加左缘强调条，键盘聚焦时不额外描边。
- 返回根元素用调用方的 `Label` 命名整棵树。
- 手指在树内拖动会清除焦点并收起软键盘。
