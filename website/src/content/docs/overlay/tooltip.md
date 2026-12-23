---
title: "Tooltip"
summary: "悬停或聚焦时的说明，以及给禁用控件补的说明。"
entries:
  - "Tooltip"
  - "TooltipWith"
  - "DisabledTip"
order: 2
source: "https://github.com/vleny/vleny-ui/blob/main/ui/tooltip.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Tooltip"
---

| 入口 | 用途 |
| --- | --- |
| [`Tooltip`](#tooltip) | 悬停或聚焦时出现的一行说明。 |
| [`TooltipWith`](#tooltipwith) | 同上，可指定位置、跟随指针或在指针处出现。 |
| [`DisabledTip`](#disabledtip) | 给禁用控件补一条可读的说明。 |

## 用法

### Tooltip

指针停留或键盘焦点到达 `anchor` 后，在其上方显示一行 `text`，并把这段文字作为锚点的描述交给辅助技术。同一时间只显示一个提示。

```go title="view.go"
btn := vui.GhostButton("同步")
vui.Tooltip(btn, "把本地更改发送到服务器")
```

### TooltipWith

与 `Tooltip` 相同，但可以指定提示相对锚点的位置，让提示跟随指针移动，或让提示在指针处出现并停在那里。

```go title="view.go"
row := vui.SecondaryButton("打开文件")
vui.TooltipWith(row, "完整路径", vui.TooltipProps{
	Placement:     ui.Placement{Side: ui.SideRight, Align: style.Start, Offset: 8},
	FollowPointer: true,
	FollowAxes:    []style.Axis{style.Horizontal},
})

vui.TooltipWith(longRow, "完整内容", vui.TooltipProps{AtPointer: true})
```

### DisabledTip

给禁用控件挂一条紧贴它的说明。禁用元素自己不画 tooltip；这个包装保持控件原有的大小与位置。

```go title="view.go"
vui.DisabledTip("需要管理员权限", func() ui.Element {
	return vui.PrimaryButton("应用").Disabled(true)
})
```

## 签名

### Tooltip

```go title="func" sig
func Tooltip(anchor ui.Element, text string)
```

### TooltipWith

```go title="func" sig
func TooltipWith(anchor ui.Element, text string, p TooltipProps)
```

### DisabledTip

```go title="func" sig
func DisabledTip(tip string, control func() ui.Element) ui.Element
```

## 参数

### TooltipWith

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Placement | ui.Placement | 提示相对锚点的方位、对齐与间距；零值保持默认（上方、居中、间距 6）。空间不足时翻到另一侧并留在窗口内。 |
| FollowPointer | bool | 为真时提示跟随指针；只对指针触发的提示生效，键盘焦点触发时仍按锚点摆放。 |
| FollowAxes | []style.Axis | 限定跟随的轴；为空跟随双轴，`FollowPointer` 与 `AtPointer` 都为假时忽略。 |
| AtPointer | bool | 为真时提示在出现时的指针处显示，并停在原处，指针在锚点内移动也不会跟着走；再次出现时按当时的指针位置摆放。`FollowAxes` 同样生效；键盘焦点触发的提示仍按锚点摆放。同时为真时 `AtPointer` 优先于 `FollowPointer`。 |

## 行为与约束

### Tooltip

- 返回提示本身；不显示时是空元素。
- 只承载补充信息；按钮的文字和无障碍名称不能依赖提示。
- 禁用元素自己不画 tooltip，改用 `DisabledTip`。

### TooltipWith

- `text` 为空时不显示提示，与 `Tooltip` 一致。
- 零值 `TooltipProps` 与 `Tooltip` 完全一致。
- 跟随指针时，提示在锚点内按指针位置摆放；靠近窗口边缘时被限制在窗口内。
- 在指针处出现时，提示摆放在指针上方，指针在锚点内移动时保持原位；离开后再回到锚点，按新位置出现。

### DisabledTip

- `control` 必须返回已经禁用的元素；包装只负责说明。
