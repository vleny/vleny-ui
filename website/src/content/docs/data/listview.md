---
title: "ListView"
summary: "虚拟滚动列表，条目与行内容由调用方构建，选择归调用方持有。"
entries:
  - "ListView"
order: 3
source: "https://github.com/vleny/vleny-ui/blob/main/ui/listview.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#ListView"
---

## 用法

库的虚拟列表：MyGo 的 `List` 加名称、行内边距与最小行高。只构建视口内的行与前后几行，长列表滚动时不会一次建完。条目按稳定的 key 对齐，行内容由调用方构建；单选、多选与激活通过返回的列表链式设置。

```go title="view.go"
chosen := ui.NewSignal("")

vui.ListView(files, func(f File) string { return f.Path }, vui.ListViewProps{
	Label: "文件",
}, func(f File, r ui.ListRow) {
	ui.Row().Style(style.Width(style.Fill), style.Gap(12), style.Align(style.Center)).Children(func() {
		ui.Text(f.Name).Style(style.SingleLine(true))
		ui.Box().Style(style.Grow(1))
		ui.Text(f.Size).Style(style.FontSize(vui.MetaSize), style.TextColor(theme.Of().TextSecondary))
	})
}).Select(chosen)
```

## 签名

```go title="func" sig
func ListView[T any, K comparable](items []T, key func(T) K, p ListViewProps, row func(item T, r ui.ListRow)) *ui.ListElement[T, K]
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Label | string | 列表的无障碍名称；空字符串不命名。 |
| RowHeight | float32 | 每行的最小高度；零值取 `InlineHeight`。内容更高时行会变高，不被裁掉。 |

### 行状态

| 字段 / 方法 | 类型 | 说明 |
| --- | --- | --- |
| Index() | int | 行在列表中的下标；在绑定里读才跟随。 |
| Selected() | bool | 该行是否被选中；在绑定里读才跟随。 |
| Focused() | bool | 该行是否是键盘焦点所在行；在绑定里读才跟随。 |
| Element() | ui.Element | 承载这一行的元素。 |

## 行为与约束

- `items` 可以是切片、`func() []T`、`*ui.Signal[[]T]` 或 `*ui.Memo[[]T]`；`key` 必须给每个条目稳定且唯一的键。
- 单选用 `.Select(*ui.Signal[K])`，多选用 `.SelectMany(*ui.Set[K])`，激活用 `.OnActivate(func(T))`。
- `row` 为 `nil` 时画空行；行内要保留焦点、光标或滚动时改用 MyGo 的 `ForStore`。
- 每行由本库加上 `SelectItemPadY` / `SelectItemPadX` 的内边距，与下拉选项、树行共用一套节奏。
- 列表有键盘焦点时，焦点所在行（`Focused()` 为真）画内嵌的双笔焦点框；多选时焦点框跟随按键所在行，不跟随其余选中行。
- `RowHeight` 是最小值而不是固定值：两行内容可以自然长高，固定高度会裁掉内容。
- 列表会撑满父级宽度并纵向扩展；放在内容自适应高度的父级里时，它与行同高，不再滚动。
- 手指在列表内拖动会清除焦点并收起软键盘。
- 行内容的文字与控件由调用方给；本库不写死文案，也不持有行数据。
