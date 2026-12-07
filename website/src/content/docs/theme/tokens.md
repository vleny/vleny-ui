---
title: "theme.Tokens"
summary: "库唯一的调色板与几何来源，结构对齐 WinUI 3 / Fluent 2 的 4 / 8 圆角和 4px 网格。"
entries:
  - "theme.Tokens"
order: 2
source: "https://github.com/vleny/vleny-ui/blob/main/theme/tokens.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/theme#Tokens"
---

`Tokens` 是一份调色板，`theme.Dark()` / `theme.Light()` 返回它的两套值。`theme.Compile` 把一份 `Tokens` 转成 MyGo 主题，同时记住映射，供 `theme.Of` / `theme.OfTheme` 查找。手写一份时，没填的编译设置会取默认值。组件不直接读 `Tokens` 字段，而是读 [Roles](/components/theme/roles/) 里的包级角色；字号与圆角阶梯在 `theme/scale.go`。

## 参数

### 字段分组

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
| 编译设置 | `Dark`、`Font`、`FocusRingWidth`、`FocusRingOffset`、`ScrollbarWidth`、`Spacing`、`TooltipDelay` | 零值由 `Compile` 补默认；默认字体是 Segoe UI Variable，焦点环默认 2 DIP 宽、偏移 1。 |

## 行为与约束

- 新增一档颜色前先问是否已有组能表达；需要时按类别逐档加，并想清楚为什么已有各档都表达不了。
- `Tokens` 是数值来源；组件读 `theme/roles.go` 的角色，只有自定义调色板与颜色计算才取 `theme.OfTheme` / `OfPainter` 快照。
- 字号与圆角不是 `Tokens` 字段的唯一来源：阶梯常量在 `theme/scale.go`，`Tokens` 只是把当前档位的值带进编译主题。
- 状态色的纯色字段（如 `Success`）用在文字与图标上，`*Subtle` 做背景 tint，两者不可互换。
