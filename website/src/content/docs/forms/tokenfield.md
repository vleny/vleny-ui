---
title: "TokenField"
summary: "芯片形式的标签集合输入。"
entries:
  - "TokenField"
order: 3
source: "https://github.com/vleny/vleny-ui/blob/main/ui/tokenfield.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#TokenField"
---

## 用法

把 `tokens` 包进一组芯片，例如标签或收件人。芯片、移除按钮、建议、Enter 与逗号添加、空输入时 Backspace 删除最后一个和 combo box 语义由 MyGo 提供；库只让外层字段与 `Input` 对齐表面。`suggestions` 可以是切片，也可以是函数、signal、memo 或 async 列表，建议跟随其变化。

```go title="view.go"
vui.Field(vui.FieldProps{Label: "收件人"}, func() {
	vui.TokenField(recipients, people, vui.TokenFieldProps{
		Placeholder: "输入姓名或地址",
	})
})
```

## 签名

```go title="func" sig
func TokenField[L ui.ListValue[string]](tokens *ui.Signal[[]string], suggestions L, p TokenFieldProps) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| suggestions | L | 输入时给出的候选；已经是令牌的值会被排除。空切片让内部输入退化为普通文本框。 |
| Placeholder | string | 内部输入为空时的提示。 |
| Width | float32 | 字段宽度；零值交给父布局。 |
| Disabled | bool | 禁用芯片、移除按钮、输入和建议。 |
| Label | string | 内部输入的无障碍名称；库不画可见标题。 |

## 行为与约束

- 令牌必须唯一：基座用令牌本身作为芯片的 key，重复值会记日志并在 Inspector 报出。
- 芯片会换行，基座管理间距；给宽度，不要给高度。
- `Placeholder` 通过基座字段传给内部输入。
