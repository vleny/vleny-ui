---
title: "Input"
summary: "单行与多行文本输入，支持只读与无效态。"
entries:
  - "Input"
  - "TextArea"
order: 1
source: "https://github.com/vleny/vleny-ui/blob/main/ui/input.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Input"
---

| 入口 | 用途 |
| --- | --- |
| [`Input`](#input) | 单行文本输入，支持只读与无效态。 |
| [`TextArea`](#textarea) | 多行文本输入。 |

## 用法

### Input

单行文本输入，编辑 `value`。编辑、输入法、撤销与选择由 MyGo 提供；库设置盒子、表面和占位文字色。表面在悬停时提一档，与 WinUI 文本字段的 PointerOver 填充一致。`Password: true` 遮蔽输入内容。MyGo 不给文本输入画焦点环，焦点提示是聚焦时换成的 accent 底边。

```go title="view.go"
vui.Field(vui.FieldProps{Label: "名称"}, func() {
	vui.Input(name, vui.InputProps{Placeholder: "输入名称"})
})
vui.Input(id, vui.InputProps{ReadOnly: true})
vui.Input(email, vui.InputProps{Invalid: true})
vui.Input(secret, vui.InputProps{Password: true})
```

### TextArea

多行文本输入。编辑、滚动、输入法与撤销由 MyGo 提供；库设置盒子与表面，表面与单行输入一样在悬停时提一档。最小高度 80，文字从比单行控件低一步的位置开始。

```go title="view.go"
vui.Field(vui.FieldProps{Label: "简介"}, func() {
	vui.TextArea(bio, vui.TextAreaProps{Placeholder: "写一段介绍"})
})
```

## 签名

### Input

```go title="func" sig
func Input(value *ui.Signal[string], p InputProps) *ui.TextInputElement
```

### TextArea

```go title="func" sig
func TextArea(value *ui.Signal[string], p TextAreaProps) *ui.TextAreaElement

type TextAreaProps = InputProps
```

## 参数

### Input

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Placeholder | string | 值为空时的占位文字；空字符串不画。 |
| ReadOnly | bool | 可选择、可复制，但不能编辑。 |
| Invalid | bool | 描边用错误色，并向辅助技术报告值无效。 |
| Password | bool | 输入内容被遮蔽；MyGo 只在单行输入里遮蔽文字，所以对 `TextArea` 无效。 |

## 行为与约束

### Input

- 零值是“可编辑、有效、无占位”的输入。
- 返回 `*ui.TextInputElement`，可以继续调用 MyGo 的编辑方法；底层根元素在 `.Element`。
- 和 `Field` 一起用时，`Label` 会命名控件。
- `value` 为 nil 信号是编程错误，会 panic。
- `Password` 让输入内容显示为遮蔽字符；MyGo 只在单行输入里遮蔽文字，所以 `TextArea` 接受同一字段但忽略它。

### TextArea

- `TextAreaProps` 就是 `InputProps`，占位、只读和无效标记的含义相同。
- 返回 `*ui.TextAreaElement`，可以继续调用 MyGo 的编辑方法；底层根元素在 `.Element`。
- 高度随内容增长；如果需要固定高度，在外层限制。
