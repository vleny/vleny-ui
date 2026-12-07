---
title: "Palette"
summary: "两套调色板的值拷贝与品牌色派生。"
entries:
  - "theme.Dark"
  - "theme.Light"
  - "theme.WithAccent"
order: 1
source: "https://github.com/vleny/vleny-ui/blob/main/theme/tokens.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/theme#Dark"
---

| 入口 | 用途 |
| --- | --- |
| [`theme.Dark`](#themedark) | 返回库的暗色调色板值拷贝，可派生变体。 |
| [`theme.Light`](#themelight) | 返回库的亮色调色板值。 |
| [`theme.WithAccent`](#themewithaccent) | 从一种颜色派生整套 accent ramp：hover、pressed、tint、边框与前景。 |

## 用法

### theme.Dark

返回库的暗色调色板值。拿到的是值拷贝，可以在此基础上改字段，再做变体。

```go title="main.go"
t := theme.Dark()
t.Accent = style.RGB(96, 205, 255)
th := theme.Compile(t) // Compile once and keep the result.
```

### theme.Light

返回库的亮色调色板值。它与 `theme.Dark()` 是同一套字段的两种取值，组件代码不需要区分主题。

```go title="main.go"
t := theme.Light()
t.SurfaceRaised = style.RGB(255, 255, 255)
th := theme.Compile(t)
```

### theme.WithAccent

从一种颜色派生整套 accent ramp：`Accent`、`AccentHover`、`AccentActive`、tint、边框与前景，并让 `Primary*` 与 `Info*` 跟着走。需要换品牌色时用它，不要手填十几个字段——漏一个就会出现主按钮和消息条不同色。

```go title="view.go"
t := theme.WithAccent(theme.Dark(), style.RGB(123, 97, 255))
th := theme.Compile(t)
```

## 签名

### theme.Dark

```go title="func" sig
func Dark() Tokens
```

### theme.Light

```go title="func" sig
func Light() Tokens
```

### theme.WithAccent

```go title="func" sig
func WithAccent(t Tokens, c style.Color) Tokens
```

## 行为与约束

### theme.Dark

- 改完用 `theme.Compile` 编译，或直接交给 `theme.Apply`；两条路径都会登记调色板，`theme.Of` / `theme.OfTheme` 才能找到它。
- 自定义字段进入 MyGo 原生控件、`s.Palette` 角色与 `theme.OfTheme` 读取的令牌；`theme/roles.go` 中以 `s.LightDark` 对表示的组件角色由随库的两套调色板在包初始化时生成，不跟随非 accent 的自定义字段。accent 派生角色（`Accent*`、`Primary*`、`Info*` 及其 tint / 边框）会跟随自定义 accent；需要自定义的非 accent 组件角色参与绘制时，用 `theme.OfTheme` / `theme.OfPainter` 读取，而不是静态角色。
- 深色表面之间只差几档灰，控件靠半透明填充和描边浮出；改色时按阶梯整体调整，别只动一个值，并先看 [Roles](/components/theme/roles/) 是否已经给了语义名。

### theme.WithAccent

- hover 与 pressed 沿亮度走：暗色主题变暗，亮色主题变浅，方向与 WinUI 的半透明 accent 一致。
- 前景按 accent 自身的对比度在黑、白之间选，所以浅色品牌色会自动配黑字。
- tint 与边框沿用原调色板的 alpha；传透明色则原样返回，不改动调色板。
