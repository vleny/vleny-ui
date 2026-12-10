---
title: "CommandBar"
summary: "命令带：图标与标签、切换、菜单与尾部 secondary 溢出。"
entries:
  - "CommandBar"
  - "CommandBarProps"
  - "CommandBarItem"
  - "CommandLabelPosition"
order: 2
source: "https://github.com/vleny/vleny-ui/blob/main/ui/commandbar.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#CommandBar"
---

| 入口 | 用途 |
| --- | --- |
| [`CommandBar`](#commandbar) | 一条命令带，建在 `Toolbar` 的基座上。 |
| [`CommandBarItem`](#commandbaritem) | 一个 primary 命令：图标、标签、切换或菜单。 |
| [`CommandLabelPosition`](#commandlabelposition) | 标签放在图标右侧、藏起，或放到图标下方。 |

## 用法

### CommandBar

primary 命令靠右排，放不下的从尾部进入基座溢出；secondary 命令只出现在尾部的 `…` 菜单里。键盘、焦点、toolbar 角色与响应式溢出仍归 `Toolbar` 的基座，`CommandBar` 只固定命令的外观与分组。

```go title="view.go"
pin := ui.NewSignal(true)
vui.CommandBar(vui.CommandBarProps{
	Label: "文档操作",
	Primary: []vui.CommandBarItem{
		{Label: "保存", Icon: vui.Icon("save"), Action: save},
		{Label: "撤销", Icon: vui.Icon("rotate-ccw"), Disabled: true,
			DisabledTip: "没有可撤销的动作"},
		{Separator: true},
		{Label: "固定", Icon: vui.Icon("bookmark"), On: pin, Action: syncPin},
		{Label: "布局", Icon: vui.Icon("layout-grid"), Menu: []vui.MenuItemProps{
			{Label: "网格", Action: useGrid},
			{Label: "列表", Action: useList},
		}},
	},
	Secondary: []vui.MenuItemProps{
		{Label: "设置", Icon: vui.Icon("settings"), Action: openSettings},
		{Label: "关于", Icon: vui.Icon("info")},
	},
	MoreLabel: "更多命令",
})
```

### 标签位置

默认标签在图标右侧，关闭态也看得见。`CommandLabelCollapsed` 只留图标，`Label` 同时作为无障碍名与提示；没有图标的命令无处可藏，仍显示标签。`CommandLabelBottom` 把标签放到图标下方，命令长到 36 高，横条仍在 44 内。

```go title="view.go"
vui.CommandBar(vui.CommandBarProps{
	Label:         "紧凑命令",
	LabelPosition: vui.CommandLabelCollapsed,
	Primary: []vui.CommandBarItem{
		{Label: "保存", Icon: vui.Icon("save"), Action: save},
	},
})
```

## 签名

```go title="func" sig
func CommandBar(p CommandBarProps) ui.Element
```

## 参数

### CommandBarProps

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Label | string | 命令带的无障碍名称；空字符串不命名。 |
| LabelPosition | CommandLabelPosition | primary 标签的位置；零值为 `CommandLabelRight`。 |
| Primary | []CommandBarItem | 栏内命令，按重要程度排列；尾部命令先进入溢出。 |
| Secondary | []MenuItemProps | 只出现在 `…` 菜单里的行，沿用 `Menu` 的图标、快捷键、复选、子菜单与危险色。 |
| MoreLabel | string | `…` 触发器的无障碍名与提示；`Secondary` 非空时必须给出。 |

### CommandBarItem

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Label | string | 可见标签，也是无障碍名；标签藏起时仍然必填。 |
| Icon | *ui.SVG | 命令前的图标；`nil` 画纯文字命令，标签始终可见。 |
| Title | string | 提示文字；标签藏起且 `Title` 为空时用 `Label`。 |
| Disabled | bool | 跳过按键与指针。 |
| DisabledTip | string | 禁用原因，由 `DisabledTip` 包一层提供。 |
| Danger | bool | 图标与标签用错误色。 |
| On | *ui.Signal[bool] | 非空时是切换命令，基座翻转信号，`Action` 在变化后运行。 |
| Action | func() | 点击或切换后运行；有 `Menu` 时忽略。 |
| Menu | []MenuItemProps | 非空时变成菜单触发器；行通过自己的 `Action` 报告。 |
| Separator | bool | 画一条分组竖线，忽略其余字段。 |

### CommandLabelPosition

| 值 | 说明 |
| --- | --- |
| `CommandLabelRight` | 图标后接标签，32 高；默认。 |
| `CommandLabelCollapsed` | 只画图标；`Label` 作无障碍名与提示。 |
| `CommandLabelBottom` | 图标上、标签下，命令 36 高，横条仍为 44。 |

## 行为与约束

- 建在 `Toolbar` 上：整条带是一个 Tab 停靠点，左右与 Home/End 在命令间移动，读屏看到一个 toolbar。
- primary 命令靠右；`CommandBarItem.Separator` 用 `ColumnRule` 分组，分组的语义只在栏内，进入溢出后不再保留分隔。
- secondary 命令只在 `…` 里。窄窗口下 MyGo 会先把 `…` 收进自己的 `»` 菜单，选择那一行会在 `»` 下方打开 secondary 菜单；合并成一个菜单需要基座提供溢出钩子。
- `Menu` 优先于 `On`，`On` 优先于普通动作。菜单行没有 `onPick`，需要回调的行自己给 `Action`。
- 不提供开合态、`Content` 槽、`Minimal` 与 `Hidden` 显示模式；标签在静止态就显示。
- 与 `Toolbar` 的分工：命令同构、需要标签位置与 secondary 时用 `CommandBar`；需要搜索框、筛选器或任意控件时用 `Toolbar`。
