---
title: "InfoBar"
summary: "可关闭的消息条，开合时高度平滑伸缩。"
kind: "函数"
order: 2
source: "https://github.com/vleny/vleny-ui/blob/main/ui/infobar.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#InfoBar"
---
可关闭的消息条：沿用 `MessageBar` 的表面，开合时高度平滑伸缩，把下方内容推开或合拢。调用方决定它是否出现，关闭按钮自己收起。

## 签名

```go title="func" sig
func InfoBar(c *ui.Context, p InfoBarProps, body func(fg ui.Color)) ui.Element
```

## 用法

```go title="view.go"
vui.InfoBar(c, vui.InfoBarProps{
	Tone:       vui.ToneWarning,
	Open:       app.showOffline,
	CloseLabel: "关闭提示",
	OnClose:    func() { app.showOffline = false },
}, func(fg ui.Color) {
	ui.Text(c, "连接较慢，部分内容可能延迟。").TextColor(fg)
})
```

## 参数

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

- 关闭时继续以 `Open: false` 调用它，合拢动画才有帧可播；把调用整个去掉会让它当帧消失。
- 关闭后消息条留一个零高度的槽位，父布局的间距保持稳定，下方内容不会在最后一帧跳一下。把消息条放在不带间距的容器里，合拢后这个槽位就不占任何可见空间。
- 控件自己不会重新打开；要再次显示，把 `Open` 从 `false` 置回 `true`。只在 `OnClose` 里同步状态就能自然做到这一点。
- 要让它一出现就展开，先以 `Open: false` 渲染，下一帧再置为 `true`。
- `body` 的参数 `fg` 是该程度的文字色；给正文文字用它，保证对比。
- 减少动态时 MyGo 直接落位，不做高度伸缩。
