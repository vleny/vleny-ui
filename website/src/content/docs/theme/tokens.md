---
title: "theme.Tokens"
summary: "库唯一的调色板与几何来源，结构对齐 WinUI 3 / Fluent 2 的 4 / 8 圆角和 4px 网格。"
kind: "类型 · theme"
order: 3
source: "https://github.com/vleny/vleny-ui/blob/main/theme/tokens.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/theme#Tokens"
---
库唯一的调色板与几何来源，结构对齐 WinUI 3 / Fluent 2 的 4 / 8 圆角和 4px 网格。`theme.Compile` 把它转成 MyGo 主题，同时记住映射，供 `theme.Of` 查找。手写一份 `Tokens` 时，没填的编译设置会取默认值。

## 字段分组

| 组 | 字段 | 说明 |
| --- | --- | --- |
| 表面 | `Canvas`、`Surface`、`SurfaceRaised`、`SurfaceOverlay`、`SurfaceInput` | 从画布逐级抬升到浮层；输入填充是半透明的，与控件同一层。 |
| 控件 | `ControlFill`、`ControlFillHover`、`ControlFillPressed`、`ControlStroke`、`ControlStrokeStrong` | 按钮、字段与触发器共用的半透明填充；两端描边组成控件边的单像素渐变。 |
| 填充 | `FillSubtle`、`Fill`、`FillStrong` | 叠在表面上的悬停、按下与选中填充，三档递增。 |
| 边框 | `BorderHairline`、`Border`、`BorderStrong`、`BorderDisabled` | 分隔、控件边缘、悬停或选中边缘三档；禁用单独一档。 |
| 文字 | `TextPrimary`、`TextSecondary`、`TextTertiary`、`TextDescription`、`TextLabel`、`TextPlaceholder`、`TextDisabled` | 从正文到占位逐级下降；说明与标签各占一档，避免混用。 |
| 图标 | `Icon`、`IconHover` | 图标的静止与悬停色。 |
| Accent | `Accent`、`AccentHover`、`AccentActive`、`AccentForeground`、`AccentSubtle`、`AccentBorder` | 状态与主操作：选中、焦点、勾选、链接；primary 按钮也取这组值。 |
| 主操作 | `Primary`、`PrimaryHover`、`PrimaryActive`、`PrimaryForeground` | 与 accent 同值；单独成组，便于只调主操作而不动状态。 |
| 状态 | `Success*`、`Warning*`、`Error*`、`Info*`，另有 `ErrorFill`、`ErrorFillHover`、`ErrorFillActive`、`ErrorOnFill` | 每个状态一组纯色、填充、tint 底与边框；危险确认按钮用 `ErrorFill`。 |
| 几何 | `RadiusXS`、`RadiusSM`、`RadiusMD`、`RadiusLG`、`RadiusXL`、`FontSize`、`FontSizeSM` | 键帽、控件、图标按钮、面板与浮层、停靠窗口的圆角阶梯，以及两档字号。 |
| 编译设置 | `Dark`、`Font`、`FocusRingWidth`、`FocusRingOffset`、`ScrollbarWidth`、`Spacing`、`TooltipDelay` | 零值由 `Compile` 补默认；默认字体是 Segoe UI Variable。 |

- 新增一档颜色前先问是否已有组能表达；需要时按类别逐档加，并想清楚为什么已有各档都表达不了。
- 库的控件只读这里的字段，不写死颜色、字号或圆角。
- 状态色的纯色字段（如 `Success`）用在文字与图标上，`*Subtle` 做背景 tint，两者不可互换。
