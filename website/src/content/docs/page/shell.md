---
title: "Shell"
summary: "窗口外壳：标题栏、内容区与状态栏的堆叠，以及标题栏占位的查询。"
entries:
  - "Shell"
  - "TitleBar"
  - "TitleBarRoom"
order: 0
source: "https://github.com/vleny/vleny-ui/blob/main/ui/shell.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Shell"
---

| 入口 | 用途 |
| --- | --- |
| [`Shell`](#shell) | 堆叠标题栏、指令带、内容区与状态栏；返回标题栏是否绘制。 |
| [`TitleBar`](#titlebar) | 程序接管的窗口横条，给窗口按钮留位；全屏时返回 false。 |
| [`TitleBarRoom`](#titlebarroom) | 窗口按钮占去的高度；浮层用它避开按钮。 |

## 用法

### Shell

堆叠标题栏、指令带、内容区和状态栏。四个槽位都可选，返回标题栏是否绘制。

```go title="view.go"
drawn := vui.Shell(vui.ShellProps{
	TitleBar: &vui.TitleBarProps{Title: "示例程序"},
	Toolbar: func() {
		vui.Toolbar(vui.ToolbarProps{Label: "页面操作"}, func() {
			vui.SecondaryButton("筛选")
		})
	},
	Status: func() {
		vui.StatusBar(vui.StatusBarProps{Label: "窗口状态"}, func() {
			vui.StatusLeading(func() {
				vui.StatusItem("就绪", vui.StatusItemProps{})
			})
			vui.StatusTrailing(func() {
				vui.StatusItem("已保存", vui.StatusItemProps{})
			})
		})
	},
}, func() {
	// The page's own layout: title and body column belong to the application.
	ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
		ui.Column().Style(style.Width(vui.PageColumnWidth), style.MaxWidth(style.Percent(100)), style.Padding(vui.PageSidePadding), style.Gap(24)).Children(func() {
			// The page body.
		})
	})
})

if !drawn {
	// Full screen has no title bar; reset state that depends on it.
	menuOpen.Set(false)
}
```

### TitleBar

程序接管的窗口横条，保留系统窗口按钮。负责拖动并让出按钮占位，返回横条是否绘制。

```go title="view.go"
drawn := vui.TitleBar(vui.TitleBarProps{
	Mark:    vui.Icon("star"),
	Title:   "示例程序",
	Context: projectName,
	Actions: func() {
		vui.ActionIcon(vui.Icon("settings"), vui.ActionIconProps{Title: "设置"})
	},
})
if !drawn {
	titleMenuOpen.Set(false)
}
```

### TitleBarRoom

窗口按钮在上边缘占去的高度，全屏时为零。需要避开按钮的浮层用它决定起点。

```go title="view.go"
// Start a top-docked overlay below the window buttons.
ui.Column().PaddingTop(vui.TitleBarRoom()).Children(func() {
	// overlay content
})
```

## 签名

### Shell

```go title="func" sig
func Shell(p ShellProps, body func()) bool
```

### TitleBar

```go title="func" sig
func TitleBar(p TitleBarProps) bool
```

### TitleBarRoom

```go title="func" sig
func TitleBarRoom() float32
```

## 参数

### Shell

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| TitleBar | *TitleBarProps | 顶部横条；`nil` 不画。 |
| Nav | func() | 内容前缘的导航槽，通常在里面调用 `NavPane`；`nil` 不画。 |
| Toolbar | func() | 内容上方的指令带；`nil` 不画。 |
| Status | func() | 底部状态带；`nil` 不画。 |

### TitleBar

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Mark | *ui.SVG | 前缘的产品标记；`nil` 不画。 |
| Title | string | 程序名，纯文本。 |
| Context | string | 第二行身份，例如当前项目名；空字符串连同分隔符一起隐藏。 |
| ContextWidth | float32 | `Context` 的宽度上限；零值取 320。 |
| Actions | func() | 尾部条目，从右边缘开始；`nil` 不画。 |

## 行为与约束

### Shell

- 返回值与 `TitleBar` 相同：全屏时为 `false`。
- `Nav` 槽里通常放 `NavPane`；它自己决定宽度与折叠，不要在外层再包宽度。

### TitleBar

- 全屏时返回 `false`；打开着的标题栏菜单要在此时复位。
- 窗口按钮的宽度由基座给出，不要固定横条的内边距。
- 这里只放身份和少量全局操作。

### TitleBarRoom

- 只在自绘标题栏时非零；系统标题栏或全屏时为 0，可以直接用。
- 普通页面内容不需要调用它；`Shell` 已经让出这部分。
