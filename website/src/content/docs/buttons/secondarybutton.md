---
title: "SecondaryButton"
summary: "常规操作，带描边。"
kind: "函数"
order: 3
source: "https://github.com/vleny/vleny-ui/blob/main/ui/widgets.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#SecondaryButton"
---
常规操作：取消、重置、打开次级面板。带描边，重量低于主操作。

## 签名

```go title="func" sig
func SecondaryButton(c *ui.Context, label string) ui.Element
```

## 用法

```go title="view.go"
vui.PrimaryButton(c, "保存")
vui.SecondaryButton(c, "取消")
```
