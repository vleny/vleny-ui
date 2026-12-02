---
title: "Drawer"
summary: "贴边的抽屉，复用对话框的遮罩与焦点。"
entries:
  - "Drawer"
order: 5
source: "https://github.com/vleny/vleny-ui/blob/main/ui/drawer.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Drawer"
---

`*open` 为真时把面板贴在窗口边缘：遮罩与焦点陷阱和对话框相同，面板贴边而不是居中。`body` 构建页头与页脚之间的内容；点遮罩或按 Escape 关闭。

## 用法

```go title="view.go"
vui.Drawer(c, &inspectorOpen, vui.DrawerProps{
	Side:  vui.DrawerRight,
	Title: "详细信息",
	Size:  360,
}, func() {
	vui.Field(c, vui.FieldProps{Label: "备注"}, func() {
		vui.TextArea(c, &note, vui.TextAreaProps{})
	})
})
```

## 签名

```go title="func" sig
func Drawer(c *ui.Context, open *bool, p DrawerProps, body func()) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Side | DrawerSide | 贴靠的边；零值 `DrawerRight`。另有 `DrawerLeft`、`DrawerBottom`。 |
| Size | float32 | 侧边时是宽度，底边时是高度；零或负数取 `DrawerSizeDefault`（320）。 |
| Title | string | 标题；空字符串不画。 |
| Description | string | 标题下的说明；空字符串不画。 |
| Footer | func() | 底栏；`nil` 不画。 |

## 行为与约束

- 面板从边缘滑入，关闭时沿原路滑出、遮罩同步淡出，播完一个 `MotionFast`（167ms）后才返回空元素；这期间面板不接收输入。`*open` 为 `false` 时照常调用 `Drawer`，退场才播得出来。
- `Dismissed()` 报告遮罩或 Escape 引起的关闭；这条路同样写回调用方的 `*open`。
- 常驻的侧栏用 `NavPane`；`Drawer` 是会遮住页面的临时面板。
