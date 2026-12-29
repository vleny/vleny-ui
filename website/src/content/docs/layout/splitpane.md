---
title: "SplitPane"
summary: "可拖动的双栏或上下分栏。"
entries:
  - "SplitPane"
order: 3
source: "https://github.com/vleny/vleny-ui/blob/main/ui/splitpane.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#SplitPane"
---

## 用法

把两个区域并排或上下叠放，中间是可拖动、也可用方向键移动的分隔条。`size` 指向第一栏的尺寸，单位由 `Percent` 决定。拖动、按键、焦点、分隔条角色与范围由 MyGo 提供；库选方向与单位，应用双击复位，并可用 `Label` 给分隔条命名。

```go title="view.go"
selected := ui.NewSignal("overview")
split := ui.NewSignal(float32(280))
vui.SplitPane(split, vui.SplitPaneProps{Reset: 280},
	func() {
		tree := vui.NavPane(selected, vui.NavPaneProps{})
		tree.Root.Children(func() {
			tree.Section("基础", nil, func() {
				tree.Item("overview", "概览", vui.NavItemProps{})
			})
		})
	},
	func() {
		ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(body)
	},
)
```

## 签名

```go title="func" sig
func SplitPane(size *ui.Signal[float32], p SplitPaneProps, first, second func()) *ui.SplitElement
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Vertical | bool | 上下叠放，而不是左右并排。 |
| Percent | bool | 把 `size` 读作第一栏占可用空间的百分比（0 到 100）；零值读作 DIP。 |
| Reset | float32 | 双击分隔条时第一栏回到的尺寸，单位同 `size`；零值不复位。 |
| Collapsed | `*ui.Signal[bool]` | 为真时隐藏第一栏与分隔条，第二栏占满；展开后恢复。`nil` 表示不折叠。 |
| LimitsFunc | `func(room float32) ui.SplitLimits` | 按可用空间返回两栏的最小/最大尺寸（DIP）；`nil` 表示不设动态限制。 |
| Handle | float32 | 分隔条拖动句柄的粗细（DIP），以分隔条为中心覆盖两栏；零值保持基座默认（6，若间距更粗则取间距）。两栏的空间不变。 |
| Label | string | 分隔条的无障碍名称，也用于测试查找；空字符串保持基座按界面语言给出的 “Divider”。 |

## 行为与约束

- `size` 为 `nil` 是编程错误，会 panic；两个栏回调为 `nil` 时画空。
- 返回 `*ui.SplitElement`，可以继续调用 MyGo 的分栏方法；底层根元素在 `.Element`。
- `Label` 只命名分隔条，不绘制可见文字；辅助技术读到的角色仍是 splitter，名称由它替代基座的本地化默认值。
- 基座保证分隔条离两侧至少 10 DIP，并记住窗口太小时用户拖到过的尺寸。
- `Reset` 只在大于零时生效，且按分隔条自己的单位解释。
- `Handle` 只放粗拖动命中区域，不改变两栏的尺寸或间距。
- `Collapsed` 为真时第一栏与分隔条隐藏，第二栏占满分栏空间，`size` 与第一栏内部状态保留；展开后恢复原样。
- `LimitsFunc` 的 `room` 是沿分栏方向两栏与分隔条共享的空间（DIP，已扣除分栏内边距），布局、缩放与拖动时都会重新计算，用来约束拖动、方向键和两栏尺寸；它应当只计算 `room`，读到其他变化时在 `Effect` 里重新调用返回的 `SplitElement.LimitsFunc`。
