---
title: "DialogSection"
summary: "对话框里的带标题区块。"
kind: "函数"
order: 8
source: "https://github.com/vleny/vleny-ui/blob/main/ui/table.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#DialogSection"
---
给对话框内容分块：标题旁一条横线把它与上一组分开，长对话框因此分成几段。

## 签名

```go title="func" sig
func DialogSection(c *ui.Context, title string, body func())
```

## 用法

```go title="view.go"
vui.Dialog(c, &open, vui.DialogProps{Title: "导出"}, func() {
	vui.DialogSection(c, "范围", func() {
		vui.RadioGroup(c, &scope, scopes, vui.RadioGroupProps{})
	})
	vui.DialogSection(c, "格式", func() {
		vui.Select(c, &format, formats, vui.SelectProps{})
	})
})
```
