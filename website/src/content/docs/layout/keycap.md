---
title: "Keycap"
summary: "不依赖字体覆盖的键帽。"
kind: "函数"
order: 2
source: "https://github.com/vleny/vleny-ui/blob/main/ui/widgets.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Keycap"
---
键盘键帽：11 号字、16 高、`FillSubtle` 底、中号字重，横向内边距 6、最小宽 16，居中。用文字画键名，不依赖系统字体的符号覆盖。

## 签名

```go title="func" sig
func Keycap(c *ui.Context, text string) ui.Element
```

## 用法

```go title="view.go"
ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
	vui.Keycap(c, "Ctrl")
	vui.Keycap(c, "K")
	ui.Text(c, "打开命令面板").TextColor(theme.Of(c).TextSecondary)
})
```

- 键名由调用方按平台给，例如 `Ctrl`、`⌘` 或 `Ctrl+Shift+P`。
- 一个键帽画一个键；组合键请拆成多个键帽。
