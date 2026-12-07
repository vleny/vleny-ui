---
title: "Icon"
summary: "内嵌 Lucide 图标：按名取用、列出全集与直接绘制。"
entries:
  - "Icon"
  - "IconNames"
  - "Lucide"
order: 0
source: "https://github.com/vleny/vleny-ui/blob/main/ui/icon.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Icon"
---

| 入口 | 用途 |
| --- | --- |
| [`Icon`](#icon) | 按文件名取一枚内嵌 Lucide 图标。 |
| [`IconNames`](#iconnames) | 按名称排序列出全部图标。 |
| [`Lucide`](#lucide) | 直接画出一枚内嵌图标。 |

## 用法

### Icon

按文件名（不带扩展名）取一个内嵌的 Lucide 图标，返回 `*ui.SVG`，可直接交给接受图标的控件，例如 `TagProps.Icon`、`ChipProps.Icon`。第一次取某个名字时解析并缓存；整套图标内嵌在二进制里，缺失的名字是编程错误，会 panic。

```go title="view.go"
vui.ActionIcon(vui.Icon("settings"), vui.ActionIconProps{Title: "设置"})
vui.Tag("已归档", vui.TagProps{Icon: vui.Icon("archive")})
```

### IconNames

返回全部内嵌图标名，按字母排序，供选择器或搜索框使用。返回的是新副本，改它不会影响图标集合。

```go title="view.go"
for _, name := range vui.IconNames() {
	if !strings.Contains(name, query) {
		continue
	}
	vui.Chip(name, vui.ChipProps{Icon: vui.Icon(name)})
}
```

### Lucide

直接画一个内嵌 Lucide 图标，带颜色和尺寸。它等价于 `ui.Icon(Icon(name)).Style(style.Width(size), style.Height(size), style.TextColor(col))`，适合单独放一个图标而不是交给别的控件。

```go title="view.go"
vui.Lucide("circle-check", vui.IconSize, theme.Of().Success)
vui.Lucide("info", 14, theme.Of().TextSecondary)
```

## 签名

### Icon

```go title="func" sig
func Icon(name string) *ui.SVG
```

### IconNames

```go title="func" sig
func IconNames() []string
```

### Lucide

```go title="func" sig
func Lucide(name string, size float32, col style.Color) ui.Element
```

## 行为与约束

### Icon

- 名字取 Lucide 的文件名，例如 `circle-check`、`chevron-right`、`trash-2`。
- 名字来自代码常量，不是用户输入；做图标选择器时先用 `IconNames` 校验。
- 名字列表在第一次调用时读取目录，不解析任何 SVG；解析按需发生。

### IconNames

- 返回顺序稳定，适合直接做列表或索引。
- 只读名字不解析 SVG，列一整套图标也不会付出解析成本。

### Lucide

- 尺寸单位是 DIP；通常给 `IconSize`（18）或更小的一档。
- 装饰性图标不要让读屏软件读；需要语义时给外层控件命名。
