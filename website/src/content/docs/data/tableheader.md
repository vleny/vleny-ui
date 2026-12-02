---
title: "TableHeader"
summary: "列标题与下方分隔线。"
kind: "函数"
order: 5
source: "https://github.com/vleny/vleny-ui/blob/main/ui/table.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#TableHeader"
---
手写表格的列标题与下方分隔线。列用 `TableCol` 描述：标题、宽度（0 表示分享其余列留下的空间）和对齐。

## 签名

```go title="func" sig
func TableHeader(c *ui.Context, cols []TableCol)
```

## 用法

```go title="view.go"
cols := []vui.TableCol{
	{Title: "名称"},
	{Title: "大小", Width: 100, Align: ui.End},
}
vui.TableHeader(c, cols)
```
