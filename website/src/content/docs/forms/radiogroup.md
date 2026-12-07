---
title: "RadioGroup"
summary: "互斥单选组，整组一个 Tab 停靠点。"
entries:
  - "RadioGroup"
order: 18
source: "https://github.com/vleny/vleny-ui/blob/main/ui/radio.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#RadioGroup"
---

## 用法

互斥的一组选项。整组是一个 Tab 停靠点：方向键、Home / End 在选项之间移动（跳过禁用项），Space 选择当前焦点项。选中值不在选项中时该组没有选择。

```go title="view.go"
size := ui.NewSignal("m")
vui.RadioGroup(size, []vui.RadioOption[string]{
	{Value: "s", Label: "小"},
	{Value: "m", Label: "中"},
	{Value: "l", Label: "大"},
}, vui.RadioGroupProps{Label: "尺寸", Horizontal: true})
```

表单与设置页常用行式选项：`Row` 让整行可点，选中行铺强调淡色、悬停行铺中性淡色，说明文字放在标签下方。

```go title="view.go"
sync := ui.NewSignal("daily")
vui.RadioGroup(sync, []vui.RadioOption[string]{
	{Value: "daily", Label: "每天", Description: "每天早上同步一次。"},
	{Value: "weekly", Label: "每周", Description: "每周一同步，节省带宽。"},
}, vui.RadioGroupProps{Label: "同步频率", Row: true})
```

## 签名

```go title="func" sig
func RadioGroup[T comparable](selected *ui.Signal[T], options []RadioOption[T], p RadioGroupProps) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Label | string | 只用于无障碍命名，不绘制。 |
| Horizontal | bool | 横向排列；零值纵向。`Row` 为真时不生效，组保持纵向。 |
| Row | bool | 行式选项：整行可点，行内有内边距，选中行铺强调淡色、悬停行铺中性淡色，焦点环包住整行。零值仍是普通单选。 |
| RowHeight | float32 | 行式选项的最小行高，便于与同一面板里的其他行对齐；零或负数取 `InlineHeight`。带说明的行会超过这个高度。 |
| options[].Value | T | 写进 `selected` 的值。 |
| options[].Label | string | 可见文字与无障碍名称。 |
| options[].Description | string | 标签下方的说明，用小号次级文字；空字符串不画。有说明时行的无障碍名称仍只是标签。 |
| options[].Disabled | bool | 禁用该选项。行式下禁用行保留选中底色，但不响应悬停。 |

## 行为与约束

- 选项非空而 `selected` 为 nil 时会 panic；选项为空时画空组。
- 环面与复选格共用同一套指针分档；选中项的内点按 WinUI 的步进缩放：静止 6 → 悬停 7 → 按下 5，居中缩放。
- 行式与普通单选共用同一组键盘与无障碍行为：整组仍是一个 Tab 停靠点，方向键、Home / End 与 Space 不变，无障碍角色仍是单选组。
- 行式下行的填充铺到行的边缘，所以行距比普通单选更紧；焦点环由基座画在整行上，不再由圆点承担。
