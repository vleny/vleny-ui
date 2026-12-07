---
title: "Tag"
summary: "静态标签，可附圆点、图标与移除按钮。"
entries:
  - "Tag"
order: 2
source: "https://github.com/vleny/vleny-ui/blob/main/ui/tag.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Tag"
---

## 用法

静态标签：一个色调、可选的圆点或图标，以及可选的移除按钮。需要按下状态时用 `Chip`。移除按钮是真正的按钮，保留 Space、Enter 和焦点。

```go title="view.go"
vui.Tag("已发布", vui.TagProps{Variant: vui.TagFilled, Tone: vui.ToneSuccess})
vui.Tag("设计", vui.TagProps{Icon: vui.Icon("star")})
vui.Tag("可移除", vui.TagProps{
	OnRemove:    func() { remove("可移除") },
	RemoveLabel: "移除“可移除”",
})
```

## 签名

```go title="func" sig
func Tag[V ui.StringValue](text V, p TagProps) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Variant | TagVariant | `TagOutlined`（零值）或 `TagFilled`。 |
| Tone | Tone | 状态色；零值 `ToneNeutral`。取值见 [状态与反馈页](/components/feedback/tone/)。 |
| DotColor | style.Color | 文字前的圆点；零颜色不画。 |
| Icon | *ui.SVG | 圆点之后的图标；`nil` 不画。 |
| OnRemove | func() | 移除按钮的回调；只有同时给了 `RemoveLabel` 才画按钮。 |
| RemoveLabel | string | 移除按钮的无障碍名称与 tooltip，例如“移除 红色”；空字符串不画按钮。 |

### TagVariant

| 取值 | 说明 |
| --- | --- |
| TagOutlined | 零值；描边标签，在密集行里读作标签。 |
| TagFilled | 填充标签，状态需要更重的分量时用。 |

## 行为与约束

- 零值是中性描边标签，没有圆点、图标和移除按钮。
- `text` 可以是字符串、函数、信号、memo 或 async，标签文字随值更新。
- 库不提供默认的“移除”字样；两个字段缺一，按钮就不出现。
- 标签高 24，移除按钮是 18 的盒子，刚好放进标签高度。
