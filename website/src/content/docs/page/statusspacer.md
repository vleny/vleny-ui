---
title: "StatusSpacer"
summary: "推开状态带左右两组内容。"
kind: "函数"
order: 7
source: "https://github.com/vleny/vleny-ui/blob/main/ui/shell.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#StatusSpacer"
---
可伸展的空隙，把状态带分成左右两组。

## 签名

```go title="func" sig
func StatusSpacer(c *ui.Context)
```

## 用法

```go title="view.go"
vui.StatusBar(c, func() {
	vui.StatusItem(c, "就绪", "", nil)
	vui.StatusSpacer(c)
	vui.StatusItem(c, "100%", "", nil)
})
```
