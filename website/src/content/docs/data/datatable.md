---
title: "DataTable"
summary: "数据表，只构建可见行，可排序、选行并就地编辑。"
entries:
  - "DataTable"
order: 4
source: "https://github.com/vleny/vleny-ui/blob/main/ui/datatable.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#DataTable"
---

## 用法

库的数据表：MyGo 的 `Table` 加行高、表面与名称。只构建视口内的行，长数据滚动时不会一次建完整张表。用户可以调宽 / 移动列、点可排序表头，并通过返回的表链式设置选择与排序。单元格可以构建任意元素，因此能就地编辑。

```go title="view.go"
chosen := ui.NewSignal("")

vui.DataTable(files, func(f File) string { return f.ID }, vui.DataTableProps{
	Columns: []ui.TableColumn{
		{Title: "名称", ID: "name"},
		{Title: "大小", ID: "size", Width: 100, Align: style.End, Sortable: true},
		{Title: "状态", ID: "status", Width: 90},
	},
	Label: "文件",
}, func(f File, col int) {
	switch col {
	case 0:
		vui.DataText(f.Name)
	case 1:
		vui.DataText(f.Size)
	default:
		vui.DataText(f.Status)
	}
}).Select(chosen)
```

## 签名

```go title="func" sig
func DataTable[T any, K comparable](items []T, key func(T) K, p DataTableProps, cell func(item T, col int)) *ui.TableElement[T, K]
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Columns | []ui.TableColumn | 列定义，字段与 MyGo 的 Table 相同：标题、ID、宽度、对齐、可排序、固定、行头。调整、移动和排序点击由 MyGo 负责。 |
| Label | string | 表格的无障碍名称；空字符串不命名。 |
| RowHeight | float32 | 每行高度；零值取 `InlineHeight`。 |

## 行为与约束

- `items` 可以是切片、`func() []T`、`*ui.Signal[[]T]` 或 `*ui.Memo[[]T]`；`key` 必须给每个条目稳定且唯一的键。
- 单选用 `.Select(*ui.Signal[K])`，多选用 `.SelectMany(*ui.Set[K])`；排序用 `.Sort(*ui.Signal[ui.SortOrder])`，列布局用 `.Columns(*ui.Signal[ui.TableLayout])`。
- 包装会把 `RowHeight` 写进表的行高，MyGo 从那里读它。
- `cell` 为 `nil` 时画空单元格。
- 表格自身不给固定高度；需要滚动时把它放进有高度的列。
- 手指在表格内拖动会清除焦点并收起软键盘。
