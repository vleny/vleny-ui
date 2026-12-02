---
title: "Stepper"
summary: "一对增减箭头。"
kind: "函数"
order: 6
source: "https://github.com/vleny/vleny-ui/blob/main/ui/numberfield.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Stepper"
---
一对增减箭头，按 `step` 在 `[lo, hi]` 内改变 `*value`，用在数值字段旁边。点击走一步，按住持续步进，聚焦时 Up / Down 也步进。

## 签名

```go title="func" sig
func Stepper(c *ui.Context, value *float64, lo, hi, step float64, p StepperProps) ui.Element
```

## 用法

```go title="view.go"
vui.Stepper(c, &zoom, 50, 400, 10, vui.StepperProps{
	Label: "缩放",
	Width: 96,
})
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Label | string | 无障碍名称；空字符串不命名。 |
| Width | float32 | 宽度；零值保留基座的窄列，适合放在字段旁。 |
| Disabled | bool | 禁止箭头和按键。 |

- 基座已经用库主题绘制输入表面、描边和圆角。
- `value` 为空指针是编程错误，会 panic。
