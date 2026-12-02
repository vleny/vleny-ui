---
title: "ColorWell"
summary: "紧凑色块，点开取色浮层。"
kind: "函数"
order: 15
source: "https://github.com/vleny/vleny-ui/blob/main/ui/colorfield.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#ColorWell"
---
紧凑的取色形态：一个方形色块，点开后在下方的浮层里显示完整取色器。适合工具栏、属性行或色板本身，不占触发器上的文字宽度。色块下垫棋盘格，半透明颜色也能看清。

## 签名

```go title="func" sig
func ColorWell(c *ui.Context, color *ui.Color, p ColorWellProps) ui.Element
```

## 用法

```go title="view.go"
vui.ColorWell(c, &accent, vui.ColorWellProps{
	Label: "强调色",
	Picker: vui.ColorPickerProps{
		ShowRecent: true,
		Labels: vui.ColorPickerLabels{
			Area: "饱和度和明度", Hue: "色相", Alpha: "不透明度", Value: "颜色值",
		},
	},
})
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Label | string | 色块与取色器的无障碍名称；空字符串时色块用颜色的十六进制值命名。 |
| Size | float32 | 色块边长；零值取 `ColorWellSize`（32）。 |
| Disabled | bool | 禁止色块并关闭取色器。 |
| Picker | [ColorPickerProps](/components/forms/colorpicker/) | 浮层里的取色器配置，语义与 `ColorField` 相同。 |

> **语义：**色块对无障碍技术是 color well 而不是普通按钮：值读出十六进制，`Expanded` 表示浮层是否打开，Escape 与点外关闭由 MyGo 的浮层负责。

- `color` 为空指针是编程错误，会 panic。
- 与 `ColorField` 共用同一套取色器与提交语义；区别只在触发器形态。
- 浮层关闭时提交未完成的编辑。
