---
title: "NavPane"
summary: "导航侧栏的 parts、分组与条目，以及折叠按钮与自动折叠判断。"
entries:
  - "NavPane"
  - "NavPaneParts"
  - "NavPaneProps"
  - "NavItemProps"
  - "NavFoldButton"
  - "NavAutoFolded"
order: 0
source: "https://github.com/vleny/vleny-ui/blob/main/ui/navpane.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#NavPane"
---

| 入口 | 用途 |
| --- | --- |
| [`NavPane`](#navpane) | 构建侧栏的 parts，`Root` 是侧栏本体。 |
| [`Item`](#item) | 在 `Root` 或分组里建一行。 |
| [`Section`](#section) | 建一个分组，`body` 里继续建行。 |
| [`NavFoldButton`](#navfoldbutton) | 只翻转调用方的折叠状态。 |
| [`NavAutoFolded`](#navautofolded) | 回答窗口是否窄于折叠阈值。 |

## 用法

### NavPane

返回侧栏的 parts：`Root` 是侧栏本体，固定宽度、8 的内边距、2 的组间距、容器表面，以及父布局留给它的全高。调用方在 `Root` 下用 `Item` 与 `Section` 建分组和条目，`selected` 是当前选中项的 ID。

选择与折叠状态归 parts：`Item` 不再接收选中信号或折叠标志。点击与按键选择、首字母跳转、树角色和行的悬停填充由 MyGo 提供；选中条画在行之上，换选时先跨向新行再收回后缘，选中行的加粗标签也由库画。

`BeforeSelect` 在换选之前拿到目标 ID，返回 `false` 就拒绝这次跳转：当前页的数据出错或还有操作没完成时，可以用它把用户留在原处。

```go title="view.go"
selected := ui.NewSignal("overview")

tree := vui.NavPane(selected, vui.NavPaneProps{Label: "主导航"})
tree.Root.Children(func() {
	tree.Section("基础", nil, func() {
		tree.Item("overview", "概览", vui.NavItemProps{Icon: vui.Icon("star")})
		tree.Item("settings", "设置", vui.NavItemProps{Icon: vui.Icon("settings")})
	})
})
```

折叠时把 `NavPaneProps.Folded` 传成真，并给 `Section` 传空标题（或干脆不建分组）；窗口宽度变化时，把这段构建放进 `ui.Dynamic`。

拒绝跳转时把 `BeforeSelect` 交给 `NavPane`，它拿到的是用户想去的 ID：

```go title="view.go"
tree := vui.NavPane(selected, vui.NavPaneProps{
	Label: "主导航",
	BeforeSelect: func(id string) bool {
		return !recordFailed // 数据异常时留在当前页
	},
})
tree.Root.Children(func() { /* 分组与条目 */ })
```

### Section

标题下的一个条目分组，`open` 为真时显示；`nil` 表示保持展开。可折叠分组的标题尾部始终显示一个 chevron，随开合转动；MyGo 只在指针停在标题上时才画自己的箭头，库用侧栏表面盖住它并画常显的箭头。分组内的条目相对标题再缩进一档，左侧有一条细引导线：引导线随展开的条目出现、折叠时一起消失，让标题和条目读成两级，而不是同一列表里连续的几行。标题切换与层级语义由 MyGo 提供；可折叠分组上方 12 的间距由库加在分组外层的盒子上，箭头方块才能始终贴着标题。

`body` 里用同一个 parts 的 `Item` 建行；`nil` 的 `body` 画空分组。

```go title="view.go"
tree.Root.Children(func() {
	tree.Section("基础", nil, func() {
		tree.Item("overview", "概览", vui.NavItemProps{Icon: vui.Icon("star")})
	})
	tree.Section("数据", dataOpen, func() {
		tree.Item("records", "记录", vui.NavItemProps{Icon: vui.Icon("list-checks")})
	})
})
```

### Item

侧栏里的一行，点击后把 `id` 写进侧栏的选中信号，并显示 `label`（可有前导图标）。行高、圆角和 8 的间距与其它控件行相同。悬停填充与点击由 MyGo 提供；选中行按 Fluent 2 的方式标记：前缘的 accent 竖条和加粗的标签，行本身不加填充。竖条由 `NavPane` 统一绘制在一行之上，换选时不会随行建出来又消失。

行从 parts 取得选中信号和折叠标志：`id` 等于当前选中项时画竖条，折叠时只画居中图标。

```go title="view.go"
tree.Item("inbox", "收件箱", vui.NavItemProps{
	Icon:  vui.Icon("list-checks"),
	Badge: "12",
})
```

### NavFoldButton

放在工具栏或状态栏里的图标按钮：`folded` 为假时显示折叠图标，为真时显示展开图标，点击翻转标志。图标由库选，两个无障碍名称由调用方给。

```go title="view.go"
vui.NavFoldButton(foldedByUser, "折叠导航", "展开导航")
```

### NavAutoFolded

回答窗口是否窄到应该自动折叠侧栏：窄于 `NavFoldWidth`（1280）时为 `true`。调用方把它和自己的手动标志组合。

```go title="view.go"
// foldedByUser is the flag NavFoldButton toggles.
folded := foldedByUser.Get() || (vui.NavAutoFolded() && !userUnfolded)
```

## 签名

### NavPane

```go title="func" sig
func NavPane(selected *ui.Signal[string], p NavPaneProps) *NavPaneParts
```

### Section

```go title="func" sig
func (n *NavPaneParts) Section(title string, open *ui.Signal[bool], body func()) ui.Element
```

### Item

```go title="func" sig
func (n *NavPaneParts) Item(id, label string, p NavItemProps) ui.Element
```

### NavFoldButton

```go title="func" sig
func NavFoldButton(folded *ui.Signal[bool], foldLabel, unfoldLabel string) ui.Element
```

### NavAutoFolded

```go title="func" sig
func NavAutoFolded() bool
```

## 参数

### NavPaneProps

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Width | float32 | 侧栏宽度；零或负数取 `SidebarWidth`。折叠时忽略，取 `SidebarRailWidth`。 |
| Label | string | 侧栏树的辅助技术名称；空字符串不命名。 |
| Folded | bool | 把侧栏画成图标轨；`Item` 建的行都跟随这个标志。 |
| BeforeSelect | func(id string) bool | 点选或按键换选前的拦截，参数是目标 ID；返回 `false` 保持当前选择。`nil` 允许所有换选。 |

### NavItemProps

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Icon | *ui.SVG | 行首图标；`nil` 不画。 |
| Badge | string | 行尾的计数提示；空字符串不画。它对辅助技术隐藏，重要计数要写进标签。 |

## 行为与约束

### NavPane

- `Root` 在调用处挂到当前父元素；`n` 只由同一个 `NavPane` 返回的 parts 建行，选中与折叠由它供给。
- 折叠的侧栏是 56 宽的轨道：每行一个居中图标，标签作为提示和无障碍名称；折叠行不显示计数，也不参与首字母跳转。
- 折叠不做宽度动画：文字在折叠那一帧消失，中间宽度下图标的位置与两端都对不上，动画只会放大这一跳。折叠行的图标按 56 的轨道居中，减两侧 8 的内边距与基座固定画出的 16 图标，余量对半分。
- 折叠时不显示分组标题：给 `Section` 传空标题，或者不建分组。
- 折叠状态由调用方持有；需要开关时用 `NavFoldButton`，窄窗口用 `NavAutoFolded`。
- `BeforeSelect` 覆盖点击、方向键、Home/End 和首字母跳转；返回 `false` 时选中信号不变，侧栏停在原来的行。
- `selected` 为 nil 信号是编程错误，会 panic；侧栏总要有一个选择。
- 空 `Root` 画出空侧栏，不 panic。

### Section

- 空标题仍保留分组语义；折叠侧栏里传空字符串。
- `body` 为 `nil` 时画空分组，可以先出现分组再添加条目。
- 非 `nil` 的 `open` 让分组可折叠，标题尾部的 chevron 常显并随开合转动；`nil` 的 `open` 不画 chevron。

### Item

- 折叠行如果没有图标就什么都不显示。
- 选中条是 4px 的 accent 竖条，画在行内前缘的垂直居中处，不影响行内容的位置。
- 换选时竖条不直接平移：它先探出朝向新行的那条边、跨过两行之间的间距，再收回另一条边落定，借 WinUI 3 导航栏的节奏；减少动效或关闭动画时一步到位。
- 选中行平时不改变底色，悬停时和其它行一样有悬停填充；选中标记是竖条和加粗标签，行内图标与标签同色，侧栏焦点进出不改变它。

### NavFoldButton

- `folded` 为 nil 信号是编程错误，会 panic。
- 按钮只翻转状态；侧栏宽度、条目标签和标题由调用方按标志调整。

### NavAutoFolded

- 它只回答“窗口窄不窄”，不保存任何状态，也不画东西。
- 阈值是库的令牌；页面不要自己写 1280。
