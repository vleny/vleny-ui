---
title: "DataTable"
summary: "数据表，只构建可见行，可排序、选行并就地编辑。"
entries:
  - "DataTable"
order: 4
source: "https://github.com/vleny/vleny-ui/blob/main/ui/datatable.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#DataTable"
---

库的数据表：MyGo 的 `Table` 加行高、表面与名称。只构建视口内的行，长数据滚动时不会一次建完整张表。用户可以调宽 / 移动列、点可排序表头，并通过 `s` 选择行。单元格可以构建任意元素，因此能就地编辑。

## 用法

```go title="view.go"
vui.DataTable(c, &table, vui.DataTableProps{
	Columns: []ui.TableColumn{
		{Title: "名称", ID: "name"},
		{Title: "大小", ID: "size", Width: 100, Align: ui.End, Sortable: true},
		{Title: "状态", ID: "status", Width: 90},
	},
	Rows:  len(files),
	Label: "文件",
}, func(row, col int) {
	f := files[row]
	switch col {
	case 0:
		vui.DataText(c, f.Name)
	case 1:
		vui.DataText(c, f.Size)
	default:
		vui.DataText(c, f.Status)
	}
})
```

## 签名

```go title="func" sig
func DataTable(c *ui.Context, s *ui.ListState, p DataTableProps, cell func(row, col int)) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Columns | []ui.TableColumn | 列定义，字段与 MyGo 的 Table 相同：标题、ID、宽度、对齐、可排序、固定、行头。调整、移动和排序点击由 MyGo 负责。 |
| Rows | int | 行数；负数不画。 |
| Label | string | 表格的无障碍名称；空字符串不命名。 |
| RowHeight | float32 | 每行高度；零值取 `InlineHeight`。 |

## 行为与约束

- `s` 为 `nil` 时沿用 MyGo 自己的列表状态和内容高行；传入状态可以保留选择、排序和行高。
- 包装会把 `RowHeight` 写进 `s`，因为 MyGo 从那里读行高。
- `cell` 为 `nil` 时画空单元格。
- 表格自身不给固定高度；需要滚动时把它放进有高度的列。
