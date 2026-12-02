---
title: "Elevation"
summary: "库的阴影层级：对话框最高，浮层居中，tooltip 最低。"
entries:
  - "Elevation"
order: 5
source: "https://github.com/vleny/vleny-ui/blob/main/theme/theme.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/theme#Elevation"
---

库的阴影层级：对话框最高，浮层居中，tooltip 最低。用 `tk.Elevate(e, level)` 给一个元素加上对应层级的阴影。

## 用法

```go title="view.go"
panel := ui.Column(c).Background(theme.Of(c).SurfaceOverlay).Radius(theme.Of(c).RadiusLG)
theme.Of(c).Elevate(panel, theme.ElevationOverlay)
```

## 签名

```go title="type" sig
type Elevation int

const (
	ElevationDialog Elevation = iota
	ElevationOverlay
	ElevationTooltip
)

func (t *Tokens) Elevate(e ui.Element, level Elevation) ui.Element
```

## 参数

| 取值 | 说明 |
| --- | --- |
| ElevationDialog | 零值；对话框面板，最高一层。 |
| ElevationOverlay | 浮出面板，例如 popover 与 select 弹层。 |
| ElevationTooltip | tooltip，最低一层。 |
