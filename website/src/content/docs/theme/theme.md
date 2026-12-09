---
title: "Theme"
summary: "库编译好的共享主题、编译入口，以及 Apply / FollowSystem 运行时切换。"
entries:
  - "Theme"
  - "LightTheme"
  - "theme.Compile"
  - "theme.Apply"
  - "theme.FollowSystem"
order: 0
source: "https://github.com/vleny/vleny-ui/blob/main/theme/apply.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Theme"
---

| 入口 | 用途 |
| --- | --- |
| [`Theme`](#theme) | 返回库编译好的共享暗色主题指针，不得修改。 |
| [`LightTheme`](#lighttheme) | 返回库编译好的共享亮色主题指针。 |
| [`theme.Compile`](#themecompile) | 把令牌转成 MyGo 原生控件绘制时使用的主题，并登记令牌。 |
| [`theme.Apply`](#themeapply) | 给当前窗口应用一份令牌主题，运行时切换的推荐入口。 |
| [`theme.FollowSystem`](#themefollowsystem) | 让当前窗口跟随系统的亮色 / 暗色外观。 |

`Theme` 与 `LightTheme` 在 `ui` 包；`theme.Compile`、`theme.Apply`、`theme.FollowSystem` 在 `theme` 包，源码见 [theme/theme.go](https://github.com/vleny/vleny-ui/blob/main/theme/theme.go) 与 [theme/apply.go](https://github.com/vleny/vleny-ui/blob/main/theme/apply.go)。

## 用法

### Theme

返回库编译好的暗色主题，在视图里用 `ui.Current().SetTheme` 或 `theme.Apply(theme.Dark())` 交给 MyGo。主题共享，调用方不得修改；需要变体时新建调色板并 `theme.Compile`。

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

把令牌转成 MyGo 原生控件绘制时使用的主题，并记住令牌，让 `theme.Of` 与 `theme.OfTheme` 找得到。每份调色板编译一次并保留结果：返回的主题由所有调用方共享。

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

### theme.Apply

给当前窗口应用 `tokens` 并返回编译后的 `*ui.Theme`。随库的两套调色板复用包初始化时编译的共享主题；自定义调色板在首次调用时编译并登记，相同令牌随后复用同一主题。它同时把应用外观源设成调色板的一侧，让窗口框架与平台自建的弹出菜单也跟上。它在视图、handler 或 effect 里运行，`ui.Current()` 必须可用。

```go title="view.go"
light := ui.NewSignal(false)

func view() {
	theme.Apply(theme.Dark())
	ui.DynamicOn(func() bool { return light.Get() }, func(bool) {
		if light.Peek() {
			theme.Apply(theme.Light())
			return
		}
		theme.Apply(theme.Dark())
	})
}
```

### theme.FollowSystem

让当前窗口跟随系统的亮色 / 暗色外观，用的是库的两套共享主题。窗口一旦调用过 `theme.Apply` 就不再跟随系统，直到再次调用 `FollowSystem()` 或 `Context.SetTheme(nil)`。应用外观源同时交回系统，原生框架与平台自建的菜单重新跟随系统。

```go title="view.go"
view := func() {
	theme.FollowSystem()
	// ...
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

### theme.Apply

```go title="func" sig
func Apply(tokens Tokens) *ui.Theme
```

### theme.FollowSystem

```go title="func" sig
func FollowSystem()
```

## 参数

### theme.Compile

| 字段 | 说明 |
| --- | --- |
| `t Tokens` | 一份调色板；没填的编译设置由 `Compile` 补默认。 |

### theme.Apply

| 字段 | 说明 |
| --- | --- |
| `tokens Tokens` | 要应用的调色板；与 `theme.Dark()` / `theme.Light()` 相等时复用共享主题。 |

## 行为与约束

### Theme

- 同一主题值被所有调用方共享；改它会让别处一起变。
- 库内部的 `darkTheme` 由 `theme.Compile(theme.Dark())` 在包初始化时生成。

### LightTheme

- 切换主题就是切换窗口的主题；`theme.Apply` 会同时更新原生控件主题和库令牌，比直接 `SetTheme` 更不容易分叉。
- 亮色不是深色的反相：表面靠白与浅灰分层，阴影承担更多深度。

### theme.Compile

- 零值字段由 `Compile` 补默认，不必手填字体、焦点环和滚动条宽度。
- 字段按 WinUI 的角色取令牌：`Surface` 取 `ControlFill`，`Border` 取 `ControlStroke`，`Focus` 取 `TextPrimary`，`Inverse` 取 `SurfaceRaised`。`SurfaceHover` 与 `SurfacePressed` 留在 `Fill` / `FillStrong`，因为基座还用它们画行 hover、无焦点选中行与令牌 chip。
- 焦点环是文字色 2 DIP、偏移 1，画在控件外侧；基座不给文本输入画焦点环。
- 每次编译都会新建并登记主题；不要在大循环里编译。
- `Compile` 只读取传入的令牌。原生角色（`s.Palette`）跟随窗口主题，所以自定义字段会到达它们；`theme/roles.go` 的 `s.LightDark` 组件角色由随库的 `theme.Dark()` / `theme.Light()` 在包初始化时生成，不跟随非 accent 的自定义字段。accent 派生角色是例外，会跟随自定义 accent。
- `theme.Of` 返回共享的只读指针，指向编译时登记的那份令牌；调用方不得修改。

### theme.Apply

- 一次调用同时更新窗口的 MyGo 主题与 `theme.Of` 找得到的令牌，原生控件和库角色因此同源。
- 同时把 MyGo 的应用外观源设成调色板的一侧：窗口框架与平台自建的弹出菜单（如工具栏溢出）由基座按外观源绘制，窗口主题到不了那里；不设时它们跟随系统，深色窗口在浅色系统上会弹出浅色菜单。
- 外观源是全应用级的，窗口主题不是：多个窗口用不同主题时，原生框架与平台菜单取最后一次 `Apply` 的一侧。需要交回系统时调用 `FollowSystem`。
- 在 `mygo.App` 就绪前（headless 测试与渲染）不设外观源，那里没有原生框架需要匹配。
- 原生角色是 `s.Palette` token，跟随窗口主题；组件角色是 `s.LightDark` 对，按亮 / 暗外观解析。两者都在绘制时取色，所以 `Apply` 后同一份静态样式直接重画，不需要重建外壳。
- 随库的 `theme.Dark()` / `theme.Light()` 复用包初始化时编译的共享主题；自定义 `Tokens` 按值缓存，相等的调色板只编译一次，复用同一个 `*ui.Theme` 与同一次登记。因此 effect 或 dynamic 里反复调用 `Apply` 不会不断新建主题。
- 自定义调色板的非 accent 字段会到达 MyGo 原生控件与 `s.Palette` 角色；`s.LightDark` 组件角色保持不变，accent 派生角色跟随自定义 accent。
- `Apply` 会停止跟随系统；需要交给系统决定时调用 `FollowSystem`。

### theme.FollowSystem

- 内部调用 `Context.SetThemes(lightTheme, darkTheme)`；系统外观变化时 MyGo 自行切换。
- 同时把应用外观源交回系统，原生框架与平台自建的菜单重新跟随系统。
- 在 `Apply` 之后再调用它即可恢复跟随。
- 与 `Apply` 一样需要在视图、handler 或 effect 里调用。
