---
title: "ScrollViewer"
summary: "滚轮平滑滚动、触控板直动的滚动容器。"
entries:
  - "ScrollViewer"
order: 4
source: "https://github.com/vleny/vleny-ui/blob/main/ui/scrollviewer.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#ScrollViewer"
---

## 用法

滚动容器：滚轮的一格变成一次短促的平滑滚动，触控板的精确移动与惯性保持直动，像手指一样。滚动条、裁剪与键盘仍由 MyGo 的滚动视图负责。

```go title="view.go"
vui.ScrollViewer(func() {
	for _, row := range rows {
		vui.ListRow(row)
	}
}).Style(s.Width(s.Fill), s.Height(320)).Label("日志")
```

## 签名

```go title="func" sig
func ScrollViewer(body func()) ui.Element
```

## 行为与约束

- 给容器尺寸：它填满父布局给的空间，否则按内容高度。
- 只有当前方向还能滚时才接管滚轮；到边界后把手势让给外层滚动容器。
- 精确滚动（触控板、触屏惯性）不经过本库的动画，保持直接跟手。
