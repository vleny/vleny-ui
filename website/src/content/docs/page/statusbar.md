---
title: "StatusBar"
summary: "窗口底部状态带：前缘与后缘分组的条目、图标、色调、进度、紧凑形态与禁用。"
entries:
  - "StatusBar"
  - "StatusBarProps"
  - "StatusItem"
  - "StatusItemProps"
  - "StatusLeading"
  - "StatusTrailing"
  - "StatusDivider"
  - "StatusSpacer"
order: 3
source: "https://github.com/vleny/vleny-ui/blob/main/ui/statusbar.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#StatusBar"
---

| 入口 | 用途 |
| --- | --- |
| [`StatusBar`](#statusbar) | 窗口底部的状态带，条目由调用方填充。 |
| [`StatusLeading`](#statusleading) | 前缘分组，放整个程序的状态。 |
| [`StatusTrailing`](#statustrailing) | 后缘分组，放当前上下文的状态。 |
| [`StatusItem`](#statusitem) | 一条状态：文字、图标、色调、动作与进度。 |
| [`StatusDivider`](#statusdivider) | 两组条目之间的短竖线。 |
| [`StatusSpacer`](#statusspacer) | 不用分组时推开的空隙。 |

## 用法

### StatusBar

状态带固定 28 高，顶部一条发丝线，背景取窗口画布。条目分两组：`StatusLeading` 靠前，`StatusTrailing` 靠后；后缘分组会自动占据剩余空间，即使没有前缘分组也贴在后缘。

```go title="view.go"
vui.StatusBar(vui.StatusBarProps{Label: "窗口状态"}, func() {
	vui.StatusLeading(func() {
		vui.StatusItem("就绪", vui.StatusItemProps{Icon: vui.Icon("circle-check")})
		vui.StatusItem("main", vui.StatusItemProps{
			Icon:    vui.Icon("git-branch"),
			Tooltip: "当前分支",
			OnClick: openBranches,
		})
	})
	vui.StatusTrailing(func() {
		vui.StatusItem("UTF-8", vui.StatusItemProps{})
		vui.StatusItem("Go", vui.StatusItemProps{Tone: vui.ToneSuccess})
	})
})
```

### StatusLeading

前缘分组。放连接、分支、问题数这类属于整个程序的状态。

```go title="view.go"
vui.StatusLeading(func() {
	vui.StatusItem("3 个问题", vui.StatusItemProps{
		Icon:   vui.Icon("circle-alert"),
		Tone:   vui.ToneWarning,
		Filled: true,
	})
})
```

### StatusTrailing

后缘分组。放光标位置、编码、语言这类上下文状态；它自带前方向的自动外边距，在左右书写方向下都贴住后缘。

```go title="view.go"
vui.StatusTrailing(func() {
	vui.StatusItem("行 12，列 4", vui.StatusItemProps{})
	vui.StatusItem("UTF-8", vui.StatusItemProps{})
})
```

### StatusItem

一条状态。带 `OnClick` 时是可点击的按钮，点击、Enter 与 Space 都会执行；不带的条目是纯信息，不进 Tab 顺序，也不会被画成禁用控件。

```go title="view.go"
// 信息：光标位置跟随信号，不重建状态带。
vui.StatusItem(cursorText, vui.StatusItemProps{
	Icon: vui.Icon("text-cursor"),
})

// 动作：图标 + 文字，悬停有填充，键盘可操作。
vui.StatusItem("同步", vui.StatusItemProps{
	Icon:    vui.Icon("refresh-cw"),
	Tooltip: "立即同步",
	OnClick: syncNow,
})
```

色调与强调底色：

```go title="view.go"
vui.StatusItem("构建失败", vui.StatusItemProps{
	Tone:   vui.ToneError,
	Filled: true,
	Icon:   vui.Icon("circle-alert"),
	OnClick: openBuildLog,
})
```

后台任务用 `Progress` 画一只转动的 spinner；文字仍然要说明在做什么：

```go title="view.go"
vui.StatusItem("正在索引", vui.StatusItemProps{
	Progress: true,
	Tone:     vui.ToneInfo,
})
```

窗口窄时用 `Compact` 只留图标；文字自动成为无障碍名，没有 `Tooltip` 时也成为提示：

```go title="view.go"
vui.StatusItem("分支", vui.StatusItemProps{
	Icon:    vui.Icon("git-branch"),
	Compact: true,
	Tooltip: "当前分支：main",
	OnClick: openBranches,
})
```

长路径用 `MaxWidth` 从中间省略，完整文字在没有 `Tooltip` 时作为提示：

```go title="view.go"
vui.StatusItem(activeFile, vui.StatusItemProps{
	Icon:     vui.Icon("file-text"),
	MaxWidth: 240,
})
```

窗口窄时按重要度从低到高隐藏条目，而不是让它们跑出状态带：

```go title="view.go"
vui.StatusItem("行 12，列 4", vui.StatusItemProps{HideBelow: 720})
vui.StatusItem("UTF-8", vui.StatusItemProps{HideBelow: 560})
```

禁用动作与解释：

```go title="view.go"
vui.StatusItem("发布", vui.StatusItemProps{
	Icon:        vui.Icon("cloud-upload"),
	OnClick:     publish,
	Disabled:    true,
	DisabledTip: "没有可发布的版本",
})
```

### StatusDivider

两组条目之间的短竖线，带 separator 角色。

```go title="view.go"
vui.StatusLeading(func() {
	vui.StatusItem("main", vui.StatusItemProps{Icon: vui.Icon("git-branch")})
	vui.StatusDivider()
	vui.StatusItem("3 个问题", vui.StatusItemProps{Icon: vui.Icon("circle-alert")})
})
```

### StatusSpacer

不用两个分组时，用可伸展的空隙把左右两段推开。两个分组已经自带边缘，不需要它。

```go title="view.go"
vui.StatusBar(vui.StatusBarProps{Label: "窗口状态"}, func() {
	vui.StatusItem("就绪", vui.StatusItemProps{})
	vui.StatusSpacer()
	vui.StatusItem("100%", vui.StatusItemProps{})
})
```

## 签名

### StatusBar

```go title="func" sig
func StatusBar(p StatusBarProps, body func()) ui.Element
```

### StatusLeading

```go title="func" sig
func StatusLeading(body func()) ui.Element
```

### StatusTrailing

```go title="func" sig
func StatusTrailing(body func()) ui.Element
```

### StatusItem

```go title="func" sig
func StatusItem[V ui.StringValue](text V, p StatusItemProps) ui.Element
```

### StatusDivider

```go title="func" sig
func StatusDivider() ui.Element
```

### StatusSpacer

```go title="func" sig
func StatusSpacer() ui.Element
```

## 参数

### StatusBarProps

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Label | string | 状态带分组的无障碍名；空字符串不命名。 |

### StatusItemProps

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Icon | *ui.SVG | 文字前的图标；`nil` 不画。图标是装饰，名字仍来自文字或 `Label`。 |
| Tooltip | string | 悬停或键盘聚焦时的提示，也是无障碍描述。文字是字符串时，紧凑条目或长文本在空字符串下取文字本身。 |
| Label | string | 无障碍名，覆盖可见文字；空字符串让文字成为名字。纯图标条目需要它。 |
| Tone | Tone | 状态含义；零值是安静的中性色。 |
| Filled | bool | 画出色调的浅色底，用于需要被看见的问题。 |
| Progress | bool | 在图标前画转动的 spinner，表示未知长度的后台工作。 |
| Compact | bool | 只留图标；文字仍是无障碍名。没有图标时保留文字。 |
| MaxWidth | float32 | 文字宽度上限，超出时中间省略；零值不设上限。 |
| HideBelow | float32 | 窗口窄于这个 DIP 宽度时隐藏条目；零值不隐藏。按重要度从低到高设阈值。 |
| Disabled | bool | 禁用动作：不可点击、不可聚焦，并变暗。只对有 `OnClick` 的条目生效。 |
| DisabledTip | string | 禁用原因，挂在外层包装上。 |
| OnClick | func() | 条目动作；`nil` 表示纯信息。 |

## 行为与约束

### StatusBar

- 在 `Shell` 的 `Status` 槽里调用，或直接放在窗口底部。
- 带高固定 28，条目高 24；顶部发丝线算在带高内。
- `Label` 只命名分组，不显示在界面上；可见文字一律由调用方给出。
- 条目的显示顺序就是调用顺序，组内同样；库不按优先级重排，也不自动折叠。窄窗口用 `Compact`、`HideBelow`、`MaxWidth` 或调用方自己的响应式分支收敛条目。

### StatusItem

- `text` 接受字符串、函数、信号、memo 与 async；光标、行列等变化不需要重建状态带。
- 带 `OnClick` 的条目由 `ButtonBase` 提供按钮角色、焦点环，以及点击、Enter 和 Space。
- `Tone` 只改前景色；`Filled` 才加底色。颜色不是唯一的信息，文字必须说出状态。
- `Progress` 的 spinner 是视觉提示，对无障碍隐藏；读取者需要文字或 `Label` 说明正在运行什么。
- `Compact` 在没有图标时退回文字，避免留下一个既看不见也点不到的空条目。
- `MaxWidth` 从中间省略，保留路径的首尾；文字是字符串且没有 `Tooltip` 时，完整文字成为提示。
- `Disabled` 只对有动作的条目生效；纯信息条目用色调表达状态，不画成禁用控件。
- 文字、图标与进度都为空时返回空元素，不占位。
