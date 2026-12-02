---
title: "ActionIcon"
summary: "只有一枚图标的按钮：三种表面、三档盒子与外观包装。"
entries:
  - "ActionIcon"
  - "StyleActionIcon"
  - "IconButton"
order: 1
source: "https://github.com/vleny/vleny-ui/blob/main/ui/button.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#ActionIcon"
---

| 入口 | 用途 |
| --- | --- |
| [`ActionIcon`](#actionicon) | 只显示一个图标的按钮，三种表面。 |
| [`StyleActionIcon`](#styleactionicon) | 把任意按钮元素套上图标按钮的外观。 |
| [`IconButton`](#iconbutton) | 页头里的 32 盒子图标操作。 |

## 用法

### ActionIcon

只显示一枚图标的按钮。默认无边框，悬停才出现填充；三种表面、三档尺寸，也可按字形大小推导盒子。没有可见文字，`Title` 必须给。

```go title="view.go"
vui.ActionIcon(c, vui.Icon("settings"), vui.ActionIconProps{Title: "设置"})
vui.ActionIcon(c, vui.Icon("wrench"), vui.ActionIconProps{
	Variant: vui.ActionIconFilled,
	Title:   "工具",
})
vui.ActionIcon(c, vui.Icon("x"), vui.ActionIconProps{Danger: true, Title: "移除"})
vui.ActionIcon(c, vui.Icon("check"), vui.ActionIconProps{Size: vui.Small, Title: "确认"})
```

### StyleActionIcon

把任意按钮元素套上 `ActionIcon` 的外观，用于菜单触发器或基座给的按钮。它不创建元素，只改外观并放入图标。

```go title="view.go"
trigger := vui.Menu(c, &menuOpen, items, pick)
vui.StyleActionIcon(c, trigger, vui.Icon("ellipsis"), vui.ActionIconProps{Title: "更多"})
```

### IconButton

页头里的图标操作：32 盒子、16 字形、控件圆角，与页头的 32 高按钮同高。

```go title="view.go"
ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
	vui.IconButton(c, ui.ButtonBase(c), vui.Icon("settings"), vui.ActionIconProps{Title: "设置"})
})
```

## 签名

### ActionIcon

```go title="func" sig
func ActionIcon(c *ui.Context, svg *ui.SVG, p ActionIconProps) ui.Element
```

### StyleActionIcon

```go title="func" sig
func StyleActionIcon(c *ui.Context, b ui.Element, svg *ui.SVG, p ActionIconProps) ui.Element
```

### IconButton

```go title="func" sig
func IconButton(c *ui.Context, b ui.Element, svg *ui.SVG, p ActionIconProps) ui.Element
```

## 参数

### ActionIcon

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Variant | ActionIconVariant | 表面；零值 `ActionIconBorderless`。 |
| Size | Size | 三档固定盒子；零值 `Middle`。 |
| GlyphSize | float32 | 字形大小；盒子是它的 1.8 倍，圆角是盒子的六分之一。 |
| BlockSize | float32 | 直接指定盒子大小，圆角按 6；优先于 `GlyphSize`。 |
| Active | bool | 保留悬停填充，表示已切换或菜单已打开。 |
| Danger | bool | 字形用错误色。 |
| Title | string | 无障碍名称，同时作为 tooltip；图标按钮必须给。 |

#### ActionIconVariant

| 取值 | 说明 |
| --- | --- |
| ActionIconBorderless | 零值；只有悬停或 Active 时出现填充。 |
| ActionIconFilled | 静止就有次级填充。 |
| ActionIconOutlined | 描边表面，靠近常规按钮。 |

## 行为与约束

### ActionIcon

- 盒子固定 24 / 36 / 44（Small / Middle / Large）；页头的 32 盒子用 `IconButton`。
- `GlyphSize` 和 `BlockSize` 都为零时按 `Size` 取固定盒子。
- 工具栏里把盒子压到 32 或更小；中号 36 会溢出 44 高的指令带。

### StyleActionIcon

- 外形参数和 `ActionIcon` 相同。
- 禁用、焦点和键盘行为仍属于传入元素。

### IconButton

- 传入的 `b` 通常是 `ui.ButtonBase(c)`；它提供键盘与焦点。
- `p` 的盒子被固定为 32，其它字段照 `ActionIcon` 生效。
