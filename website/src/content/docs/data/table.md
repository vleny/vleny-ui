---
title: "Table"
summary: "手写表格：表头、行、单元格、说明行与分隔线。"
entries:
  - "TableHeader"
  - "TableRow"
  - "TableCell"
  - "TableCellWrap"
  - "DataText"
  - "TableCaption"
  - "TableRule"
  - "SizeTableColumn"
order: 5
source: "https://github.com/vleny/vleny-ui/blob/main/ui/table.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#TableHeader"
---

| 入口 | 用途 |
| --- | --- |
| [`TableHeader`](#tableheader) | 列标题与下方分隔线。 |
| [`TableRow`](#tablerow) | 按列宽画出一行。 |
| [`TableCell`](#tablecell) | 一个单元格，按列对齐并可截断。 |
| [`TableCellWrap`](#tablecellwrap) | 允许换行的单元格。 |
| [`DataText`](#datatext) | 表格单元格里的单行省略文本。 |
| [`TableCaption`](#tablecaption) | 表格上方的一行说明。 |
| [`TableRule`](#tablerule) | 表格里的一条分隔线。 |
| [`SizeTableColumn`](#sizetablecolumn) | 给单元格列宽，或让出其余列留下的空间。 |

## 用法

### TableHeader

手写表格的列标题与下方分隔线。列用 `TableCol` 描述：标题、宽度（0 表示分享其余列留下的空间）和对齐。

```go title="view.go"
cols := []vui.TableCol{
	{Title: "名称"},
	{Title: "大小", Width: 100, Align: style.End},
}
vui.TableHeader(cols)
```

### TableRow

按列宽画一行。`key` 在兄弟行之间唯一，`last` 为真时省掉闭合分隔线。

```go title="view.go"
for i, f := range files {
	vui.TableRow(f.ID, cols, i == len(files)-1, func(col int) {
		switch col {
		case 0:
			vui.TableCell(cols[col], f.Name, theme.TextPrimary)
		default:
			vui.TableCell(cols[col], f.Size, theme.TextSecondary)
		}
	})
}
```

### TableCell

`TableRow` 里的一个值：按列宽定尺寸和对齐；放不下时截断。`TableCellWrap` 保留换行。

```go title="view.go"
vui.TableCell(cols[0], f.Name, theme.TextPrimary)
vui.TableCell(cols[1], f.Size, theme.TextSecondary)
```

### TableCellWrap

`TableCell` 的换行版本，用于可能跨行的值，例如文件失败的原因。最多两行，超出后截断。

```go title="view.go"
vui.TableCellWrap(cols[3], f.Note, theme.TextSecondary)
```

### DataText

表格单元格的文字：正文级字号、单行、列宽不足时省略。

```go title="view.go"
vui.DataTable(files, func(f File) string { return f.ID }, props, func(f File, col int) {
	vui.DataText(f.Cells[col])
})
```

### TableCaption

给对话框区块里的表格加一行名称。

```go title="view.go"
vui.DialogSection("失败的文件", func() {
	vui.TableCaption("3 个文件未能复制")
	vui.TableHeader(cols)
	// ...
})
```

### TableRule

表格表头与行之间、以及行与行之间的细线。

```go title="view.go"
vui.TableRule(theme.BorderHairline)
```

### SizeTableColumn

给自己构建的单元格设置列宽：列宽大于零时用该宽度，否则伸展并允许收缩，分享其余列留下的空间。

```go title="view.go"
vui.TableRow(f.ID, cols, false, func(col int) {
	cell := ui.Row().Style(style.Align(style.Center)).Children(func() {
		vui.Avatar(f.Owner, nil, vui.AvatarProps{Size: 24})
		ui.Text(f.OwnerName)
	})
	vui.SizeTableColumn(cell, cols[col])
})
```

## 签名

### TableHeader

```go title="func" sig
func TableHeader(cols []TableCol) ui.Element
```

### TableRow

```go title="func" sig
func TableRow(key string, cols []TableCol, last bool, cell func(col int)) ui.Element
```

### TableCell

```go title="func" sig
func TableCell(col TableCol, text string, color style.Color) ui.Element
```

### TableCellWrap

```go title="func" sig
func TableCellWrap(col TableCol, text string, color style.Color) ui.Element
```

### DataText

```go title="func" sig
func DataText(text string) ui.Element
```

### TableCaption

```go title="func" sig
func TableCaption(text string) ui.Element
```

### TableRule

```go title="func" sig
func TableRule(color style.Color) ui.Element
```

### SizeTableColumn

```go title="func" sig
func SizeTableColumn(e ui.Element, col TableCol)
```

## 行为与约束

- 表格 helper 返回各自根元素，可以继续 `.Style(...)` 或交给布局；`SizeTableColumn` 例外，只设置尺寸、不返回元素。

### TableRow

- 动态列表的每一行都要给唯一的 key；重复 key 是编程错误，增删行也会让状态错位。

### TableCell

- 中间截断，并自动把完整文字放进 tooltip；颜色取 `theme` 的包级角色（如 `theme.TextPrimary`、`theme.Success`、`theme.Error`），明暗切换时在绘制中解析。
- 需要输入框或按钮时，直接在该单元格里构建控件，不必用 `TableCell`。

### DataText

- 只做单行截断，不挂提示；需要悬停看完整值时，在单元格里用 `EllipsisText`。

### SizeTableColumn

- `TableHeader`、`TableRow` 和 `TableCell` 内部已经调用它；只有自己画单元格时才需要。
- 列宽为零会让元素伸展；固定宽度的单元格不会分享剩余空间。
