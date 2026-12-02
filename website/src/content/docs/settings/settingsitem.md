---
title: "SettingsItem"
summary: "SettingsExpander 里的一行：缩进到图标列，带顶部分隔线。"
kind: "函数"
order: 1
source: "https://github.com/vleny/vleny-ui/blob/main/ui/settings.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#SettingsItem"
---
SettingsExpander 正文里的一行。标题、说明与右端控件和 SettingsCard 相同，但起点缩进到展开器的图标列，行顶画 1 DIP hairline，最小高 52，上下内边距 8，不带圆角，所以一叠行读作同一张卡。

## 签名

```go title="func" sig
func SettingsItem(c *ui.Context, p SettingsCardProps, body func()) ui.Element
```

## 用法

```go title="view.go"
vui.SettingsExpander(c, &advanced, vui.SettingsExpanderProps{
	Header:       "高级",
	Icon:         vui.Icon("settings"),
	ChevronLabel: "展开高级设置",
}, nil, func() {
	vui.SettingsItem(c, vui.SettingsCardProps{
		Header:      "Wi-Fi",
		Description: "连接到已知网络。",
	}, func() {
		vui.Switch(c, &wifi).Label("Wi-Fi")
	})
	vui.SettingsItem(c, vui.SettingsCardProps{
		Header:  "清除缓存",
		OnClick: func() { cache.Clear() },
	}, nil)
})
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Header | string | 行的标题；可点击时也参与行的无障碍名称。 |
| Description | string | 标题下的说明；为空不画。 |
| Icon | *ui.SVG | 行内的前置图标；一般留空，行本身已经缩进到头部图标列之后。 |
| OnClick | func() | 让整行成为链接，右端画 chevron-right；`nil` 保持静态行。 |
| ActionIcon | *ui.SVG | 替换默认的 chevron-right；`OnClick` 为 `nil` 时忽略。 |
| Disabled | bool | 禁用这一行与其中控件。 |

- 只在 `SettingsExpander` 的面板里使用：它假设背景是展开器的 raised 卡片；单独放会看到一条没有上文的顶线。
- 静态行的右内边距为 44，让控件与展开器头部的内容右对齐；可点击行右内边距 16，14 的动作图标与 14 的间距正好占掉另外 28。
- 每行自己画顶线，第一行与展开器头部分开，后续行彼此分开。面板底部留 8，避免最后一行的悬停填充盖住卡片圆角。
- 标题不命名行内控件；`Switch` 等无可见标签的控件仍需自己 `.Label(...)`。
