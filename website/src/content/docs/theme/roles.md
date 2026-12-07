---
title: "Roles"
summary: "组件读取的包级颜色角色：原生角色取 s.Palette，组件角色是 s.LightDark 对。"
entries:
  - "theme.Canvas"
  - "theme.Surface"
  - "theme.SurfaceRaised"
  - "theme.ControlFill"
  - "theme.ControlStroke"
  - "theme.TextPrimary"
  - "theme.TextSecondary"
  - "theme.TextTertiary"
  - "theme.Border"
  - "theme.Accent"
  - "theme.Success"
  - "theme.Warning"
  - "theme.Error"
  - "theme.Info"
  - "theme.Icon"
  - "theme.Layer"
order: 3
source: "https://github.com/vleny/vleny-ui/blob/main/theme/roles.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/theme#Surface"
---

| 层级 | 代表角色 | 解析方式 |
| --- | --- | --- |
| 原生角色 | `Canvas`、`ControlFill`、`ControlStroke`、`TextPrimary`、`TextSecondary`、`Accent`、`Error`、`Warning`、`Success`、`Info` | `s.Palette` token；跟随窗口或 `Themed` 子树的主题，在绘制时解析。 |
| 组件角色 | `Surface`、`SurfaceRaised`、`Fill`、`Border`、`TextTertiary`、`Icon`、`SurfaceRaisedHover` | `s.LightDark` 对；按窗口的亮 / 暗外观在绘制时解析，不需要绑定。 |
| 动态出口 | 自定义调色板才需要的角色 | `theme.Dynamic` 按主题重建一个属性；或 `theme.OfTheme` 做颜色计算。 |

## 用法

组件样式直接读包级角色。它们是 `style.Color`，可以直接交给 `s.Background`、`s.TextColor`、`s.BorderColor` 或本库接收 `style.Color` 的参数。

```go title="view.go"
ui.Box().Style(
	s.Background(theme.SurfaceRaised),
	s.BorderColor(theme.Border),
	s.Radius(theme.RadiusLG),
)
ui.Text("已同步").Style(s.TextColor(theme.TextPrimary))
vui.Icon("circle-check").Style(s.TextColor(theme.Success))
```

原生角色与组件角色可以混用：`TextPrimary` 跟窗口的 `Palette.Text` 走，`SurfaceRaised` 跟库的亮 / 暗阶梯走，两者在同一次绘制里取同一外观。

## 签名

```go title="var" sig
var Canvas = s.Palette.Background
var ControlFill = s.Palette.Surface
var ControlStroke = s.Palette.Border
var TextPrimary = s.Palette.Text
var Accent = s.Palette.Accent
var Error = s.Palette.Danger
var Success = s.Palette.Success

var Surface style.Color // s.LightDark(light.Surface, dark.Surface)
var SurfaceRaised style.Color
var Border style.Color
var TextTertiary style.Color
var Icon style.Color

func Layer(base, top style.Color) style.Color
```

## 参数

### theme.Layer

| 字段 | 说明 |
| --- | --- |
| `base` | 底层颜色，通常是表面或控件填充。 |
| `top` | 叠加层；按它的 alpha 把 `base` 混向它的色相。 |

`Layer` 用来复现半透明填充叠在表面上的结果，例如卡片悬停与按下两档。

## 行为与约束

- 原生角色是 `s.Palette` token：窗口主题是谁，它们就画谁。`Themed` 子树换成另一套主题时，子树里的原生角色跟着换。
- 组件角色是 `s.LightDark` 对，按外观而不是按主题指针选择；两个 `LightDark` 对可以接受 `Palette` token 作为一侧，因此 accent 派生色会跟随自定义 accent。
- 原生角色（`s.Palette`）跟随窗口主题，自定义调色板的字段会到达它们。`s.LightDark` 组件角色只取随库的两套调色板，不跟随非 accent 的自定义字段；accent 派生角色例外，因为它们引用 `Palette.Accent`。需要让自定义的非 accent 组件角色参与绘制时，用 `theme.OfTheme` / `theme.OfPainter` 或 `theme.Dynamic`，不要读静态角色。
- 角色在绘制时解析，明暗切换或 `theme.Apply` 后同一份静态样式直接重画，不需要重建外壳，也不需要 `theme.Dynamic`。
- 需要按自定义调色板计算颜色、读取令牌字段或写 `Draw` 时用 `theme.OfTheme` / `theme.OfPainter`；只是设置样式时不要取快照。
- 未编译主题按外观回落：原生角色仍从该主题读出，组件角色取同外观的库调色板；没有主题时取暗色。回落不会 panic。
- 新增角色先确认现有角色能否表达；必须新增时，原生含义放 `s.Palette` 映射，库自己的阶梯放 `theme.Dark()` / `theme.Light()` 再制成 `s.LightDark` 对，并在角色变量旁写用途。
