---
title: "Menu"
summary: "菜单的三种持有方式：调用方持有开合、自管理开的菜单按钮与右键菜单。"
entries:
  - "Menu"
  - "MenuButton"
  - "ContextMenu"
order: 3
source: "https://github.com/vleny/vleny-ui/blob/main/ui/menu.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Menu"
---

| 入口 | 用途 |
| --- | --- |
| [`Menu`](#menu) | 由调用方持有开合状态的菜单，支持子菜单。 |
| [`MenuButton`](#menubutton) | 自己管理开合的菜单按钮。 |
| [`ContextMenu`](#contextmenu) | 右键菜单，包住任意目标。 |

## 用法

### Menu

`*open` 为真时显示 `items` 菜单。触发器的焦点、按键、Escape、点击外部和菜单角色由 MyGo 提供；库提供抬高面板与行外观。返回的触发器没有外观和内容，需要自己给它标签或图标。

```go title="view.go"
items := []vui.MenuItemProps{
	{Label: "新建", Shortcut: "Ctrl N"},
	{Label: "显示侧栏", Checkbox: true, Checked: sidebarOn},
	{Separator: true},
	{Label: "排序", Submenu: []vui.MenuItemProps{
		{Label: "名称", Radio: true, Checked: sortBy == "name", Action: func() { sortBy = "name" }},
		{Label: "日期", Radio: true, Checked: sortBy == "date", Action: func() { sortBy = "date" }},
	}},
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

### MenuButton

显示 `label` 的按钮，点击打开 `items` 菜单，并自己管理开合。相当于带样式的 `Menu` 触发器加一个箭头。

```go title="view.go"
vui.MenuButton(c, "菜单", items, func(i int) { pick(i) })
```

### ContextMenu

给 `target` 一个右键菜单，返回同一个 `target`。次键按下、macOS 的 Control 点击、菜单键或 Shift+F10 都能打开；Escape、点击外部和菜单角色由 MyGo 提供，库提供面板与行外观。

```go title="view.go"
row := ui.Box(c).Focusable().Children(func() {
	ui.Text(c, note.title)
})
vui.ContextMenu(c, row, items, func(i int) { pick(i) })
```

## 签名

### Menu

```go title="func" sig
func Menu(c *ui.Context, open *bool, items []MenuItemProps, onPick func(i int)) ui.Element
```

### MenuButton

```go title="func" sig
func MenuButton(c *ui.Context, label string, items []MenuItemProps, onPick func(i int)) ui.Element
```

### ContextMenu

```go title="func" sig
func ContextMenu(c *ui.Context, target ui.Element, items []MenuItemProps, onPick func(i int)) ui.Element
```

## 参数

### Menu

#### MenuItemProps

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Label | string | 行文字，也是辅助技术读取的名称。 |
| Icon | *ui.SVG | 标签前的图标；`nil` 不画。任意一行有图标时，其余行留出同样宽度，标签保持对齐。 |
| Shortcut | string | 行尾的快捷键文字；快捷键本身由调用方处理。 |
| Danger | bool | 行用错误色；文字本身仍要说明动作。 |
| Disabled | bool | 跳过按键与指针，基座会把行调暗。 |
| Checkbox | bool | 把行变成复选菜单项；基座不会替你翻转状态。 |
| Radio | bool | 把行变成单选菜单项，属于一组只选一个的设置；优先于 `Submenu`。基座不会替你选中。 |
| Checked | bool | 仅当 `Checkbox` 或 `Radio` 为真时生效：复选行画勾，单选行画圆点。 |
| Separator | bool | 用一条分隔线代替行；后续行仍保留在原下标。 |
| Submenu | []MenuItemProps | 右侧子菜单；有子菜单的行是父节点，不会执行 `Action`。 |
| Action | func() | 选择该行时运行；设了它就不走菜单的 `onPick`。 |

## 行为与约束

### Menu

- `onPick` 收到行在 `items` 里的下标；分隔线也占下标。
- `Checkbox` 与 `Radio` 都优先于 `Submenu`：这样的行是选择，不是父节点。
- 复选行与单选行的状态都由调用方持有，基座不翻转也不选中；在 `onPick` 或 `Action` 里改状态。
- 只要有一行带标记（复选或单选），其余行都留出标记的宽度，标签保持同一条边。
- 子菜单里的行只通过自己的 `Action` 报告，单个下标无法表达路径。
- 子菜单有预测锥：指针朝子菜单移动时，经过的其它行不会立刻切换；离开锥形 300ms 后才切换。
- 空 `items` 画空面板；`onPick` 为 `nil` 时选择行不报告。
- 开合状态由调用方持有；不想持有就用 `MenuButton`。

### MenuButton

- 需要自己持有开合状态，或换一个触发器外观时，用 `Menu` + `StyleButton`。
- 菜单行的字段与行为见上一节。

### ContextMenu

- 开合状态存在 `target` 上，所以目标必须在本帧已经构建；零元素是编程错误。
- 空 `items` 画空面板；子菜单行为与 `Menu` 相同。
