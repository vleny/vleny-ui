---
title: "GridView"
summary: "虚拟化网格，按最小列宽自动分列，只构建可见的项。"
entries:
  - "GridView"
order: 6
source: "https://github.com/vleny/vleny-ui/blob/main/ui/gridview.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#GridView"
---

## 用法

库的网格视图：MyGo 的 `GridView` 加名称、最小列宽与行高的默认值。列数由可用宽度除以最小列宽得出，只构建视口内的项，所以上万的项与十几项一样快。条目按稳定的 key 对齐，选择通过返回的网格链式设置。

```go title="view.go"
chosen := ui.NewSignal("")

item := Name{ID: "cover", Thumb: bitmap}
vui.GridView([]Name{item}, func(n Name) string { return n.ID }, vui.GridViewProps{
	MinWidth: 140,
	Height:   120,
	Label:    "照片",
}, func(n Name, r ui.ListRow) {
	ui.Image(n.Thumb).Fit(ui.Cover).Style(style.Grow(1))
}).Select(chosen)
```

## 签名

```go title="func" sig
func GridView[T any, K comparable](items []T, key func(T) K, p GridViewProps, cell func(item T, r ui.ListRow)) *ui.GridElement[T, K]
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| MinWidth | float32 | 每项的最小宽度，网格按它决定能放几列；零值取 `gridItemMinWidth`（120）。 |
| Height | float32 | 每项的高度；零值取 `gridItemHeight`（96）。 |
| Label | string | 网格的无障碍名称；空字符串不命名。 |
| Disabled | bool | 禁用指针与键盘。 |

## 行为与约束

- 列数、虚拟化、滚动、二维方向键、Home / End、首字母跳转、单击 / 双击、拖动重排与单元格外观都由 MyGo 负责。
- 单元格没有对外句柄：本库只固定名称、几何默认值与禁用状态。选中格的外观是 MyGo 的——网格有焦点时是 accent 淡染加 2 DIP accent 描边，无焦点时是中性填充与描边——颜色读本库编译的主题。
- 网格有键盘焦点时，焦点所在格（`ListRow.Focused()` 为真）在内缘画双笔焦点框；多选时焦点框跟随按键所在格。
- `items` 可以是切片、`func() []T`、`*ui.Signal[[]T]` 或 `*ui.Memo[[]T]`；`key` 必须给每个条目稳定且唯一的键。
- 单选用 `.Select(*ui.Signal[K])`，多选用 `.SelectMany(*ui.Set[K])`，激活用 `.OnActivate(func(T))`。
- `cell` 为 `nil` 时画空单元格。
- 网格会纵向撑满父级；父级必须给它高度（例如放在固定高度的 `ui.Box` 或 `ui.Column` 里），否则它按内容高度展开。
- 手指在网格内拖动会清除焦点并收起软键盘。
