---
title: "ActionIcon"
summary: "只显示一个图标的按钮，三种表面。"
kind: "函数"
order: 9
source: "https://github.com/vleny/vleny-ui/blob/main/ui/button.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#ActionIcon"
---
只显示一枚图标的按钮。默认无边框，悬停才出现填充；三种表面、三档尺寸，也可按字形大小推导盒子。没有可见文字，`Title` 必须给。

## 签名

```go title="func" sig
func ActionIcon(c *ui.Context, svg *ui.SVG, p ActionIconProps) ui.Element
```

## 用法

```go title="view.go"
vui.ActionIcon(c, vui.Icon("settings"), vui.ActionIconProps{Title: "设置"})
vui.ActionIcon(c, vui.Icon("wrench"), vui.ActionIconProps{
	Variant: vui.ActionIconFilled,
	Title:   "工具",
})
vui.ActionIcon(c, vui.Icon("x"), vui.ActionIconProps{Danger: true, Title: "移除"})
vui.ActionIcon(c, vui.Icon("check"), vui.ActionIconProps{Size: vui.Small, Title: "确认"})
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Variant | ActionIconVariant | 表面；零值 `ActionIconBorderless`。 |
| Size | Size | 三档固定盒子；零值 `Middle`。 |
| GlyphSize | float32 | 字形大小；盒子是它的 1.8 倍，圆角是盒子的六分之一。 |
| BlockSize | float32 | 直接指定盒子大小，圆角按 6；优先于 `GlyphSize`。 |
| Active | bool | 保留悬停填充，表示已切换或菜单已打开。 |
| Danger | bool | 字形用错误色。 |
| Title | string | 无障碍名称，同时作为 tooltip；图标按钮必须给。 |

## ActionIconVariant

| 取值 | 说明 |
| --- | --- |
| ActionIconBorderless | 零值；只有悬停或 Active 时出现填充。 |
| ActionIconFilled | 静止就有次级填充。 |
| ActionIconOutlined | 描边表面，靠近常规按钮。 |

- 盒子固定 24 / 36 / 44（Small / Middle / Large）；页头的 32 盒子用 `IconButton`。
- `GlyphSize` 和 `BlockSize` 都为零时按 `Size` 取固定盒子。
- 工具栏里把盒子压到 32 或更小；中号 36 会溢出 44 高的指令带。
