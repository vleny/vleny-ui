---
title: "IconButton"
summary: "页头里的 32 盒子图标操作。"
kind: "函数"
order: 11
source: "https://github.com/vleny/vleny-ui/blob/main/ui/widgets.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#IconButton"
---
页头里的图标操作：32 盒子、16 字形、控件圆角，与页头的 32 高按钮同高。

## 签名

```go title="func" sig
func IconButton(c *ui.Context, b ui.Element, svg *ui.SVG, p ActionIconProps) ui.Element
```

## 用法

```go title="view.go"
ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
	vui.IconButton(c, ui.ButtonBase(c), vui.Icon("settings"), vui.ActionIconProps{Title: "设置"})
})
```

- 传入的 `b` 通常是 `ui.ButtonBase(c)`；它提供键盘与焦点。
- `p` 的盒子被固定为 32，其它字段照 `ActionIcon` 生效。
