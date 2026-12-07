---
title: "Badge"
summary: "小号胶囊文字，标明状态或数量。"
entries:
  - "Badge"
order: 0
source: "https://github.com/vleny/vleny-ui/blob/main/ui/badge.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Badge"
---

## 用法

把文字画成小胶囊：色调填充与文字色、小圆角、12 / 18 字号。文字就是无障碍名称。`Tone` 超出集合时退回中性，不会 panic。

```go title="view.go"
vui.Badge("草稿", vui.BadgeProps{})
vui.Badge("已发布", vui.BadgeProps{Tone: vui.ToneSuccess})
vui.Badge("失败", vui.BadgeProps{Tone: vui.ToneError}).Style(style.AlignSelf(style.Center))
```

## 签名

```go title="func" sig
func Badge[V ui.StringValue](text V, p BadgeProps) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Tone | Tone | 含义色；零值 `ToneNeutral`。 |

## 行为与约束

- 空文字什么都不画；`text` 可以是字符串、函数、信号、memo 或 async，胶囊随值更新。
- 胶囊对齐前缘，所以一列徽标不会被拉长；在居中行的行里，对返回元素调用 `.Style(style.AlignSelf(style.Center))`。
- MyGo 的 Badge 在构建时固定了子文字的字号，包装无法替换；库自己组合胶囊，以采用 12 / 18 的字号阶梯。
