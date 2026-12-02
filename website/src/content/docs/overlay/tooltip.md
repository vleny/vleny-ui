---
title: "Tooltip"
summary: "悬停或聚焦时出现的一行说明。"
kind: "函数"
order: 2
source: "https://github.com/vleny/vleny-ui/blob/main/ui/tooltip.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Tooltip"
---
指针停留或键盘焦点到达 `anchor` 后，在其上方显示一行 `text`，并把这段文字作为锚点的描述交给辅助技术。同一时间只显示一个提示。

## 签名

```go title="func" sig
func Tooltip(c *ui.Context, anchor ui.Element, text string) ui.Element
```

## 用法

```go title="view.go"
btn := vui.GhostButton(c, "同步")
vui.Tooltip(c, btn, "把本地更改发送到服务器")
```

- 返回提示本身；不显示时是空元素。
- 只承载补充信息；按钮的文字和无障碍名称不能依赖提示。
- 禁用元素自己不画 tooltip，改用 `DisabledTip`。
