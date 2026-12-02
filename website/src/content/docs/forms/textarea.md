---
title: "TextArea"
summary: "多行文本输入。"
kind: "函数"
order: 2
source: "https://github.com/vleny/vleny-ui/blob/main/ui/textarea.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#TextArea"
---
多行文本输入。编辑、滚动、输入法与撤销由 MyGo 提供；库设置盒子与表面。最小高度 80，文字从比单行控件低一步的位置开始。

## 签名

```go title="func" sig
func TextArea(c *ui.Context, value *string, p TextAreaProps) ui.Element

type TextAreaProps = InputProps
```

## 用法

```go title="view.go"
vui.Field(c, vui.FieldProps{Label: "简介"}, func() {
	vui.TextArea(c, &bio, vui.TextAreaProps{Placeholder: "写一段介绍"})
})
```

- `TextAreaProps` 就是 `InputProps`，占位、只读和无效标记的含义相同。
- 高度随内容增长；如果需要固定高度，在外层限制。
