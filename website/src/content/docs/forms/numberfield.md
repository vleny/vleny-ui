---
title: "NumberField"
summary: "带加减按钮的数值输入。"
kind: "函数"
order: 5
source: "https://github.com/vleny/vleny-ui/blob/main/ui/numberfield.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#NumberField"
---
在 `[lo, hi]` 内编辑 `*value`，按 `step` 步进：一个文本输入后接减、加两个按钮。输入的数字一旦落在范围内就生效，Up / Down 与按钮同样步进。输入、按钮、按键与范围语义由 MyGo 提供；库把行对齐到控件高度并命名。

## 签名

```go title="func" sig
func NumberField(c *ui.Context, value *float64, lo, hi, step float64, p NumberFieldProps) ui.Element
```

## 用法

```go title="view.go"
vui.NumberField(c, &count, 1, 99, 1, vui.NumberFieldProps{
	Label: "数量",
	Width: 140,
})
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Label | string | 输入的无障碍名称；空字符串时基座用显示的数字命名。 |
| Width | float32 | 整行宽度（输入与步进按钮）；零值用基座内容宽。 |
| Disabled | bool | 禁止输入、方向键和按钮。 |

- 基座的输入和按钮读取库编译好的主题，所以表面、描边和文字色已经一致；库不再包第二层盒子。
- `value` 为空指针是编程错误，会 panic。
- 输入超出范围的数字不会被接受；按钮在边界处停住。
