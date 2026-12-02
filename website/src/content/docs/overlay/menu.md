---
title: "Menu"
summary: "由调用方持有开合状态的菜单，支持子菜单。"
kind: "函数"
order: 4
source: "https://github.com/vleny/vleny-ui/blob/main/ui/menu.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Menu"
---
`*open` 为真时显示 `items` 菜单。触发器的焦点、按键、Escape、点击外部和菜单角色由 MyGo 提供；库提供抬高面板与行外观。返回的触发器没有外观和内容，需要自己给它标签或图标。

## 签名

```go title="func" sig
func Menu(c *ui.Context, open *bool, items []MenuItemProps, onPick func(i int)) ui.Element
```

## 用法

```go title="view.go"
items := []vui.MenuItemProps{
	{Label: "新建", Shortcut: "Ctrl N"},
	{Label: "显示侧栏", Checkbox: true, Checked: sidebarOn},
	{Separator: true},
	{Label: "更多", Submenu: []vui.MenuItemProps{
		{Label: "导出…", Action: exportFile},
	}},
	{Label: "删除", Danger: true, Action: removeItem},
}

trigger := vui.Menu(c, &menuOpen, items, func(i int) {
	// Rows with Action report themselves; other rows report by Items index.
	pick(i)
})
vui.StyleButton(c, trigger, "操作", vui.ButtonProps{})
```

## MenuItemProps

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Label | string | 行文字，也是辅助技术读取的名称。 |
| Shortcut | string | 行尾的快捷键文字；快捷键本身由调用方处理。 |
| Danger | bool | 行用错误色；文字本身仍要说明动作。 |
| Disabled | bool | 跳过按键与指针，基座会把行调暗。 |
| Checkbox | bool | 把行变成复选菜单项；基座不会替你翻转状态。 |
| Checked | bool | 仅当 `Checkbox` 为真时显示勾选。 |
| Separator | bool | 用一条分隔线代替行；后续行仍保留在原下标。 |
| Submenu | []MenuItemProps | 右侧子菜单；有子菜单的行是父节点，不会执行 `Action`。 |
| Action | func() | 选择该行时运行；设了它就不走菜单的 `onPick`。 |

- `onPick` 收到行在 `items` 里的下标；分隔线也占下标。
- 子菜单里的行只通过自己的 `Action` 报告，单个下标无法表达路径。
- 子菜单有预测锥：指针朝子菜单移动时，经过的其它行不会立刻切换；离开锥形 300ms 后才切换。
- 空 `items` 画空面板；`onPick` 为 `nil` 时选择行不报告。
- 开合状态由调用方持有；不想持有就用 `MenuButton`。
