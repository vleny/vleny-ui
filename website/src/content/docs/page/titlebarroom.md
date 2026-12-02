---
title: "TitleBarRoom"
summary: "窗口按钮占去的高度；浮层用它避开按钮。"
kind: "函数"
order: 2
source: "https://github.com/vleny/vleny-ui/blob/main/ui/shell.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#TitleBarRoom"
---
窗口按钮在上边缘占去的高度，全屏时为零。需要避开按钮的浮层用它决定起点。

## 签名

```go title="func" sig
func TitleBarRoom(c *ui.Context) float32
```

## 用法

```go title="view.go"
// Start a top-docked overlay below the window buttons.
ui.Column(c).PaddingTop(vui.TitleBarRoom(c)).Children(func() {
	// overlay content
})
```

- 只在自绘标题栏时非零；系统标题栏或全屏时为 0，可以直接用。
- 普通页面内容不需要调用它；`Shell` 已经让出这部分。
