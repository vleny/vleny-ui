---
title: "ColorPicker"
summary: "内嵌取色面板，HSVA 状态与多格式输入。"
entries:
  - "ColorPicker"
order: 12
source: "https://github.com/vleny/vleny-ui/blob/main/ui/colorpicker.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#ColorPicker"
---

## 用法

内嵌的取色面板：饱和度 / 明度方块、色相条、可裁剪的透明度条、格式直选与各格式自己的通道输入，外加一个接受任意写法的文本框，以及可选的预设与最近色板。面板直接读本库令牌与主题，适合设置页、属性面板或任意需要常驻取色的位置。

```go title="view.go"
accent := ui.NewSignal(theme.Of().Accent)
vui.ColorPicker(accent, vui.ColorPickerProps{
	Label:  "强调色",
	Width:  280,
	Formats: []vui.ColorFormatOption{
		{Format: vui.ColorFormatHex, Label: "HEX"},
		{Format: vui.ColorFormatRGB, Label: "RGB"},
		{Format: vui.ColorFormatHSL, Label: "HSL"},
	},
	Swatches:     presets,
	ShowRecent:   true,
	ShowContrast: true,
	Labels: vui.ColorPickerLabels{
		Area: "饱和度和明度", Hue: "色相", Alpha: "不透明度",
		Value: "颜色值", Format: "颜色格式", Swatches: "预设", Recent: "最近使用",
		Channel: func(f vui.ColorFormat, i int) string { return channels[f][i] },
	},
	OnChange: func(c style.Color) { live.Set(c) },
	OnCommit: func(c style.Color) { save(c) },
})
```

## 签名

```go title="func" sig
func ColorPicker(color *ui.Signal[style.Color], p ColorPickerProps) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Label | string | 面板的无障碍名称；空字符串时面板不命名。 |
| Width | float32 | 面板宽度；零值取 `ColorPickerWidth`（264），小于 160 的值会被夹到 160；色板行按实际内宽自动换列。放进 `ColorField` / `ColorWell` 的浮层时，实际宽度还会被浮层自己的宽度范围收窄。 |
| SquareRatio | float32 | 饱和度 / 明度方块的高宽比；零值取 0.6。 |
| HideAlpha | bool | 隐藏透明度条；颜色保留原有 alpha，文本格式仍写出 alpha。 |
| HideSwatches | bool | 隐藏预设与最近色板。 |
| Formats | []ColorFormatOption | 启用的写法与显示顺序；空列表只有 HEX，不画格式行。每项由 `Format` 与调用方提供的 `Label` 组成，第一项是起始格式。点击另一项立即切换。 |
| Swatches | []ColorSwatch | 预设色板；调用方持有列表，增删即在切片中增删。每项有颜色与无障碍名称。 |
| ShowRecent | bool | 在预设下保留最近提交的 8 个颜色，由取色器自己记录；每格以十六进制值作为无障碍名。 |
| ShowContrast | bool | 显示颜色上黑字与白字的对比度提示；该行对无障碍隐藏。 |
| Disabled | bool | 禁止指针、按键与文本字段。 |
| OnChange | func(style.Color) | 每次颜色变化时调用，拖拽的每一帧都会调用；可为 nil。 |
| OnCommit | func(style.Color) | 一次编辑结束时调用；可为 nil。 |
| Adjust | func(style.Color) style.Color | 写入前映射候选颜色，用于吸附调色板或自定义规则；可为 nil。 |
| Labels | ColorPickerLabels | 方块、色相条、透明度条、文本框、格式行与色板组的无障碍名称；空字符串表示不命名。通道框由 `Channel(format, index)` 命名，返回空字符串时用字母本身作名称。 |
| Header / Footer | func() | 在取色器自有内容之上 / 之下绘制调用方内容；可为 nil。 |

## 行为与约束

> **为什么自绘：**MyGo 的 `ColorPicker` 没有换外观或读取 HSVA 的把手，无法跟随本库令牌，也无法在饱和度归零时保留色相。面板的几何、着色与棋盘格全部取自 `ui` 包令牌与 `theme.Tokens`。

- `color` 为 nil 信号是编程错误，会 panic。
- 颜色以 HSVA 维护：饱和度或明度归零时保留色相，再次调高不会跳变。外部改写颜色信号时，面板、触发器与无障碍值随之更新。
- 格式选择只改变文本框与通道框的写法；`ColorField` / `ColorWell` 触发器上的十六进制值不随之改变。
- 吸管取色本版不提供：MyGo 没有屏幕像素 API，依赖边界也不允许引入第三方包。

### 交互

- 在方块或条上按下即跳转，按住拖动持续跟手；释放时提交。
- 方向键步进 1%，`Shift` + 方向键步进 10%，`Home` / `End` 把饱和度或条值跳到两端，`Page Up` / `Page Down` 改变明度 10%。色相条的 0° 与 360° 是同一点，`End` 停在右端不绕回。
- 左右方向键与上下方向键在色相条与透明度条上同样可用。指针落点即所选；右到左窗口里条身、指针落点与滑块一起镜像。
- 格式行一点即选，不必逐个切换：`Formats` 里列出几项就显示几项，少于两项时不画这一行。
- 选中的格式显示自己的通道框：RGB 是红、绿、蓝三个数字，HSL 是色相、饱和度、亮度，最后一个是透明度（隐藏透明度条时没有）。框宽不足一整行时自动换行，不会裁掉数字；超出范围的数字把框标红，不写回颜色，失焦后回到当前值。
- 文本框与通道框联动：改动任一边都会同步另一边，文本框也始终能读入下面这些写法。
- 文本字段接受 `#RGB`、`#RGBA`、`#RRGGBB`、`#RRGGBBAA`（可省略 `#`）、`rgb()` / `rgba()` 与 `hsl()` / `hsla()`，支持逗号、空格和 CSS 斜杠写法，粘贴同样可用。无法解析的文本会标红，不会改动颜色。
- `OnChange` 在每次变化时调用；`OnCommit` 在释放、按键、色板、回车、文本失焦或焦点离开面板时调用一次。
