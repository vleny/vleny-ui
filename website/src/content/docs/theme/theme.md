---
title: "Theme"
summary: "库编译好的共享主题，以及把令牌编译成主题的入口。"
entries:
  - "Theme"
  - "LightTheme"
  - "theme.Compile"
order: 0
source: "https://github.com/vleny/vleny-ui/blob/main/ui/tokens.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Theme"
---

| 入口 | 用途 |
| --- | --- |
| [`Theme`](#theme) | 返回库编译好的共享主题指针，不得修改。 |
| [`LightTheme`](#lighttheme) | 返回库编译好的共享亮色主题指针。 |
| [`theme.Compile`](#themecompile) | 把令牌转成 MyGo 原生控件绘制时使用的主题，并记住令牌，让 theme.Of 找得到。 |

`Theme` 与 `LightTheme` 在 `ui` 包；`theme.Compile` 在 `theme` 包，源码见 [theme/theme.go](https://github.com/vleny/vleny-ui/blob/main/theme/theme.go)，签名见 [pkg.go.dev](https://pkg.go.dev/github.com/vleny/vleny-ui/theme#Compile)。

## 用法

### Theme

返回库编译好的暗色主题，在视图里用 `ui.Current().SetTheme` 交给 MyGo。主题共享，调用方不得修改；需要变体时新建调色板并 `theme.Compile`。

```go title="main.go"
view := func() {
	ui.Current().SetTheme(vui.Theme())
	// ...
}
```

### LightTheme

返回库编译好的亮色主题。与 `Theme()` 一样在包初始化时编译一次，所有调用方共享。

```go title="view.go"
th := vui.Theme()
if light {
    th = vui.LightTheme()
}
ui.Current().SetTheme(th)
```

### theme.Compile

把令牌转成 MyGo 原生控件绘制时使用的主题，并记住令牌，让 `theme.Of` 找得到。每份调色板编译一次并保留结果：返回的主题由所有调用方共享。

```go title="main.go"
t := theme.Dark()
t.Canvas = style.RGB(14, 16, 21)
appTheme := theme.Compile(t)

view := func() {
	ui.Current().SetTheme(appTheme)
	ui.Themed(appTheme).Children(func() {
		// theme.Of() reads the same tokens here.
	})
}
```

## 签名

### Theme

```go title="func" sig
func Theme() *ui.Theme
```

### LightTheme

```go title="func" sig
func LightTheme() *ui.Theme
```

### theme.Compile

```go title="func" sig
func Compile(t Tokens) *ui.Theme
```

## 行为与约束

### Theme

- 同一主题值被所有调用方共享；改它会让别处一起变。
- 库内部的 `darkTheme` 由 `theme.Compile(theme.Dark())` 在包初始化时生成。

### LightTheme

- 切换主题就是切换 `ui.Current().SetTheme` 的实参；`theme.Of()` 随之返回对应调色板。
- 亮色不是深色的反相：表面靠白与浅灰分层，阴影承担更多深度。

### theme.Compile

- 零值字段由 `Compile` 补默认，不必手填字体、焦点环和滚动条宽度。
- 字段按 WinUI 的角色取令牌：`Surface` 取 `ControlFill`，`Border` 取 `ControlStroke`，`Focus` 取 `TextPrimary`，`Inverse` 取 `SurfaceRaised`。`SurfaceHover` 与 `SurfacePressed` 留在 `Fill` / `FillStrong`，因为基座还用它们画行 hover、无焦点选中行与令牌 chip。
- 焦点环是文字色 2 DIP、偏移 1，画在控件外侧；基座不给文本输入画焦点环。
- 每次编译都会新建并登记主题；不要在大循环里编译。
- `theme.Of` 返回共享的只读指针，指向编译时登记的那份令牌；调用方不得修改。
