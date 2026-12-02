---
title: "NavPane"
summary: "导航侧栏的框架：宽度、内边距与表面。"
kind: "函数"
order: 0
source: "https://github.com/vleny/vleny-ui/blob/main/ui/navpane.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#NavPane"
---
导航侧栏的框架：固定宽度、8 的内边距、2 的组间距、容器表面，以及父布局留给它的全高。`body` 构建分组与条目，`*selected` 是当前选中项的 ID。点击与按键选择、首字母跳转、树角色和行的悬停填充由 MyGo 提供；选中条画在行之上，换选时先跨向新行再收回后缘，选中行的加粗标签也由库画。

## 签名

```go title="func" sig
func NavPane(c *ui.Context, selected *string, p NavPaneProps, body func()) ui.Element
```

## 用法

```go title="view.go"
vui.NavPane(c, &selected, vui.NavPaneProps{
	Label:  "主导航",
	Folded: folded,
}, func() {
	title := "基础"
	if folded {
		title = ""
	}
	vui.NavSection(c, title, nil, func() {
		vui.NavItem(c, "overview", "概览", vui.NavItemProps{
			Icon:     vui.Icon("star"),
			Selected: &selected,
			Folded:   folded,
		})
		vui.NavItem(c, "settings", "设置", vui.NavItemProps{
			Icon:     vui.Icon("settings"),
			Selected: &selected,
			Folded:   folded,
		})
	})
})
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Width | float32 | 侧栏宽度；零或负数取 `SidebarWidth`。折叠时忽略，取 `SidebarRailWidth`。 |
| Label | string | 侧栏树的辅助技术名称；空字符串不命名。 |
| Folded | bool | 把侧栏画成图标轨；各行要通过 `NavItemProps.Folded` 跟随同一标志。 |

- 折叠的侧栏是 56 宽的轨道：每行一个居中图标，标签作为提示和无障碍名称。
- 折叠时不显示分组标题：给 `NavSection` 传空标题，或者不建分组。
- 折叠状态由调用方持有；需要开关时用 `NavFoldButton`，窄窗口用 `NavAutoFolded`。
- `selected` 为空指针是编程错误，会 panic；侧栏总要有一个选择。
