---
title: "Hint"
summary: "单行次要提示。"
kind: "函数"
order: 3
source: "https://github.com/vleny/vleny-ui/blob/main/ui/widgets.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Hint"
---
一行次要提示：12 / 18、次要色、单行不换行。适合字段下方或工具条尾部。

## 签名

```go title="func" sig
func Hint(c *ui.Context, text string) ui.Element
```

## 用法

```go title="view.go"
vui.Hint(c, "按 Enter 确认，Esc 取消。")
```

- 单行，不会自动换行；需要多行说明时用 `ui.Text` 加 `Wrap` 自行排版。
