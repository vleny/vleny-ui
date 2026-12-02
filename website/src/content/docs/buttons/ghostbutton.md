---
title: "GhostButton"
summary: "无边框按钮，悬停时出现填充。"
kind: "函数"
order: 4
source: "https://github.com/vleny/vleny-ui/blob/main/ui/widgets.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#GhostButton"
---
无边框按钮：静止时没有表面，指针经过才出现填充。用于指令带、区块标题和密集的行。

## 签名

```go title="func" sig
func GhostButton(c *ui.Context, label string) ui.Element
```

## 用法

```go title="view.go"
vui.GhostButton(c, "更多")
vui.GhostButton(c, "刷新")
```
