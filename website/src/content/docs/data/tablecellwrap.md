---
title: "TableCellWrap"
summary: "允许换行的单元格。"
kind: "函数"
order: 8
source: "https://github.com/vleny/vleny-ui/blob/main/ui/table.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#TableCellWrap"
---
`TableCell` 的换行版本，用于可能跨行的值，例如文件失败的原因。最多两行，超出后截断。

## 签名

```go title="func" sig
func TableCellWrap(c *ui.Context, col TableCol, text string, color ui.Color)
```

## 用法

```go title="view.go"
vui.TableCellWrap(c, cols[3], f.Note, theme.Of(c).TextSecondary)
```
