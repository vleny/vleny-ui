---
title: "TableCaption"
summary: "表格上方的一行说明。"
kind: "函数"
order: 9
source: "https://github.com/vleny/vleny-ui/blob/main/ui/table.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#TableCaption"
---
给对话框区块里的表格加一行名称。

## 签名

```go title="func" sig
func TableCaption(c *ui.Context, text string)
```

## 用法

```go title="view.go"
vui.DialogSection(c, "失败的文件", func() {
	vui.TableCaption(c, "3 个文件未能复制")
	vui.TableHeader(c, cols)
	// ...
})
```
