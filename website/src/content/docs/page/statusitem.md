---
title: "StatusItem"
summary: "状态带里的一行文字，可带提示与点击。"
kind: "函数"
order: 5
source: "https://github.com/vleny/vleny-ui/blob/main/ui/shell.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#StatusItem"
---
状态带里的一行文字，可带提示与点击。`onClick` 为 `nil` 时是纯文本。

## 签名

```go title="func" sig
func StatusItem(c *ui.Context, label, tooltip string, onClick func())
```

## 用法

```go title="view.go"
vui.StatusItem(c, "12 项", "当前页面的条目数", nil)
vui.StatusItem(c, "同步", "打开同步面板", func() { syncOpen = true })
```

- `tooltip` 为空时不挂提示。
- 回调在点击发生的帧执行。
