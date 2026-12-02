---
title: "Skeleton"
summary: "内容到达前的占位条与多行占位段落。"
entries:
  - "Skeleton"
  - "SkeletonText"
order: 4
source: "https://github.com/vleny/vleny-ui/blob/main/ui/skeleton.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Skeleton"
---

| 入口 | 用途 |
| --- | --- |
| [`Skeleton`](#skeleton) | 内容到达前的占位条。 |
| [`SkeletonText`](#skeletontext) | 多行占位文本。 |

## 用法

### Skeleton

内容到达前的占位条：三级填充、小圆角。宽或高为零 / 负数时什么都不画。它是静态填充，不做脉动动画。

```go title="view.go"
vui.Skeleton(c, 240, 16)
vui.Skeleton(c, 160, 16)
```

### SkeletonText

多行占位段落：每行与父布局同宽、高 `SkeletonTextLineHeight`，行间 `SkeletonTextGap`。行数为零或负数时什么都不画。条与间距之和等于正文行高。

```go title="view.go"
vui.SkeletonText(c, 3)
```

## 签名

### Skeleton

```go title="func" sig
func Skeleton(c *ui.Context, w, h float32) ui.Element
```

### SkeletonText

```go title="func" sig
func SkeletonText(c *ui.Context, lines int) ui.Element
```
