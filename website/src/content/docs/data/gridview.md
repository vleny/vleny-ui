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

库的网格视图：MyGo 的 `GridView` 加名称、最小列宽与行高的默认值。列数由可用宽度除以最小列宽得出，只构建视口内的项，所以上万的项与十几项一样快。选择、键盘移动、滚动与拖动重排都从调用方的 `ui.GridState` 读取。

```go title="view.go"
var grid ui.GridState
chosen := -1
grid.Selected = &chosen
grid.Label = func(i int) string { return names[i] }

vui.GridView(c, &grid, vui.GridViewProps{
	Count:    len(names),
	MinWidth: 140,
	Height:   120,
	Label:    "照片",
}, func(i int) {
	ui.Image(c, thumbs[i]).Fit(ui.Cover).Grow(1)
}).Grow(1)
```

## 签名

```go title="func" sig
func GridView(c *ui.Context, s *ui.GridState, p GridViewProps, item func(i int)) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Count | int | 项数；负数不画。 |
| MinWidth | float32 | 每项的最小宽度，网格按它决定能放几列；零值取 `gridItemMinWidth`（120）。 |
| Height | float32 | 每项的高度；零值取 `gridItemHeight`（96）。 |
| Label | string | 网格的无障碍名称；空字符串不命名。 |
| Disabled | bool | 禁用指针与键盘。 |

## 行为与约束

- 列数、虚拟化、滚动、二维方向键、Home / End、首字母跳转、单击 / 双击、拖动重排与单元格外观都由 MyGo 负责。
- 单元格没有对外句柄：本库只固定名称、几何默认值与禁用状态。选中格的外观是 MyGo 的——网格有焦点时是 accent 淡染加 2 DIP accent 描边，无焦点时是中性填充与描边——颜色读本库编译的主题。
- `s` 是 MyGo 的 `ui.GridState`，不是本库的类型：填 `Selected` 得到单选，填 `Selection` 得到多选，填 `Key` 让位置与选择跟随条目，填 `Reorder` 允许拖动重排。传 `nil` 时网格自持状态，位置会保留，但调用方拿不到选择指针。
- `item` 为 `nil` 时画空单元格。
- 网格会纵向撑满父级；父级必须给它高度（例如放在固定高度的 `ui.Box` 或 `ui.Column` 里），否则它按内容高度展开。
