---
title: "StyleButton"
summary: "把任意按钮元素套上 Button 的外观。"
kind: "函数"
order: 1
source: "https://github.com/vleny/vleny-ui/blob/main/ui/button.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#StyleButton"
---
把任意按钮元素 `b` 套上 `Button` 的外观。菜单触发器这类自己产生按钮元素、但需要库的表面的场合用它。

## 签名

```go title="func" sig
func StyleButton(c *ui.Context, b ui.Element, label string, p ButtonProps) ui.Element
```

## 用法

```go title="view.go"
// Menu returns only the trigger; it has no surface of its own.
trigger := vui.Menu(c, &menuOpen, items, pick)
vui.StyleButton(c, trigger, "更多操作", vui.ButtonProps{})
```

- 它不创建按钮，只改传入元素的高度、内边距、圆角、字体和随状态变化的颜色。
- 标签只在 `label` 非空时绘制；触发器自己的内容会保留。
- `p` 与 `Button` 相同，见上节的 `ButtonVariant` 与 `Size`。
