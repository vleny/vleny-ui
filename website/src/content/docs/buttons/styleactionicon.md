---
title: "StyleActionIcon"
summary: "把任意按钮元素套上图标按钮的外观。"
kind: "函数"
order: 10
source: "https://github.com/vleny/vleny-ui/blob/main/ui/button.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#StyleActionIcon"
---
把任意按钮元素套上 `ActionIcon` 的外观，用于菜单触发器或基座给的按钮。它不创建元素，只改外观并放入图标。

## 签名

```go title="func" sig
func StyleActionIcon(c *ui.Context, b ui.Element, svg *ui.SVG, p ActionIconProps) ui.Element
```

## 用法

```go title="view.go"
trigger := vui.Menu(c, &menuOpen, items, pick)
vui.StyleActionIcon(c, trigger, vui.Icon("ellipsis"), vui.ActionIconProps{Title: "更多"})
```

- 外形参数和 `ActionIcon` 相同。
- 禁用、焦点和键盘行为仍属于传入元素。
