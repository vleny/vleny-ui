---
title: "Tooltip"
summary: "悬停或聚焦时的说明，以及给禁用控件补的说明。"
entries:
  - "Tooltip"
  - "DisabledTip"
order: 2
source: "https://github.com/vleny/vleny-ui/blob/main/ui/tooltip.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Tooltip"
---

| 入口 | 用途 |
| --- | --- |
| [`Tooltip`](#tooltip) | 悬停或聚焦时出现的一行说明。 |
| [`DisabledTip`](#disabledtip) | 给禁用控件补一条可读的说明。 |

## 用法

### Tooltip

指针停留或键盘焦点到达 `anchor` 后，在其上方显示一行 `text`，并把这段文字作为锚点的描述交给辅助技术。同一时间只显示一个提示。

```go title="view.go"
btn := vui.GhostButton(c, "同步")
vui.Tooltip(c, btn, "把本地更改发送到服务器")
```

### DisabledTip

给禁用控件挂一条紧贴它的说明。禁用元素自己不画 tooltip；这个包装保持控件原有的大小与位置。

```go title="view.go"
vui.DisabledTip(c, "需要管理员权限", func() ui.Element {
	return vui.PrimaryButton(c, "应用").Disabled(true)
})
```

## 签名

### Tooltip

```go title="func" sig
func Tooltip(c *ui.Context, anchor ui.Element, text string) ui.Element
```

### DisabledTip

```go title="func" sig
func DisabledTip(c *ui.Context, tip string, control func() ui.Element) ui.Element
```

## 行为与约束

### Tooltip

- 返回提示本身；不显示时是空元素。
- 只承载补充信息；按钮的文字和无障碍名称不能依赖提示。
- 禁用元素自己不画 tooltip，改用 `DisabledTip`。

### DisabledTip

- `control` 必须返回已经禁用的元素；包装只负责说明。
