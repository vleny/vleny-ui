---
title: "SettingsExpander"
summary: "可折叠的设置卡，以及展开面板里的一行。"
entries:
  - "SettingsExpander"
  - "SettingsItem"
order: 1
source: "https://github.com/vleny/vleny-ui/blob/main/ui/settings.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#SettingsExpander"
---

| 入口 | 用途 |
| --- | --- |
| [`SettingsExpander`](#settingsexpander) | 可折叠的设置卡：右端箭头开合一组 SettingsItem。 |
| [`SettingsItem`](#settingsitem) | SettingsExpander 里的一行：缩进到图标列，带顶部分隔线。 |

## 用法

### SettingsExpander

可折叠的设置卡：头部按 SettingsCard 排图标、标题、说明与尾部控件，右端的 32 方形箭头按钮开合下面一组 SettingsItem。高度动画与 disclosure 语义由 MyGo 的 `CollapsibleBase` 提供，箭头随展开进度从下翻到上；头部与行共用同一张 raised 卡片的背景。

```go title="view.go"
vui.SettingsExpander(c, &advanced, vui.SettingsExpanderProps{
	Header:       "高级",
	Description:  "较少改动的选项。",
	Icon:         vui.Icon("settings"),
	ChevronLabel: "展开高级设置",
}, func() {
	if vui.SecondaryButton(c, "管理").Clicked() {
		openManagement()
	}
}, func() {
	vui.SettingsItem(c, vui.SettingsCardProps{
		Header: "Wi-Fi",
	}, func() {
		vui.Switch(c, &wifi).Label("Wi-Fi")
	})
})
```

### SettingsItem

SettingsExpander 正文里的一行。标题、说明与右端控件和 SettingsCard 相同，但起点缩进到展开器的图标列，行顶画 1 DIP hairline，最小高 52，上下内边距 8，不带圆角，所以一叠行读作同一张卡。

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

## 签名

### SettingsExpander

```go title="func" sig
func SettingsExpander(c *ui.Context, open *bool, p SettingsExpanderProps, content func(), items func()) ui.Element
```

### SettingsItem

```go title="func" sig
func SettingsItem(c *ui.Context, p SettingsCardProps, body func()) ui.Element
```

## 参数

### SettingsExpander

| 字段 / 参数 | 类型 | 说明 |
| --- | --- | --- |
| open | *bool | 展开状态；`nil` 时展开器自持，初始折叠。 |
| Header | string | 头部标题；没有 `ChevronLabel` 时也作为箭头的无障碍名称。 |
| Description | string | 标题下的说明；为空不画。 |
| Icon | *ui.SVG | 头部前置 20 图标；`nil` 不画。 |
| ChevronLabel | string | 箭头按钮的无障碍名称，同时作为提示；为空退回 Header。 |
| Disabled | bool | 禁用头部、箭头与全部行。 |
| content | func() | 头部右端的控件，画在箭头之前；`nil` 不画。 |
| items | func() | 展开后显示的行，用 `SettingsItem` 构建；`nil` 画空面板。 |

### SettingsItem

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Header | string | 行的标题；可点击时也参与行的无障碍名称。 |
| Description | string | 标题下的说明；为空不画。 |
| Icon | *ui.SVG | 行内的前置图标；一般留空，行本身已经缩进到头部图标列之后。 |
| OnClick | func() | 让整行成为链接，右端画 chevron-right；`nil` 保持静态行。 |
| ActionIcon | *ui.SVG | 替换默认的 chevron-right；`OnClick` 为 `nil` 时忽略。 |
| Disabled | bool | 禁用这一行与其中控件。 |

## 行为与约束

### SettingsExpander

- 只有右端的箭头是 disclosure 触发器，不像 WinUI 那样整行可点。button 是叶子角色，把尾部控件包进触发器会让读屏看不到它；代价是点标题文字不开合，所以给 `ChevronLabel` 说明这个按钮做什么。
- 箭头向辅助技术报告展开状态，点击、Enter 与 Space 都能开合；焦点只落在箭头上，不会落在静态的头部文字上。
- 头部内容右对齐到 44 的位置，静态 `SettingsItem` 的控件也结束在同一列；头部右侧只留 4，好让 32 的箭头贴近卡片边缘。
- 展开与收起沿用 MyGo 折叠基座的 200 ms 高度动画，箭头按同一进度翻转；减少动效时立即到位。
- 宽度不足时不把头部控件折到标题下面；标题列先收缩，尾部控件保持可见。

### SettingsItem

- 只在 `SettingsExpander` 的面板里使用：它假设背景是展开器的 raised 卡片；单独放会看到一条没有上文的顶线。
- 静态行的右内边距为 44，让控件与展开器头部的内容右对齐；可点击行右内边距 16，14 的动作图标与 14 的间距正好占掉另外 28。
- 每行自己画顶线，第一行与展开器头部分开，后续行彼此分开。面板底部留 8，避免最后一行的悬停填充盖住卡片圆角。
- 标题不命名行内控件；`Switch` 等无可见标签的控件仍需自己 `.Label(...)`。
