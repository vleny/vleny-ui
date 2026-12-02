---
title: "SkeletonText"
summary: "多行占位文本。"
kind: "函数"
order: 7
source: "https://github.com/vleny/vleny-ui/blob/main/ui/skeleton.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#SkeletonText"
---
多行占位段落：每行与父布局同宽、高 `SkeletonTextLineHeight`，行间 `SkeletonTextGap`。行数为零或负数时什么都不画。条与间距之和等于正文行高。

## 签名

```go title="func" sig
func SkeletonText(c *ui.Context, lines int) ui.Element
```

## 用法

```go title="view.go"
vui.SkeletonText(c, 3)
```
