---
title: "Card"
summary: "容纳一组内容的表面：预览、图标题注、正文与动作；三档外观，可整卡点击。"
entries:
  - "Card"
order: 0
source: "https://github.com/vleny/vleny-ui/blob/main/ui/card.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Card"
---

## 用法

一张卡片容纳同一个概念的内容：可选预览、图标与标题、说明、调用方排的正文，以及底部动作。它沿用 `SettingsCard` 的 raised 表面、1 DIP hairline 与 8 圆角，内边距 16；预览贴到卡片的边缘，由圆角裁剪。

```go title="view.go"
vui.Card(c, vui.CardProps{
	Header:      "发布",
	Description: "把构建推到集群。",
	Icon:        vui.Icon("rocket"),
	Footer: func() {
		vui.SecondaryButton(c, "查看")
	},
}, func() {
	vui.Hint(c, "最近一次：12 分钟前")
})
```

`CardFilled`（零值）是页面上的默认卡片。`CardOutline` 不填自己的底、只画一档控件边，适合已经位于 raised 表面的卡片。`CardSubtle` 静止时不画表面，只在悬停与按下时填色，用于在另一张卡片里分组内容，不叠第二层框。

```go title="view.go"
vui.Card(c, vui.CardProps{Appearance: vui.CardOutline, Header: "审计"}, nil)
vui.Card(c, vui.CardProps{Appearance: vui.CardSubtle, Header: "缓存"}, nil)
```

`OnClick` 把整张卡变成按钮；`Preview` 放图片或图形，横向贴边。

```go title="view.go"
vui.Card(c, vui.CardProps{
	Header:      "本月报告",
	Description: "打开报表查看趋势。",
	Preview: func() {
		ui.Column(c).FillWidth().Height(88).Background(theme.Of(c).FillSubtle)
	},
	OnClick: func() { openReport() },
}, nil)
```

## 签名

```go title="func" sig
func Card(c *ui.Context, p CardProps, body func()) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Header | string | 标题，14 / 20、中号字重、单行；为空不画。 |
| Description | string | 标题下的说明，12 / 18、description 色，按卡片宽度换行；为空不画。 |
| Icon | *ui.SVG | 标题前 20 见方的图标；`nil` 不画，文字回到左边缘。 |
| Appearance | CardAppearance | 表面档位，见下表；零值是 `CardFilled`。 |
| Preview | func() | 标题上方的预览内容，贴住卡片左右边缘并被圆角裁剪；`nil` 不画。 |
| Footer | func() | 正文下方的动作行，子项间距 8；`nil` 不画。 |
| OnClick | func() | 让整张卡成为按钮：可获得焦点，悬停与按下换填充；`nil` 保持静态卡片。 |
| Disabled | bool | 禁用整卡与其中内容；用 `DisabledTip` 解释原因。 |

| Appearance | 表面 |
| --- | --- |
| `CardFilled` | `SurfaceRaised` 填充 + hairline；悬停加 `Fill`，按下加 `FillStrong`。 |
| `CardOutline` | 透明底 + 一档 `Border`；悬停 `Fill`，按下 `FillStrong`。 |
| `CardSubtle` | 静止无填充、无描边；悬停 `Fill`，按下 `FillStrong`。 |

## 行为与约束

- 卡片填满父级给的宽度，高度由内容决定；空卡片仍画出 16 的内边距，可作为占位。
- `Preview` 在卡片自己的圆角裁剪内运行，内容贴边；标题、正文与页脚仍在 16 的内边距里。
- 可点击的卡片是一个 button 叶子角色：读屏只读由 Header 与 Description 拼成的名称，正文与页脚里的控件对它不可达。需要放控件时用静态卡片。
- Header 与 Description 都为空的可点击卡片没有名称；在返回的 `ui.Element` 上调用 `.Label(...)`，例如只有预览图的卡片。
- 卡片不接受选中状态；需要单选或多选时，把卡片包进 `RadioGroup` 或配合 `Checkbox` 自行绘制。
- 设置页的一行（右侧控件、可折起的一组行）用 `SettingsCard`、`SettingsItem` 与 `SettingsExpander`，它们有各自的密度与行为。
