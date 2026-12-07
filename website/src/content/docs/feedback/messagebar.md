---
title: "MessageBar"
summary: "按严重程度取色的消息表面，以及可关闭、开合带高度动画的消息条。"
entries:
  - "MessageBar"
  - "InfoBar"
order: 1
source: "https://github.com/vleny/vleny-ui/blob/main/ui/widgets.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#MessageBar"
---

| 入口 | 用途 |
| --- | --- |
| [`MessageBar`](#messagebar) | 按严重程度取色的消息条。 |
| [`InfoBar`](#infobar) | 可关闭的消息条，开合时高度平滑伸缩。 |

## 用法

源码：`MessageBar` 在 `ui/widgets.go`，`InfoBar` 在 `ui/infobar.go`。

### MessageBar

共享的消息表面：严重程度的填充、边缘、图标和色调；`body` 添加消息与操作。同一严重程度在不同页面不会换色。

```go title="view.go"
vui.MessageBar(vui.MessageBarProps{Tone: vui.ToneWarning}, func(fg style.Color) {
	ui.Text("连接较慢，部分内容可能延迟。").Style(style.TextColor(fg))
	vui.SmallGhostButton("重试")
})
```

### InfoBar

可关闭的消息条：沿用 `MessageBar` 的表面，开合时高度平滑伸缩，把下方内容推开或合拢。调用方决定它是否出现，关闭按钮自己收起。

```go title="view.go"
vui.InfoBar(vui.InfoBarProps{
	Tone:       vui.ToneWarning,
	Open:       app.showOffline,
	CloseLabel: "关闭提示",
	OnClose:    func() { app.showOffline = false },
}, func(fg style.Color) {
	ui.Text("连接较慢，部分内容可能延迟。").Style(style.TextColor(fg))
})
```

## 签名

### MessageBar

```go title="func" sig
func MessageBar(p MessageBarProps, body func(fg style.Color)) ui.Element
```

### InfoBar

```go title="func" sig
func InfoBar(p InfoBarProps, body func(fg style.Color)) ui.Element
```

## 参数

### MessageBar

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

### InfoBar

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Open | bool | 调用方是否要显示。变化时播放高度伸缩；首帧直接落在当前值，不播放动画。点过关闭按钮后控件自行收起，把 `Open` 置为 `false` 即清掉这次关闭。 |
| Tone | Tone | 严重程度：`ToneInfo`（零值 `ToneNeutral` 也画成信息）、`ToneSuccess`、`ToneWarning`、`ToneError`。 |
| Icon | *ui.SVG | 覆盖默认图标；`nil` 用该程度的图标。 |
| NoIcon | bool | 不画图标。 |
| CloseLabel | string | 关闭按钮的无障碍名与悬停提示；空字符串不画关闭按钮。 |
| OnClose | func() | 点击关闭按钮后调用，用来把这次关闭同步到调用方自己的状态。无论是否设置它，库都会收起消息条；要让点击不关闭，就别画关闭按钮，把动作放进 `body`。 |
| PadX | float32 | 横向内边距；零值取 `InfoBarPadX`（12）。 |
| PadY | float32 | 纵向内边距；零值取 `InfoBarPadY`（10）。 |
| Radius | float32 | 圆角；零值用该形状的默认。 |

## 行为与约束

### MessageBar

- `body` 的参数 `fg` 是该程度的文字色；给正文文字用它，保证对比。
- 消息条不自动消失；需要自动关闭的短提示用通知。
- 需要用户关闭、并带开合高度动画时用 `InfoBar`；它复用本控件的外观，不另画一套表面。

### InfoBar

- 关闭时继续以 `Open: false` 调用它，合拢动画才有帧可播；把调用整个去掉会让它当帧消失。
- 关闭后消息条留一个零高度的槽位，父布局的间距保持稳定，下方内容不会在最后一帧跳一下。把消息条放在不带间距的容器里，合拢后这个槽位就不占任何可见空间。
- 控件自己不会重新打开；要再次显示，把 `Open` 从 `false` 置回 `true`。只在 `OnClose` 里同步状态就能自然做到这一点。
- 要让它一出现就展开，先以 `Open: false` 渲染，下一帧再置为 `true`。
- `body` 的参数 `fg` 是该程度的文字色；给正文文字用它，保证对比。
- 减少动态时 MyGo 直接落位，不做高度伸缩。
