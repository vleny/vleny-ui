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

按下后保持按下状态，再点一次松开，用于加粗、斜体、自动换行这类独立开关。`*on` 由调用方持有，`Changed()` 只在变化的那一帧为真。

```go title="view.go"
// The caller owns the state; Changed reports the pass it flipped in.
if vui.ToggleButton(c, &bold, "加粗", vui.ToggleButtonProps{}).Changed() {
	doc.SetBold(bold)
}

// An icon sits before the label and takes its color.
vui.ToggleButton(c, &preview, "预览", vui.ToggleButtonProps{Icon: vui.Icon("eye")})
```

多个开关排成一行时，和普通按钮一样放进 `ui.Row`；每个开关各自是 Tab 停靠点。

```go title="view.go"
ui.Row(c).Gap(8).Children(func() {
	vui.ToggleButton(c, &bold, "加粗", vui.ToggleButtonProps{})
	vui.ToggleButton(c, &italic, "斜体", vui.ToggleButtonProps{})
	vui.ToggleButton(c, &underline, "下划线", vui.ToggleButtonProps{})
})
```

## 签名

```go title="func" sig
func ToggleButton(c *ui.Context, on *bool, label string, p ToggleButtonProps) ui.Element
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
- `on` 为空指针是编程错误，会 panic。
- 按钮只改动 `*on`；`Changed()` 在变化的那一帧返回 true，和 `Checkbox` 一样，读取后由调用方决定要做什么。
- 开启时的悬停与按下沿 `AccentHover`、`AccentActive` 逐档变化；`On: vui.Primary` 改成主色的三档。
- `label` 非空时绘制文本，无障碍名称也取自它；只有图标时记得用 `.Label(...)` 补名称。
- 图标与标签同色，字母大小跟随尺寸阶梯；`Dashed` 与 `Link` 没有可压下的表面，开启时按 `Default` 的外观处理。
