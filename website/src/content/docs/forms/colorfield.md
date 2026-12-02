---
title: "ColorField"
summary: "颜色输入，触发器加自绘取色浮层。"
kind: "函数"
order: 13
source: "https://github.com/vleny/vleny-ui/blob/main/ui/colorfield.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#ColorField"
---
通过触发器编辑 `*color`。触发器显示棋盘格上的色块和十六进制值，浮层里是本库自绘的取色器：饱和度 / 明度方块、色相条、可裁剪的透明度条、格式直选与各格式自己的通道输入、接受任意写法的文本框和色板。浮层表面、间距与入场动效与其他浮层一致；定位、Escape 与点外关闭由 MyGo 负责。

## 签名

```go title="func" sig
func ColorField(c *ui.Context, color *ui.Color, p ColorFieldProps) ui.Element
```

## 用法

```go title="view.go"
vui.Field(c, vui.FieldProps{Label: "强调色"}, func() {
	vui.ColorField(c, &accent, vui.ColorFieldProps{
		Label:  "强调色",
		Width:  200,
		Picker: vui.ColorPickerProps{
			Formats: []vui.ColorFormatOption{
				{Format: vui.ColorFormatHex, Label: "HEX"},
				{Format: vui.ColorFormatRGB, Label: "RGB"},
				{Format: vui.ColorFormatHSL, Label: "HSL"},
			},
			Swatches:   presets,
			ShowRecent: true,
			Labels: vui.ColorPickerLabels{
				Area: "饱和度和明度", Hue: "色相", Alpha: "不透明度",
				Value: "颜色值", Format: "颜色格式", Swatches: "预设", Recent: "最近使用",
			},
			OnCommit: func(c ui.Color) { save(c) },
		},
	})
})
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Label | string | 触发器和取色器的无障碍名称；空字符串时触发器用颜色的十六进制值命名。 |
| Width | float32 | 触发器宽度；零值按色块、十六进制和箭头取内容宽。浮层宽度由 `Picker.Width` 决定。 |
| Disabled | bool | 禁止触发器并关闭取色器；`Picker.Disabled` 同样为真。 |
| Picker | [ColorPickerProps](/components/forms/colorpicker/) | 浮层里的取色器配置。其 `Label` 默认取本字段的 `Label`。 |

> **变更：**浮层里的取色器已从 MyGo 的 `ColorPicker` 换成本库自绘的实现，外观会随库令牌与主题变化，不再是 MyGo 的方块、滑块与色板。调用方签名不变；需要旧行为的地方应改用 `ui.ColorPicker`。

- `color` 为空指针是编程错误，会 panic。
- 颜色以 HSVA 维护：饱和度或明度归零时保留色相，再次调高不会跳回红色。
- 取色器在拖拽或编辑结束时调用 `Picker.OnCommit`；浮层关闭时也会提交未完成的编辑。
- 吸管取色本版不提供：MyGo 没有屏幕像素 API，依赖边界也不允许引入第三方包。
