---
title: "DataText"
summary: "表格单元格里的单行省略文本。"
kind: "函数"
order: 4
source: "https://github.com/vleny/vleny-ui/blob/main/ui/datatable.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#DataText"
---
表格单元格的文字：正文级字号、单行、列宽不足时省略。

## 签名

```go title="func" sig
func DataText(c *ui.Context, text string) ui.Element
```

## 用法

```go title="view.go"
vui.DataTable(c, &table, props, func(row, col int) {
	vui.DataText(c, files[row].Cells[col])
})
```

- 只做单行截断，不挂提示；需要悬停看完整值时，在单元格里用 `EllipsisText`。
