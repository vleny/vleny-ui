---
title: "Toolbar"
summary: "44 高的页面指令带，承载一排控件与溢出菜单。"
entries:
  - "Toolbar"
order: 1
source: "https://github.com/vleny/vleny-ui/blob/main/ui/toolbar.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Toolbar"
---

## 用法

44 高的页面指令带，装一排控件。键盘、焦点、溢出菜单和 toolbar 角色由 MyGo 提供，库提供表面、内边距与分隔线。命令同构、需要图标标签、切换或 secondary 溢出时，用 [`CommandBar`](commandbar)；它建在同一个带上。

```go title="view.go"
vui.Toolbar(c, vui.ToolbarProps{Label: "页面操作"}, func() {
	vui.ActionIcon(c, vui.Icon("plus"), vui.ActionIconProps{
		Title: "新建",
		Size:  vui.Small,
	})
	vui.SecondaryButton(c, "筛选")
})
```

## 签名

```go title="func" sig
func Toolbar(c *ui.Context, p ToolbarProps, body func()) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Label | string | 指令带的无障碍名称；空字符串不命名。 |

## 行为与约束

- 控件保持在 32 高或以下。`ActionIcon` 中号盒子 36 会溢出，传 `Size: Small` 或 `BlockSize: 32`。
- 基座追加的溢出按钮保留基座外观。
- `body` 为 `nil` 时画空带。
