---
title: "ToggleButton"
summary: "按下后保持按下状态、再点一次松开的按钮，可配图标并选择开启时的表面。"
entries:
  - "ToggleButton"
order: 4
source: "https://github.com/vleny/vleny-ui/blob/main/ui/togglebutton.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#ToggleButton"
---

## 用法

按下后保持按下状态，再点一次松开，用于加粗、斜体、自动换行这类独立开关。`*ui.Signal[bool]` 由调用方持有，`OnClick` 在信号翻转后运行。

```go title="view.go"
bold := ui.NewSignal(false)
preview := ui.NewSignal(false)

vui.ToggleButton(bold, "加粗", vui.ToggleButtonProps{}).OnClick(func() {
	doc.SetBold(bold.Get())
})

// An icon sits before the label and takes its color.
vui.ToggleButton(preview, "预览", vui.ToggleButtonProps{Icon: vui.Icon("eye")})
```

多个开关排成一行时，和普通按钮一样放进 `ui.Row`；每个开关各自是 Tab 停靠点。

```go title="view.go"
ui.Row().Style(style.Gap(8)).Children(func() {
	vui.ToggleButton(bold, "加粗", vui.ToggleButtonProps{})
	vui.ToggleButton(italic, "斜体", vui.ToggleButtonProps{})
	vui.ToggleButton(underline, "下划线", vui.ToggleButtonProps{})
})
```

## 签名

```go title="func" sig
func ToggleButton(on *ui.Signal[bool], label string, p ToggleButtonProps) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Size | Size | 尺寸阶梯；零值 `Middle`，与同尺寸按钮同高。 |
| Variant | ButtonVariant | 未开启时的表面，取值同 `Button`。 |
| On | ButtonVariant | 开启时的表面；零值 `Default` 是 WinUI 的 accent 填充，`Primary` 改用主色阶梯，其余取值同样落在 accent 填充。 |
| Icon | *ui.SVG | 标签前的图标；nil 不画。 |

## 行为与约束

- 零值是中等尺寸的常规描边按钮，无需初始化：关闭时是带描边的表面，开启时是 accent 填充配 accent 前景色。
- `on` 为 nil 是编程错误，会 panic。
- 按钮只改动 `on` 信号；需要跟随翻转做别的事时在 `OnClick` 里读 `on.Get()`。
- 开启时的悬停与按下沿 `AccentHover`、`AccentActive` 逐档变化；`On: vui.Primary` 改成主色的三档。
- `label` 非空时绘制文本，无障碍名称也取自它；只有图标时记得用 `.Label(...)` 补名称。
- 图标与标签同色，字母大小跟随尺寸阶梯；`Dashed` 与 `Link` 没有可压下的表面，开启时按 `Default` 的外观处理。
