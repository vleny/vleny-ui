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
| [`SettingsExpander`](#settingsexpander) | 可折叠的设置卡：整行头部开合一组 SettingsItem。 |
| [`SettingsItem`](#settingsitem) | SettingsExpander 里的一行：缩进到图标列，带顶部分隔线。 |

## 用法

### SettingsExpander

可折叠的设置卡：头部按 SettingsCard 排图标、标题、说明与尾部控件，整行头部都是 disclosure 触发器，点击任意位置都能开合下面一组 SettingsItem，右端的 32 方形箭头只作指示。高度动画与 disclosure 语义由 MyGo 的 `CollapsibleBase` 提供，箭头随展开进度从下翻到上；头部与行共用同一张 raised 卡片的背景。

```go title="view.go"
advanced := ui.NewSignal(false)
vui.SettingsExpander(advanced, vui.SettingsExpanderProps{
	Header:       "高级",
	Description:  "较少改动的选项。",
	Icon:         vui.Icon("settings"),
	ChevronLabel: "展开高级设置",
}, func() {
	vui.SecondaryButton("管理").OnClick(func() {
		openManagement()
	})
}, func() {
	vui.SettingsItem(vui.SettingsCardProps{
		Header: "Wi-Fi",
	}, func() {
		vui.Switch(wifi).Label("Wi-Fi")
	})
})
```

### SettingsItem

SettingsExpander 正文里的一行。标题、说明与右端控件和 SettingsCard 相同，但起点缩进到展开器的图标列，行顶画 1 DIP hairline，最小高 52，上下内边距 8，不带圆角，所以一叠行读作同一张卡。

```go title="view.go"
vui.SettingsExpander(advanced, vui.SettingsExpanderProps{
	Header:       "高级",
	Icon:         vui.Icon("settings"),
	ChevronLabel: "展开高级设置",
}, nil, func() {
	vui.SettingsItem(vui.SettingsCardProps{
		Header:      "Wi-Fi",
		Description: "连接到已知网络。",
	}, func() {
		vui.Switch(wifi).Label("Wi-Fi")
	})
	vui.SettingsItem(vui.SettingsCardProps{
		Header:  "清除缓存",
		OnClick: func() { cache.Clear() },
	}, nil)
})
```

## 签名

### SettingsExpander

```go title="func" sig
func SettingsExpander(open *ui.Signal[bool], p SettingsExpanderProps, content func(), items func()) ui.Element
```

### SettingsItem

```go title="func" sig
func SettingsItem(p SettingsCardProps, body func()) ui.Element
```

## 参数

### SettingsExpander

| 字段 / 参数 | 类型 | 说明 |
| --- | --- | --- |
| open | *ui.Signal[bool] | 展开状态；`nil` 时展开器自持，初始折叠。 |
| Header | string | 头部标题；没有 `ChevronLabel` 时也作为整行触发器的无障碍名称。 |
| Description | string | 标题下的说明；为空不画。 |
| Icon | *ui.SVG | 头部前置 20 图标；`nil` 不画。 |
| ChevronLabel | string | 整行触发器的无障碍名称，同时作为提示；为空退回 Header。 |
| Disabled | bool | 禁用头部触发器、头部控件与全部行。 |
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

- 整行头部是 disclosure 触发器，点击标题、说明或空白处都能开合。button 是叶子角色，所以尾部控件不放进触发器：触发器铺在底层，上层的透明面部只把没有控件的区域透给指针，控件仍是可点、可聚焦、可读屏的独立元素。
- 触发器向辅助技术报告展开状态，点击、Enter 与 Space 都能开合；焦点落在整行上，不会落在静态的标题文字上。
- 头部内容右对齐到 44 的位置，静态 `SettingsItem` 的控件也结束在同一列；头部右侧只留 4，好让 32 的箭头贴近卡片边缘。
- 展开与收起沿用 MyGo 折叠基座的 200 ms 高度动画，箭头按同一进度翻转；减少动效时立即到位。
- 宽度不足时不把头部控件折到标题下面；标题列先收缩，尾部控件保持可见。

### SettingsItem

- 只在 `SettingsExpander` 的面板里使用：它假设背景是展开器的 raised 卡片；单独放会看到一条没有上文的顶线。
- 静态行的右内边距为 44，让控件与展开器头部的内容右对齐；可点击行右内边距 16，14 的动作图标与 14 的间距正好占掉另外 28。
- 每行自己画顶线，第一行与展开器头部分开，后续行彼此分开。面板底部留 8，避免最后一行的悬停填充盖住卡片圆角。
- 标题不命名行内控件；`Switch` 等无可见标签的控件仍需自己 `.Label(...)`。
