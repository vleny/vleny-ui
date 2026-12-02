---
title: "Field"
summary: "标签、控件、说明与错误行的组合。"
entries:
  - "Field"
order: 0
source: "https://github.com/vleny/vleny-ui/blob/main/ui/field.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Field"
---

把控件包进字段：上方标签，下方说明与错误行。标签的激活、两行文字的字号和控件的无效态由 MyGo 提供，库补颜色。字段颜色会向下级联到 `body` 里没有自己设色的文字。

## 用法

```go title="view.go"
vui.Field(c, vui.FieldProps{
	Label:       "邮箱",
	Description: "用于接收通知",
	Error:       emailError,
}, func() {
	vui.Input(c, &email, vui.InputProps{Placeholder: "name@example.com"})
})
```

## 签名

```go title="func" sig
func Field(c *ui.Context, p FieldProps, body func()) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Label | string | 控件上方的标题，同时是无障碍名称；空字符串不画标题。 |
| Description | string | 控件下方的提示行；空字符串不画。 |
| Error | string | 控件下方的错误行，并让控件进入无效态；空字符串不改变控件。 |

## 行为与约束

- 零值是“控件没有标题也没有辅助行”的字段。
- 级联只到调用方的纯文字；每个库控件自己设置表面和文字色。
- `body` 为 `nil` 时按空函数处理。
