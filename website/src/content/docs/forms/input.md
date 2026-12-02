---
title: "Input"
summary: "单行文本输入，支持只读与无效态。"
kind: "函数"
order: 1
source: "https://github.com/vleny/vleny-ui/blob/main/ui/input.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Input"
---
单行文本输入，编辑 `*value`。编辑、输入法、撤销、选择和悬停 / 焦点 / 无效描边由 MyGo 提供；库设置盒子、表面和占位文字色。焦点环是 MyGo 主题的两 DIP 信息色。

## 签名

```go title="func" sig
func Input(c *ui.Context, value *string, p InputProps) ui.Element
```

## 用法

```go title="view.go"
vui.Field(c, vui.FieldProps{Label: "名称"}, func() {
	vui.Input(c, &name, vui.InputProps{Placeholder: "输入名称"})
})
vui.Input(c, &id, vui.InputProps{ReadOnly: true})
vui.Input(c, &email, vui.InputProps{Invalid: true})
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Placeholder | string | 值为空时的占位文字；空字符串不画。 |
| ReadOnly | bool | 可选择、可复制，但不能编辑。 |
| Invalid | bool | 描边用错误色，并向辅助技术报告值无效。 |

- 零值是“可编辑、有效、无占位”的输入。
- 和 `Field` 一起用时，`Label` 会命名控件。
- `value` 为空指针是编程错误，会 panic。
