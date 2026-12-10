---
title: "Drawer"
summary: "贴边的抽屉，复用对话框的遮罩与焦点。"
entries:
  - "Drawer"
order: 5
source: "https://github.com/vleny/vleny-ui/blob/main/ui/drawer.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Drawer"
---

## 用法

`open` 为真时把面板贴在窗口边缘：遮罩与焦点陷阱和对话框相同，面板贴边而不是居中。`body` 构建页头与页脚之间的内容；点遮罩或按 Escape 关闭。

```go title="view.go"
vui.Drawer(inspectorOpen, vui.DrawerProps{
	Side:  vui.DrawerRight,
	Title: "详细信息",
	Size:  360,
}, func() {
	vui.Field(vui.FieldProps{Label: "备注"}, func() {
		vui.TextArea(note, vui.TextAreaProps{})
	})
})
```

## 签名

```go title="func" sig
func Drawer(open *ui.Signal[bool], p DrawerProps, body func())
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

- 面板按自身宽（或高）整块滑入，进场 250ms、退场 167ms，遮罩同档淡入淡出；面板本身保持不透明，退场播完才返回空元素，这期间面板不接收输入。`open` 为 `false` 时照常调用 `Drawer`，退场才播得出来。
- 正文在页头与页脚之间滚动：内容再长也不会把页脚推出窗口。页头与页脚各用一条细分隔线与正文分开。
- 页头只在给出 `Title` 或 `Description` 时出现，页脚只在给出 `Footer` 时出现。
- 面板贴边，只在朝向页面的一侧收 `RadiusLG`（8）圆角。
- `Dismissed()` 报告遮罩或 Escape 引起的关闭；这条路同样写回调用方的 `open`。
- 常驻的侧栏用 `NavPane`；`Drawer` 是会遮住页面的临时面板。
