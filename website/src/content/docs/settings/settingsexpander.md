---
title: "SettingsExpander"
summary: "可折叠的设置卡：右端箭头开合一组 SettingsItem。"
kind: "函数"
order: 2
source: "https://github.com/vleny/vleny-ui/blob/main/ui/settings.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#SettingsExpander"
---
可折叠的设置卡：头部按 SettingsCard 排图标、标题、说明与尾部控件，右端的 32 方形箭头按钮开合下面一组 SettingsItem。高度动画与 disclosure 语义由 MyGo 的 `CollapsibleBase` 提供，箭头随展开进度从下翻到上；头部与行共用同一张 raised 卡片的背景。

## 签名

```go title="func" sig
func SettingsExpander(c *ui.Context, open *bool, p SettingsExpanderProps, content func(), items func()) ui.Element
```

## 用法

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

## 参数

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

- 只有右端的箭头是 disclosure 触发器，不像 WinUI 那样整行可点。button 是叶子角色，把尾部控件包进触发器会让读屏看不到它；代价是点标题文字不开合，所以给 `ChevronLabel` 说明这个按钮做什么。
- 箭头向辅助技术报告展开状态，点击、Enter 与 Space 都能开合；焦点只落在箭头上，不会落在静态的头部文字上。
- 头部内容右对齐到 44 的位置，静态 `SettingsItem` 的控件也结束在同一列；头部右侧只留 4，好让 32 的箭头贴近卡片边缘。
- 展开与收起沿用 MyGo 折叠基座的 200 ms 高度动画，箭头按同一进度翻转；减少动效时立即到位。
- 宽度不足时不把头部控件折到标题下面；标题列先收缩，尾部控件保持可见。
