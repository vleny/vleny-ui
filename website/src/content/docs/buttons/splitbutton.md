---
title: "SplitButton"
summary: "主动作与一组相关菜单并排。"
entries:
  - "SplitButton"
order: 3
source: "https://github.com/vleny/vleny-ui/blob/main/ui/splitbutton.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#SplitButton"
---

## 用法

主动作和一组相关动作并排：前段执行 `OnClick`，箭头打开 `Items`。菜单行沿用 `MenuItemProps`，菜单面板与库的其他浮层是同一块表面。

```go title="view.go"
vui.SplitButton("保存", vui.SplitButtonProps{
	Primary: true,
	Items: []vui.MenuItemProps{
		{Label: "另存为…", Icon: vui.Icon("save"), Shortcut: "Ctrl S"},
		{Label: "导出副本"},
	},
	OnClick:   func() { save() },
	OnPick:    func(i int) { saveAs(i) },
	MoreLabel: "更多保存方式",
})
```

## 签名

```go title="func" sig
func SplitButton(label string, p SplitButtonProps) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Primary | bool | 前段用主操作填充色。 |
| Items | []MenuItemProps | 箭头里的行；空列表让箭头没有菜单。 |
| OnPick | func(i int) | 收到所选行在 `Items` 里的下标；带 `Action` 的行改用动作自己报告。 |
| OnClick | func() | 前段被点击时调用。 |
| Disabled | bool | 同时禁用两段和菜单。 |
| MoreLabel | string | 箭头的无障碍名称；为空时用基座的本地化词。 |

## 行为与约束

> **已知限制：**箭头菜单的行是 MyGo 自己画的，因为基座在它的窗口内菜单里建行，没有暴露替换的把手。行读取库编译好的主题，颜色和字体一致；面板由库接管，与其他浮层同一块表面。和 `DateField` 的日历是同一类限制。

- 零值是默认表面、无菜单的分割按钮。
- `MenuItemProps.Icon` 与 `Menu` 走同一条路径：普通、复选、单选与子菜单行都由 MyGo 的菜单图标绘制；每枚 SVG 只栅格化一次，菜单重开时复用缓存。
- 菜单行动作优先于 `OnPick`：行里设了 `Action` 就不会再走下标回调。
- 菜单行的完整字段见 [Menu](/components/overlay/menu/)，`Checkbox` 与 `Radio` 行同样可用。
