---
title: "Select"
summary: "下拉选择，触发器与输入同高。"
entries:
  - "Select"
order: 13
source: "https://github.com/vleny/vleny-ui/blob/main/ui/select.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Select"
---

## 用法

在 `options` 里选择 `selected`；触发器显示匹配选项的标签，没有匹配时显示占位文字。触发器焦点、方向键、Home / End、Enter / Space、Escape、点击外部和 popup button 角色由 MyGo 提供；库提供触发器盒子与弹出层表面。`options` 可以是切片，也可以是函数、signal、memo 或 async 列表，弹出层跟随其变化。

```go title="view.go"
choice := ui.NewSignal("a")
vui.Select(choice, []vui.SelectOption[string]{
	{Value: "a", Label: "甲"},
	{Value: "b", Label: "乙"},
	{Value: "c", Label: "丙", Disabled: true},
}, vui.SelectProps{Placeholder: "选择一项", Width: 200})
```

## 签名

```go title="func" sig
func Select[T comparable, L ui.ListValue[SelectOption[T]]](selected *ui.Signal[T], options L, p SelectProps) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Placeholder | string | 没有选中任何选项值时的触发器文字；空字符串画空触发器。 |
| Disabled | bool | 禁用触发器、按键和弹出层。 |
| Width | float32 | 触发器宽度；零值不限制，跟随父布局。 |
| options[].Value | T | 写进 `selected` 的值。 |
| options[].Label | string | 触发器与选项行显示的文字，也是无障碍名称。 |
| options[].Disabled | bool | 跳过按键与指针。 |

## 行为与约束

- `selected` 为 nil 信号是编程错误，会 panic。
- 选项为空时画一个空弹出层。
- 触发器与输入框同高（32），所以表单里能对齐。
- 弹出层与触发器留 4 DIP 的间距，避免两条描边粘连成一条粗线；窗口下方空间不足且上方更宽裕时向上翻转，同样保留间距。
- 弹出层与窗口边缘留 8 DIP，高度按可用空间收缩，长列表在内部滚动，不会被窗口边缘裁切。
- 打开时长列表滚动到选中项，让当前选择停在靠近触发器的位置。
- 选中项在行首画一条 accent 竖条；每行都保留这一列，标签不会因选中而错位。
- 选项高度超过 504 时弹出层内部滚动，长列表不会画出窗口。
- 切片选项超过 50 项时启用虚拟滚动，只构建可视区域内的行；打开时定位并滚动到选中项。值有重复的长列表仍构建全部行，以在无障碍状态中只标记第一项。
