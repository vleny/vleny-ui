---
title: "Shell"
summary: "堆叠标题栏、指令带、内容区与状态栏；返回标题栏是否绘制。"
kind: "函数"
order: 0
source: "https://github.com/vleny/vleny-ui/blob/main/ui/shell.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Shell"
---
堆叠标题栏、指令带、内容区和状态栏。四个槽位都可选，返回标题栏是否绘制。

## 签名

```go title="func" sig
func Shell(c *ui.Context, p ShellProps, body func()) bool
```

## 用法

```go title="view.go"
drawn := vui.Shell(c, vui.ShellProps{
	TitleBar: &vui.TitleBarProps{Title: "示例程序"},
	Toolbar: func() {
		vui.Toolbar(c, vui.ToolbarProps{Label: "页面操作"}, func() {
			vui.SecondaryButton(c, "筛选")
		})
	},
	Status: func() {
		vui.StatusItem(c, "就绪", "", nil)
		vui.StatusSpacer(c)
		vui.StatusItem(c, "已保存", "", nil)
	},
}, func() {
	// The page's own layout: title and body column belong to the application.
	ui.Scroll(c).Fill().Children(func() {
		ui.Column(c).Width(vui.PageColumnWidth).MaxWidthPercent(100).
			Padding(vui.PageSidePadding).Gap(24).Children(func() {
			// The page body.
		})
	})
})

if !drawn {
	// Full screen has no title bar; reset state that depends on it.
	menuOpen = false
}
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| TitleBar | *TitleBarProps | 顶部横条；`nil` 不画。 |
| Nav | func() | 内容前缘的导航槽，通常在里面调用 `NavPane`；`nil` 不画。 |
| Toolbar | func() | 内容上方的指令带；`nil` 不画。 |
| Status | func() | 底部状态带；`nil` 不画。 |

- 返回值与 `TitleBar` 相同：全屏时为 `false`。
- `Nav` 槽里通常放 `NavPane`；它自己决定宽度与折叠，不要在外层再包宽度。
