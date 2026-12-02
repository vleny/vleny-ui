---
title: "DockBorder"
summary: "贴边面板；收起时只留按钮条。"
entries:
  - "DockBorder"
order: 4
source: "https://github.com/vleny/vleny-ui/blob/main/ui/dock.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#DockBorder"
---

贴着布局某一边的标签面板。按钮条常驻；打开时正文按 `Size` 占宽或高，可以挤压布局，也可以覆盖在布局上。

## 用法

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
```

## 签名

```go title="type" sig
type DockBorder struct {
    Edge     DockEdge
    Size     float32
    Tabs     []DockTab
    Selected int
    Open     bool
    AutoHide bool
    Overlay  bool
}
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Edge | DockEdge | 停靠的边；零值按 `DockLeft` 处理。 |
| Size | float32 | 打开时正文的宽或高；零取 `DockBorderSize`（240）。 |
| Tabs | []DockTab | 按钮条上的标签；没有标签时整条边不画。 |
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
- 没有标签的边不画任何东西，直到调用方重新给它标签。
