---
title: "SettingsCard"
summary: "设置页的一行：图标、标题、说明与右侧控件；可点时整行是链接。"
entries:
  - "SettingsCard"
order: 0
source: "https://github.com/vleny/vleny-ui/blob/main/ui/settings.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#SettingsCard"
---

设置页的一行：前置图标、14 / 20 标题、12 / 18 说明，右端放改变设置的控件。卡片用 raised 表面、1 DIP hairline 与 8 圆角，内边距 16，最小高 68；样式对齐 WinUI 3 的 SettingsCard，但圆角跟随本库的卡片档。

## 用法

```go title="view.go"
vui.SettingsCard(c, vui.SettingsCardProps{
	Header:      "同步",
	Description: "在后台保持文件一致。",
	Icon:        vui.Icon("refresh-cw"),
}, func() {
	vui.Switch(c, &sync).Label("同步")
})

vui.SettingsCard(c, vui.SettingsCardProps{
	Header:      "网络设置",
	Description: "代理、DNS 与证书。",
	OnClick:     func() { openNetwork() },
}, nil)
```

## 签名

```go title="func" sig
func SettingsCard(c *ui.Context, p SettingsCardProps, body func()) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Header | string | 行的标题；可点击时也参与行的无障碍名称。 |
| Description | string | 标题下的说明，12 / 18 次要色；为空不画。 |
| Icon | *ui.SVG | 标题前 20 见方的图标；`nil` 不画，文字回到 16 的起点。 |
| OnClick | func() | 让整行成为链接：可获得焦点、悬停与按下换填充，右端画动作图标；`nil` 保持静态行。 |
| ActionIcon | *ui.SVG | 替换默认的 chevron-right；`OnClick` 为 `nil` 时忽略。 |
| Disabled | bool | 禁用整卡与其中控件；默认整体调暗，用 `DisabledTip` 解释原因。 |

## 行为与约束

- 零值是一张没有文字、图标和控件的空卡，最小宽 148、最小高 68。
- `body` 画右端控件；为 `nil` 时只留标题。长度不够时先压缩标题列，说明以省略号收尾，完整值在提示里。
- 标题行是文本，不会自动成为内部控件的名称。不带可见标签的控件（如 `Switch`）仍要自己 `.Label(...)`。
- 可点击的卡片是一个 button 叶子角色：读屏只读由 Header 与 Description 拼成的名称。此时正文不要再放可交互控件。
- 窄窗口不把右端控件折到标题下面（WinUI 的 476 断点不复刻），宽度由外层布局决定。
