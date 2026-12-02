---
title: "EllipsisText"
summary: "单行省略文本，完整值留在提示里。"
kind: "函数"
order: 4
source: "https://github.com/vleny/vleny-ui/blob/main/ui/widgets.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#EllipsisText"
---
一行文字，宽度不足时在中间截断，并把完整值放进 tooltip。宽度为零时不设上限，交给布局决定，适合随行伸缩的字段。

## 签名

```go title="func" sig
func EllipsisText(c *ui.Context, text string, width float32) ui.Element
```

## 用法

```go title="view.go"
vui.EllipsisText(c, f.Path, 320)
vui.EllipsisText(c, f.Path, 0).Grow(1)
```

- 即使没有截断也会挂 tooltip，内容就是原文。
- 中间截断保留开头的盘符和结尾的文件名，比尾部截断更好认。
