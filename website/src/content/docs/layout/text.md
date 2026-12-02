---
title: "Text"
summary: "单行次要提示、单行省略文本与键帽。"
entries:
  - "Hint"
  - "EllipsisText"
  - "Keycap"
order: 1
source: "https://github.com/vleny/vleny-ui/blob/main/ui/widgets.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Hint"
---

| 入口 | 用途 |
| --- | --- |
| [`Hint`](#hint) | 单行次要提示。 |
| [`EllipsisText`](#ellipsistext) | 单行省略文本，完整值留在提示里。 |
| [`Keycap`](#keycap) | 不依赖字体覆盖的键帽。 |

## 用法

### Hint

一行次要提示：12 / 18、次要色、单行不换行。适合字段下方或工具条尾部。

```go title="view.go"
vui.Hint(c, "按 Enter 确认，Esc 取消。")
```

### EllipsisText

一行文字，宽度不足时在中间截断，并把完整值放进 tooltip。宽度为零时不设上限，交给布局决定，适合随行伸缩的字段。

```go title="view.go"
vui.EllipsisText(c, f.Path, 320)
vui.EllipsisText(c, f.Path, 0).Grow(1)
```

### Keycap

键盘键帽：11 号字、16 高、`FillSubtle` 底、中号字重，横向内边距 6、最小宽 16，居中。用文字画键名，不依赖系统字体的符号覆盖。

```go title="view.go"
ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
	vui.Keycap(c, "Ctrl")
	vui.Keycap(c, "K")
	ui.Text(c, "打开命令面板").TextColor(theme.Of(c).TextSecondary)
})
```

## 签名

### Hint

```go title="func" sig
func Hint(c *ui.Context, text string) ui.Element
```

### EllipsisText

```go title="func" sig
func EllipsisText(c *ui.Context, text string, width float32) ui.Element
```

### Keycap

```go title="func" sig
func Keycap(c *ui.Context, text string) ui.Element
```

## 行为与约束

### Hint

- 单行，不会自动换行；需要多行说明时用 `ui.Text` 加 `Wrap` 自行排版。

### EllipsisText

- 即使没有截断也会挂 tooltip，内容就是原文。
- 中间截断保留开头的盘符和结尾的文件名，比尾部截断更好认。

### Keycap

- 键名由调用方按平台给，例如 `Ctrl`、`⌘` 或 `Ctrl+Shift+P`。
- 一个键帽画一个键；组合键请拆成多个键帽。
