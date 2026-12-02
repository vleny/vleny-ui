---
title: "ListView"
summary: "虚拟滚动列表，行内容由调用方构建，选择与重排由 ListState 持有。"
entries:
  - "ListView"
order: 3
source: "https://github.com/vleny/vleny-ui/blob/main/ui/listview.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#ListView"
---

库的虚拟列表：MyGo 的 `List` 加名称、行内边距与最小行高。只构建视口内的行与前后几行，长列表滚动时不会一次建完。行内容由调用方构建，选中、多选、按 Key 保持位置与拖动重排都从调用方的 `ui.ListState` 读取。

## 用法

```go title="view.go"
vui.ListView(c, &list, vui.ListViewProps{
	Count: len(files),
	Label: "文件",
}, func(row ui.ListRow) {
	f := files[row.Index]
	ui.Row(row.Context).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
		ui.Text(row.Context, f.Name).SingleLine()
		ui.Box(row.Context).Grow(1)
		ui.Text(row.Context, f.Size).FontSize(vui.MetaSize).
			TextColor(theme.Of(c).TextSecondary)
	})
})
```

## 签名

```go title="func" sig
func ListView(c *ui.Context, s *ui.ListState, p ListViewProps, row func(ui.ListRow)) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Count | int | 行数；负数不画。 |
| Label | string | 列表的无障碍名称；空字符串不命名。 |
| RowHeight | float32 | 每行的最小高度；零值取 `InlineHeight`。内容更高时行会变高，不被裁掉。 |

### 行状态

| 字段 / 方法 | 类型 | 说明 |
| --- | --- | --- |
| Index | int | 行在列表中的下标。 |
| Context | *ui.Context | 构建行内容用的上下文。用它建元素，点击仍归列表的行。 |
| Selected() | bool | 该行是否被选中。 |
| Hovered() | bool | 指针是否停在该行上。 |
| Pressed() | bool | 该行是否正被按下。 |

## 行为与约束

- `s` 是 MyGo 的 `ui.ListState`：填 `Selected` 得到单选，填 `Selection` 得到多选，填 `Key` 让位置与选择跟随条目，填 `Reorder` 允许拖动重排。传 `nil` 时列表自持状态，滚动位置会保留，但调用方拿不到选择指针。
- `row` 为 `nil` 时画空行；`Count` 小于零按零处理。
- 每行由本库加上 `SelectItemPadY` / `SelectItemPadX` 的内边距，与下拉选项、树行共用一套节奏。
- 列表会撑满父级宽度并纵向扩展；放在内容自适应高度的父级里时，它与行同高，不再滚动。
- 行内容的文字与控件由调用方给；本库不写死文案，也不持有行数据。
