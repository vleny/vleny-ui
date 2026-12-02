---
title: "TableCell"
summary: "一个单元格，按列对齐并可截断。"
kind: "函数"
order: 7
source: "https://github.com/vleny/vleny-ui/blob/main/ui/table.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#TableCell"
---
`TableRow` 里的一个值：按列宽定尺寸和对齐；放不下时截断。`TableCellWrap` 保留换行。

## 签名

```go title="func" sig
func TableCell(c *ui.Context, col TableCol, text string, color ui.Color)
```

## 用法

```go title="view.go"
tk := theme.Of(c)
vui.TableCell(c, cols[0], f.Name, tk.TextPrimary)
vui.TableCell(c, cols[1], f.Size, tk.TextSecondary)
```

- 中间截断，并自动把完整文字放进 tooltip；颜色取 `theme.Of(c)` 的令牌，状态色用 `tk.Success`、`tk.Error` 等。
- 需要输入框或按钮时，直接在该单元格里构建控件，不必用 `TableCell`。
