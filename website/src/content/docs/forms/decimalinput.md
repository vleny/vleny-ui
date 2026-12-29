---
title: "DecimalInput"
summary: "按指定小数位精确书写、不会四舍五入的十进制输入。"
entries:
  - "DecimalInput"
order: 22
source: "https://github.com/vleny/vleny-ui/blob/main/ui/decimalinput.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#DecimalInput"
---

## 用法

在 `[Lo, Hi]` 内编辑 `value` 的精确十进制输入：一个文本输入，后面跟着减、加两个按钮；Up / Down 与按钮按 `Step` 步进。`value` 始终按 `Step` 的小数位写出，例如 `"1234.50"`，不会四舍五入。

```go title="view.go"
vui.DecimalInput(amount, vui.DecimalInputProps{
	Lo:    "0",
	Step:  "0.01",
	Width: 200,
}).Label("金额")
```

## 签名

```go title="func" sig
func DecimalInput(value *ui.Signal[string], p DecimalInputProps) *ui.NumberInputElement
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Lo, Hi | string | 下限与上限，按 `Step` 的小数位书写；空字符串表示该侧不限。 |
| Step | string | 方向键和按钮的步长，是正小数字符串，如 `"0.01"`；空字符串表示 1。 |
| Width | float32 | 整行宽度（输入与两个按钮）；零值跟随基座的内容宽。 |

## 行为与约束

- `value` 按 `Step` 的小数位写出，如 `"1234.50"`；末尾的零不算多出的小数位。
- 输入的小数位多于 `Step`（末尾零除外）、超出范围或不是数字时，`value` 保持原值，输入被标记为错误，由外层 `Field` 显示消息。
- `Step` 不是正小数，或 `Lo` / `Hi` 的小数位多于 `Step`，是编程错误，会 panic。
- `Step` 为空字符串时按 1 步进。
- `value` 为 nil 信号是编程错误，会 panic。
- 返回 `*ui.NumberInputElement`，可以继续调用 MyGo 的 `Label`、`Style`、`Disabled`、`Focus` 等方法，或通过 `Input`、`Decrease`、`Increase` 取到内部的文本输入与两个步进按钮再定制；底层根元素在 `.Element`。
- 行高对齐到控件高度（32 DIP），`Width` 设置整行宽度；零值用基座内容宽。
