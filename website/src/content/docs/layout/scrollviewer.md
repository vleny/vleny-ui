---
title: "ScrollViewer"
summary: "滚轮平滑滚动、触控板直动、手指拖动时收起键盘的滚动容器。"
entries:
  - "ScrollViewer"
order: 4
source: "https://github.com/vleny/vleny-ui/blob/main/ui/scrollviewer.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#ScrollViewer"
---

## 用法

滚动容器：滚轮的一格由 MyGo 原生地滚成一次短促的平滑滚动，触控板的精确移动与惯性保持直动，像手指一样；手指拖动时会清除焦点并收起软键盘。滚动条、裁剪与键盘仍由 MyGo 的滚动视图负责。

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
- 滚轮与触控板的区别由 MyGo 的滚动视图处理：滚轮走平滑滚动，触控板走直动，滚动到边界会减速停下。
- 手指在容器内拖动会清除焦点并收起软键盘；单纯点击不收起。
- 外层滚动容器可嵌套：内层到边界后，未消费的滚动交给外层。
