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

- 零值是默认表面、无菜单的分割按钮。
- 箭头菜单与 [Menu](/components/overlay/menu/) 是同一份实现：面板、行距、勾选与单选标记、子菜单和图标都一致，菜单在缩放画布里同样按画布比例绘制。用窗口内菜单而不是系统菜单，是为了让它读本库主题，也便于验证内容；共享表面、分隔线与悬停仍由基座绘制。
- 菜单行动作优先于 `OnPick`：行里设了 `Action` 就不会再走下标回调。
- 菜单行的完整字段见 [Menu](/components/overlay/menu/)，`Checkbox` 与 `Radio` 行同样可用。
