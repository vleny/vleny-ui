---
title: "TitleBar"
summary: "程序接管的窗口横条，给窗口按钮留位；全屏时返回 false。"
kind: "函数"
order: 1
source: "https://github.com/vleny/vleny-ui/blob/main/ui/shell.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#TitleBar"
---
程序接管的窗口横条，保留系统窗口按钮。负责拖动并让出按钮占位，返回横条是否绘制。

## 签名

```go title="func" sig
func TitleBar(c *ui.Context, p TitleBarProps) bool
```

## 用法

```go title="view.go"
drawn := vui.TitleBar(c, vui.TitleBarProps{
	Mark:    vui.Icon("star"),
	Title:   "示例程序",
	Context: projectName,
	Actions: func() {
		vui.ActionIcon(c, vui.Icon("settings"), vui.ActionIconProps{Title: "设置"})
	},
})
if !drawn {
	titleMenuOpen = false
}
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Mark | *ui.SVG | 前缘的产品标记；`nil` 不画。 |
| Title | string | 程序名，纯文本。 |
| Context | string | 第二行身份，例如当前项目名；空字符串连同分隔符一起隐藏。 |
| ContextWidth | float32 | `Context` 的宽度上限；零值取 320。 |
| Actions | func() | 尾部条目，从右边缘开始；`nil` 不画。 |

- 全屏时返回 `false`；打开着的标题栏菜单要在此时复位。
- 窗口按钮的宽度由基座给出，不要固定横条的内边距。
- 这里只放身份和少量全局操作。
