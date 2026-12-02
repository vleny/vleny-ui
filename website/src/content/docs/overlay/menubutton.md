---
title: "MenuButton"
summary: "自己管理开合的菜单按钮。"
kind: "函数"
order: 5
source: "https://github.com/vleny/vleny-ui/blob/main/ui/menu.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#MenuButton"
---
显示 `label` 的按钮，点击打开 `items` 菜单，并自己管理开合。相当于带样式的 `Menu` 触发器加一个箭头。

## 签名

```go title="func" sig
func MenuButton(c *ui.Context, label string, items []MenuItemProps, onPick func(i int)) ui.Element
```

## 用法

```go title="view.go"
vui.MenuButton(c, "菜单", items, func(i int) { pick(i) })
```

- 需要自己持有开合状态，或换一个触发器外观时，用 `Menu` + `StyleButton`。
- 菜单行的字段与行为见上一节。
