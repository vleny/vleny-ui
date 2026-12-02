---
title: "DockRemoveTab"
summary: "从树、边缘或浮窗里删掉一个标签。"
kind: "函数"
order: 7
source: "https://github.com/vleny/vleny-ui/blob/main/ui/dock.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#DockRemoveTab"
---
把标签从布局里拿掉：树、边缘面板或浮窗都能找到。标签组空了就离开树，浮窗空了就离开布局。它返回是否找到该标签。

## 签名

```go title="func" sig
func DockRemoveTab(l *DockLayout, id string) bool
```

## 用法

```go title="view.go"
vui.Dock(c, layout, vui.DockProps{
	OnClose: func(tab vui.DockTab) {
		if app.ConfirmDiscard(tab) {
			vui.DockRemoveTab(layout, tab.ID)
		}
	},
})
```

- 通常从 `DockProps.OnClose` 里调用：库只报告关闭，删不删由应用决定。
- 下一帧画更短的布局；当前帧仍按调用前读到的标签列表继续画。
- ID 在整个布局里唯一；空 ID 不会被匹配。
