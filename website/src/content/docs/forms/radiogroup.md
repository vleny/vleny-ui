---
title: "RadioGroup"
summary: "互斥单选组，整组一个 Tab 停靠点。"
entries:
  - "RadioGroup"
order: 18
source: "https://github.com/vleny/vleny-ui/blob/main/ui/radio.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#RadioGroup"
---

互斥的一组选项。整组是一个 Tab 停靠点：方向键、Home / End 在选项之间移动（跳过禁用项），Space 选择当前焦点项。选中值不在选项中时该组没有选择。

## 用法

```go title="view.go"
size := "m"
vui.RadioGroup(c, &size, []vui.RadioOption[string]{
	{Value: "s", Label: "小"},
	{Value: "m", Label: "中"},
	{Value: "l", Label: "大"},
}, vui.RadioGroupProps{Label: "尺寸", Horizontal: true})
```

## 签名

```go title="func" sig
func RadioGroup[T comparable](c *ui.Context, selected *T, options []RadioOption[T], p RadioGroupProps) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Label | string | 只用于无障碍命名，不绘制。 |
| Horizontal | bool | 横向排列；零值纵向。 |
| options[].Value | T | 写进 `selected` 的值。 |
| options[].Label | string | 可见文字与无障碍名称。 |
| options[].Disabled | bool | 禁用该选项。 |

## 行为与约束

- 选项非空而 `selected` 为空指针时会 panic；选项为空时画空组。
- 环面与复选格共用同一套指针分档；选中项的内点按 WinUI 的步进缩放：静止 6 → 悬停 7 → 按下 5，居中缩放。
