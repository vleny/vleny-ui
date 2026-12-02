---
title: "SmallGhostButton"
summary: "小一号的幽灵按钮，放在区块标题行。"
kind: "函数"
order: 5
source: "https://github.com/vleny/vleny-ui/blob/main/ui/widgets.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#SmallGhostButton"
---
24 高的小号幽灵按钮，放在区块标题行也不会把标题撑高。

## 签名

```go title="func" sig
func SmallGhostButton(c *ui.Context, label string) ui.Element
```

## 用法

```go title="view.go"
// Sits on the section-title row, beside the title.
vui.SmallGhostButton(c, "查看全部")
```
