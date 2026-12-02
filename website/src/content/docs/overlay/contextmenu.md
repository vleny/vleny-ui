---
title: "ContextMenu"
summary: "右键菜单，包住任意目标。"
kind: "函数"
order: 6
source: "https://github.com/vleny/vleny-ui/blob/main/ui/contextmenu.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#ContextMenu"
---
给 `target` 一个右键菜单，返回同一个 `target`。次键按下、macOS 的 Control 点击、菜单键或 Shift+F10 都能打开；Escape、点击外部和菜单角色由 MyGo 提供，库提供面板与行外观。

## 签名

```go title="func" sig
func ContextMenu(c *ui.Context, target ui.Element, items []MenuItemProps, onPick func(i int)) ui.Element
```

## 用法

```go title="view.go"
row := ui.Box(c).Focusable().Children(func() {
	ui.Text(c, note.title)
})
vui.ContextMenu(c, row, items, func(i int) { pick(i) })
```

- 开合状态存在 `target` 上，所以目标必须在本帧已经构建；零元素是编程错误。
- 空 `items` 画空面板；子菜单行为与 `Menu` 相同。
