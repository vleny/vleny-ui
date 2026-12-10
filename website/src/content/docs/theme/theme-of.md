---
title: "theme.Of / Snapshot / OfTheme / OfPainter"
summary: "取主题令牌快照的入口，以及未编译主题的回落规则。"
entries:
  - "theme.Of"
  - "theme.Snapshot"
  - "theme.OfTheme"
  - "theme.OfPainter"
  - "theme.Dynamic"
order: 4
source: "https://github.com/vleny/vleny-ui/blob/main/theme/theme.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/theme#Of"
---

| 入口 | 用途 |
| --- | --- |
| [`theme.Of`](#themeof) | 当前窗口主题的令牌快照，在绑定里随主题变化重跑。 |
| [`theme.Snapshot`](#themesnapshot) | 构建期令牌快照，不跟随主题变化。 |
| [`theme.OfTheme`](#themeoftheme) | 指定主题的令牌；未编译主题按外观回落。 |
| [`theme.OfPainter`](#themeofpainter) | `Draw` / `DrawOver` 里画笔实际主题的令牌。 |
| [`theme.Dynamic`](#themedynamic) | 主题变化时重建一个属性；只给静态角色表达不了的自定义调色板用。 |

## 用法

组件样式优先读 `theme/roles.go` 的包级角色，例如 `theme.SurfaceRaised`、`theme.TextPrimary`、`theme.Success`。这些角色在绘制时解析，明暗切换不需要绑定。只有颜色计算、自定义调色板和少数构建期决定才取令牌快照。

### theme.Of

返回当前控件所处主题的令牌。窗口用库的主题时读库的调色板；在 `Themed` 子树里读那棵子树的主题。在绑定、memo 或 effect 里读取会随主题变化重跑；视图体里只读一次。

```go title="view.go"
tk := theme.Of()
edge := theme.Mix(tk.Border, tk.TextPrimary, 0.2)
```

### theme.Snapshot

在构造器里取当前主题的令牌，读取时不跟随窗口主题信号。控件构建时定下的度量或一次性颜色用它：元素由决定让它出现的视图重建，不由主题变化重建，因此视图体里的读取不会被开发工具报告为「没有绑定跟随的信号读取」。要让绑定、memo 或 effect 随主题变化重跑，用 `Of`。

```go title="control.go"
func Row() ui.Element {
	tk := theme.Snapshot()
	return ui.Row().Style(style.Gap(tk.Spacing))
}
```

### theme.OfTheme

返回指定主题的令牌。`theme.Compile` 生成的主题保留原调色板；其他主题（外部主题、`Themed` 变体、非活动窗口的弱化副本、`WithPreferences` 生成的主题）以同外观的库调色板为底，把二十个原生角色从该主题读回。

```go title="view.go"
tokens := theme.OfTheme(ui.Current().Theme())
```

### theme.OfPainter

返回画笔实际使用的主题的令牌。`Draw` / `DrawOver` 回调里用它，而不是 `Of`：`p.Theme()` 可能是 `Themed` 子树的主题，也可能是窗口未激活时 accent 被弱化的副本。

```go title="view.go"
ui.Box().Draw(func(p *ui.Painter, r ui.Rect) {
	tk := theme.OfPainter(p)
	p.Fill(r, tk.AccentSubtle, 0)
})
```

### theme.Dynamic

返回一个在窗口主题变化时重建的属性。只用于自定义调色板必须改变、而静态角色又表达不了的那一个角色；能写成 `s.Background(theme.SurfaceRaised)` 的样式不要用它。

```go title="view.go"
panel := ui.Box().Style(theme.Dynamic(func(tk *theme.Tokens) style.Attr {
	return style.Background(tk.SurfaceRaised)
}))
```

## 签名

### theme.Of

```go title="func" sig
func Of() *Tokens
```

### theme.Snapshot

```go title="func" sig
func Snapshot() *Tokens
```

### theme.OfTheme

```go title="func" sig
func OfTheme(th *ui.Theme) *Tokens
```

### theme.OfPainter

```go title="func" sig
func OfPainter(p *ui.Painter) *Tokens
```

### theme.Dynamic

```go title="func" sig
func Dynamic(fn func(*Tokens) style.Attr) style.Attr
```

## 参数

### theme.OfTheme

| 字段 | 说明 |
| --- | --- |
| `th *ui.Theme` | 要读取的主题；`nil` 返回暗色调色板。 |

### theme.OfPainter

| 字段 | 说明 |
| --- | --- |
| `p *ui.Painter` | 当前绘制回调的画笔，主题从 `p.Theme()` 取。 |

### theme.Dynamic

| 字段 | 说明 |
| --- | --- |
| `fn func(*Tokens) style.Attr` | 按主题令牌返回一个样式属性；主题变化时重新执行。 |

## 行为与约束

- `Of` / `Snapshot` / `OfTheme` / `OfPainter` 返回共享令牌，只读；要变体就新建 `theme.Tokens` 并 `theme.Compile`。不要把它们存进长期变量，那会把外观冻结在创建时的主题上。
- `Snapshot` 不建立主题依赖：在视图体或 `DynamicOn` 的构建函数里读取是安全的，但元素不会因主题变化重建。绑定、memo 或 effect 里需要跟随主题时用 `Of`。
- 组件静态样式必须读角色；把 `Of()` 快照用于静态样式，会在运行时切换主题后留下旧颜色。
- 未编译主题的回落是确定的：先取同外观（`Dark` 为真取暗色，否则亮色）的库调色板，再用该主题的原生二十角色覆盖 `Canvas`、`ControlFill`、`TextPrimary`、`Accent`、`Success` 等字段，其余组件专用色保留库值。这样亮色原生主题不会配上暗色组件角色，非活动或高对比主题也能把原生状态带进组件颜色。
- 没有主题或主题未编译时取暗色调色板，不 panic。
- 查找按帧缓存：同一帧重复调用不分配内存；`Themed` 子树混用调色板时退回 map 查找。
- `Draw` / `DrawOver` 不要用 `Of`：退出中的浮层 ghost 会用旧 pass 重放，画笔主题与构建期主题可能不同；`OfPainter` 取的是当前 pass 实际绘制用的主题。
- `theme.Dynamic` 每次主题变化重建属性，适合少量自定义颜色；不要用它批量重画组件树。
