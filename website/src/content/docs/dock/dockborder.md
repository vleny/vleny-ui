---
title: "DockBorder"
summary: "贴边工具区；同一侧可以叠放多个分组，收起时只留按钮条。"
entries:
  - "DockBorder"
  - "DockBorderGroup"
order: 4
source: "https://github.com/vleny/vleny-ui/blob/main/ui/dock.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#DockBorder"
---

## 用法

贴着布局某一边的工具区。按钮条常驻，列出每条分组里的标签；打开的分组按 `Size` 占宽或高并沿边叠放，可以挤压布局，也可以覆盖在布局上。

```go title="view.go"
layout.Borders = []vui.DockBorder{
	{
		Edge: vui.DockLeft,
		Tabs: []vui.DockTab{{ID: "git", Title: "源代码管理", Icon: "git-branch"}},
	},
	{
		Edge: vui.DockRight, Size: 220,
		Open: true, Overlay: true, AutoHide: true,
		Tabs: []vui.DockTab{{ID: "outline", Title: "大纲", Icon: "panel-right"}},
	},
}

// 同一侧的两个工具分组：上下叠放，各自开合。
layout.Borders = append(layout.Borders, vui.DockBorder{
	Edge: vui.DockLeft,
	Groups: []vui.DockBorderGroup{
		{ID: "changes", Open: true, Tabs: []vui.DockTab{{ID: "files", Title: "文件"}}},
		{ID: "outline", Open: true, Tabs: []vui.DockTab{{ID: "outline", Title: "结构"}}},
	},
})
```

## 签名

```go title="type" sig
type DockBorder struct {
    Edge     DockEdge
    Size     float32
    Groups   []DockBorderGroup
    Tabs     []DockTab
    Selected int
    Open     bool
    AutoHide bool
    Overlay  bool
}

type DockBorderGroup struct {
    ID       string
    Tabs     []DockTab
    Selected int
    Open     bool
    Ratio    float32
}
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Edge | DockEdge | 停靠的边；零值按 `DockLeft` 处理。 |
| Size | float32 | 打开时正文的宽或高；零取 `DockBorderSize`（240）。 |
| Groups | []DockBorderGroup | 边上的工具分组；打开的分组沿边叠放，`Ratio` 为零时平分空间。 |
| Tabs / Selected / Open | []DockTab / int / bool | 旧版布局的单分组字段；没有 `Groups` 时作为一个分组使用。 |
| Selected | int | 被选中的标签下标。 |
| Open | bool | 是否展开正文；关闭时只留按钮条。 |
| AutoHide | bool | 指针离开时自动收回按钮条。 |
| Overlay | bool | 正文覆盖布局，而不是挤压布局。 |

### DockEdge

| 取值 | 说明 |
| --- | --- |
| DockLeft | 左边；零值。 |
| DockRight | 右边。 |
| DockTop | 上边。 |
| DockBottom | 下边。 |

## 行为与约束

- 每一边最多一个 `DockBorder`；同边出现第二个是编程错误，会 panic。
- 一个边可以放多个 `DockBorderGroup`：按钮条按顺序列出它们，打开的分组沿边叠放，分隔条可拖动，尺寸写回 `Ratio`。
- `Overlay` 的边一次只展开一个分组；`AutoHide` 的边在指针离开后收起所有分组。
- 没有标签的边不画任何东西，直到调用方重新给它标签。
- `Groups` 与 `Tabs` 同时存在时以 `Groups` 为准；旧文档不需要迁移。
