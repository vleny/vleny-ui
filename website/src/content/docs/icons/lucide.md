---
title: "Lucide"
summary: "直接画出一枚内嵌图标。"
kind: "函数"
order: 2
source: "https://github.com/vleny/vleny-ui/blob/main/ui/icon.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Lucide"
---
直接画一个内嵌 Lucide 图标，带颜色和尺寸。它等价于 `ui.Icon(c, Icon(name)).Size(size, size).TextColor(col)`，适合单独放一个图标而不是交给别的控件。

## 签名

```go title="func" sig
func Lucide(c *ui.Context, name string, size float32, col ui.Color) ui.Element
```

## 用法

```go title="view.go"
vui.Lucide(c, "circle-check", vui.IconSize, theme.Of(c).Success)
vui.Lucide(c, "info", 14, theme.Of(c).TextSecondary)
```

- 尺寸单位是 DIP；通常给 `IconSize`（18）或更小的一档。
- 装饰性图标不要让读屏软件读；需要语义时给外层控件命名。
