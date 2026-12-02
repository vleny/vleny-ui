---
title: "MessageBar"
summary: "按严重程度取色的消息条。"
kind: "函数"
order: 1
source: "https://github.com/vleny/vleny-ui/blob/main/ui/widgets.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#MessageBar"
---
共享的消息表面：严重程度的填充、边缘、图标和色调；`body` 添加消息与操作。同一严重程度在不同页面不会换色。

## 签名

```go title="func" sig
func MessageBar(c *ui.Context, p MessageBarProps, body func(fg ui.Color)) ui.Element
```

## 用法

```go title="view.go"
vui.MessageBar(c, vui.MessageBarProps{Tone: vui.ToneWarning}, func(fg ui.Color) {
	ui.Text(c, "连接较慢，部分内容可能延迟。").TextColor(fg)
	vui.SmallGhostButton(c, "重试")
})
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Tone | Tone | 严重程度：`ToneInfo`（零值 `ToneNeutral` 也画成信息）、`ToneSuccess`、`ToneWarning`、`ToneError`。与徽标、标签共用同一套色调。 |
| Icon | *ui.SVG | 覆盖默认图标；`nil` 用该程度的图标。 |
| NoIcon | bool | 不画图标。 |
| IconSize | float32 | 图标大小；零值取 14。 |
| Height | float32 | 高度；零值让内容决定，所以同一条帮助既能作条带也能作内嵌行。 |
| PadX | float32 | 横向内边距；零值让内容决定。 |
| PadY | float32 | 纵向内边距；零值让内容决定。 |
| Radius | float32 | 圆角；零值用该形状的默认。 |
| Center | bool | 内容垂直居中。 |

- `body` 的参数 `fg` 是该程度的文字色；给正文文字用它，保证对比。
- 消息条不自动消失；需要自动关闭的短提示用通知。
- 需要用户关闭、并带开合高度动画时用 `InfoBar`；它复用本控件的外观，不另画一套表面。
