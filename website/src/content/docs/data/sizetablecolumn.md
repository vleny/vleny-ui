---
title: "SizeTableColumn"
summary: "给单元格列宽，或让出其余列留下的空间。"
kind: "函数"
order: 11
source: "https://github.com/vleny/vleny-ui/blob/main/ui/table.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#SizeTableColumn"
---
给自己构建的单元格设置列宽：列宽大于零时用该宽度，否则伸展并允许收缩，分享其余列留下的空间。

## 签名

```go title="func" sig
func SizeTableColumn(e ui.Element, col TableCol)
```

## 用法

```go title="view.go"
vui.TableRow(c, f.ID, cols, false, func(col int) {
	cell := ui.Row(c).AlignItems(ui.Center).Children(func() {
		vui.Avatar(c, f.Owner, nil, vui.AvatarProps{Size: 24})
		ui.Text(c, f.OwnerName)
	})
	vui.SizeTableColumn(cell, cols[col])
})
```

- `TableHeader`、`TableRow` 和 `TableCell` 内部已经调用它；只有自己画单元格时才需要。
- 列宽为零会让元素伸展；固定宽度的单元格不会分享剩余空间。
