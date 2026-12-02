---
title: "Skeleton"
summary: "内容到达前的占位条。"
kind: "函数"
order: 6
source: "https://github.com/vleny/vleny-ui/blob/main/ui/skeleton.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Skeleton"
---
内容到达前的占位条：三级填充、小圆角。宽或高为零 / 负数时什么都不画。它是静态填充，不做脉动动画。

## 签名

```go title="func" sig
func Skeleton(c *ui.Context, w, h float32) ui.Element
```

## 用法

```go title="view.go"
vui.Skeleton(c, 240, 16)
vui.Skeleton(c, 160, 16)
```
