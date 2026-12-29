---
title: "NumberField"
summary: "数值输入，以及单独的一对增减箭头。"
entries:
  - "NumberField"
  - "Stepper"
order: 4
source: "https://github.com/vleny/vleny-ui/blob/main/ui/numberfield.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#NumberField"
---

| 入口 | 用途 |
| --- | --- |
| [`NumberField`](#numberfield) | 带加减按钮的数值输入。 |
| [`Stepper`](#stepper) | 一对增减箭头。 |

## 用法

### NumberField

在 `[lo, hi]` 内编辑 `value`，按 `step` 步进：一个文本输入后接减、加两个按钮。输入的数字一旦落在范围内就生效，Up / Down 与按钮同样步进。输入、按钮、按键与范围语义由 MyGo 提供；库把行对齐到控件高度并命名。

```go title="view.go"
vui.NumberField(count, 1, 99, 1, vui.NumberFieldProps{
	Label: "数量",
	Width: 140,
})
```

### Stepper

一对增减箭头，按 `step` 在 `[lo, hi]` 内改变 `value`，用在数值字段旁边。点击走一步，按住持续步进，聚焦时 Up / Down 也步进。

```go title="view.go"
vui.Stepper(zoom, 50, 400, 10, vui.StepperProps{
	Label: "缩放",
	Width: 96,
})
```

## 签名

### NumberField

```go title="func" sig
func NumberField(value *ui.Signal[float64], lo, hi, step float64, p NumberFieldProps) *ui.NumberInputElement
```

### Stepper

```go title="func" sig
func Stepper(value *ui.Signal[float64], lo, hi, step float64, p StepperProps) ui.Element
```

## 参数

### NumberField

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Label | string | 输入的无障碍名称；空字符串时基座用显示的数字命名。 |
| Width | float32 | 整行宽度（输入与步进按钮）；零值用基座内容宽。 |
| Disabled | bool | 禁止输入、方向键和按钮。 |
| KeepPrecision | bool | 输入按解析出的 `float64` 保留，不四舍五入到 `step` 的小数位；按钮与方向键仍按 `step` 步进，显示至少补足 `step` 的小数位。 |

### Stepper

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Label | string | 无障碍名称；空字符串不命名。 |
| Width | float32 | 宽度；零值保留基座的窄列，适合放在字段旁。 |
| Disabled | bool | 禁止箭头和按键。 |

## 行为与约束

### NumberField

- 基座的输入和按钮读取库编译好的主题，所以表面、描边和文字色已经一致；库不再包第二层盒子。
- 返回 `*ui.NumberInputElement`，可以继续调用 MyGo 的 `Label`、`Style`、`Disabled`、`Focus` 等方法，或通过 `Input`、`Decrease`、`Increase` 取到内部的文本输入与两个步进按钮再定制；底层根元素在 `.Element`。
- `value` 为 nil 信号是编程错误，会 panic。
- 输入超出范围的数字不会被接受；按钮在边界处停住。
- `KeepPrecision` 为假时，输入会按 `step` 的小数位取整；为真时保留输入的完整精度，例如 `step` 为 `0.1` 时仍可输入并保留 `0.375`。

### Stepper

- 基座已经用库主题绘制输入表面、描边和圆角。
- `value` 为 nil 信号是编程错误，会 panic。
