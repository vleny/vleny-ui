---
title: "NavItem"
summary: "侧栏的一行，折叠时只画居中图标。"
kind: "函数"
order: 2
source: "https://github.com/vleny/vleny-ui/blob/main/ui/navpane.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#NavItem"
---
侧栏里的一行，点击后把 `id` 写进侧栏的选中指针，并显示 `label`（可有前导图标）。行高、圆角和 8 的间距与其它控件行相同。悬停填充与点击由 MyGo 提供；选中行按 Fluent 2 的方式标记：前缘的 accent 竖条和加粗的标签，行本身不加填充。竖条由 `NavPane` 统一绘制在一行之上，换选时不会随行建出来又消失。

## 签名

```go title="func" sig
func NavItem(c *ui.Context, id, label string, p NavItemProps) ui.Element
```

## 用法

```go title="view.go"
vui.NavItem(c, "inbox", "收件箱", vui.NavItemProps{
	Icon:     vui.Icon("list-checks"),
	Badge:    "12",
	Selected: &selected,
	Folded:   folded,
})
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Icon | *ui.SVG | 行首图标；`nil` 不画。 |
| Badge | string | 行尾的计数提示；空字符串不画。它对辅助技术隐藏，重要计数要写进标签。 |
| Selected | *string | 传给 `NavPane` 的同一个选中指针；当它等于 `id` 时侧栏把选中条画在这一行；`nil` 不画。 |
| Folded | bool | 画成折叠轨道的行：只有居中图标，`label` 成为提示与无障碍名称。折叠行不显示计数，也不参与首字母跳转。 |

- 折叠行如果没有图标就什么都不显示。
- 选中条是 4px 的 accent 竖条，画在行内前缘的垂直居中处，不影响行内容的位置。
- 换选时竖条不直接平移：它先探出朝向新行的那条边、跨过两行之间的间距，再收回另一条边落定，借 WinUI 3 导航栏的节奏；减少动效或关闭动画时一步到位。
- 选中行平时不改变底色，悬停时和其它行一样有悬停填充；选中标记是竖条、加粗标签和品牌色图标，侧栏焦点进出不改变它。
