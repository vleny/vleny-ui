---
title: "theme.Of"
summary: "从当前上下文取颜色、字号与圆角。"
entries:
  - "theme.Of"
order: 3
source: "https://github.com/vleny/vleny-ui/blob/main/theme/theme.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/theme#Of"
---

## 用法

返回当前控件所处主题的令牌。窗口用库的主题时读库的暗色调色板；在 `Themed` 子树里读那棵子树的主题。返回的是共享令牌，调用方只读。

```go title="view.go"
tk := theme.Of()
ui.Text("已同步").Style(style.TextColor(tk.Success))
ui.Box().Style(style.Background(tk.SurfaceRaised), style.BorderWidth(1), style.BorderColor(tk.Border), style.Radius(tk.RadiusLG))
```

## 签名

```go title="func" sig
func Of() *Tokens
```

## 行为与约束

- 这是组件代码取令牌的唯一入口；不要在组件里写裸色值。
- 返回共享令牌，只读；要变体就新建 `theme.Tokens` 并 `theme.Compile`。查找按帧缓存，每帧的重复调用不分配内存。
- 库没有编译过的主题仍会读到暗色调色板，所以自建主题的子树不会突然失去颜色。
