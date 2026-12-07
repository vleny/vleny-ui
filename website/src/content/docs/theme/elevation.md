---
title: "Elevation"
summary: "库的阴影层级：对话框最高，浮层居中，tooltip 最低。"
entries:
  - "Elevation"
order: 6
source: "https://github.com/vleny/vleny-ui/blob/main/theme/theme.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/theme#Elevation"
---

## 用法

用 `theme.Elevate(e, level)` 给一个元素加上对应层级的阴影。持有 `*theme.Tokens` 的代码也可以用 `tk.Elevate`，两者等价。

```go title="view.go"
panel := ui.Column().Style(style.Background(theme.SurfaceOverlay), style.Radius(theme.RadiusLG))
theme.Elevate(panel, theme.ElevationOverlay)
```

## 签名

```go title="type" sig
type Elevation int

const (
	ElevationDialog Elevation = iota
	ElevationOverlay
	ElevationTooltip
)

func Elevate(e ui.Element, level Elevation) ui.Element
func (t *Tokens) Elevate(e ui.Element, level Elevation) ui.Element
```

## 参数

| 取值 | 说明 |
| --- | --- |
| ElevationDialog | 零值；对话框面板，最高一层。 |
| ElevationOverlay | 浮出面板，例如 popover 与 select 弹层。 |
| ElevationTooltip | tooltip，最低一层。 |
