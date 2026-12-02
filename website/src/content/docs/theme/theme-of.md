---
title: "theme.Of"
summary: "从当前上下文取颜色、字号与圆角。"
entries:
  - "theme.Of"
order: 3
source: "https://github.com/vleny/vleny-ui/blob/main/theme/theme.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/theme#Of"
---

返回当前控件所处主题的令牌。窗口用库的主题时读库的暗色调色板；在 `Themed` 子树里读那棵子树的主题。返回的是共享令牌，调用方只读。

## 用法

```go title="view.go"
tk := theme.Of(c)
ui.Text(c, "已同步").TextColor(tk.Success)
ui.Box(c).Background(tk.SurfaceRaised).Border(1, tk.Border).Radius(tk.RadiusLG)
```

## 签名

```go title="func" sig
func Of(c *ui.Context) *Tokens
```

## 行为与约束

- 这是组件代码取令牌的唯一入口；不要在组件里写裸色值。
- 返回共享令牌，只读；要变体就新建 `theme.Tokens` 并 `theme.Compile`。查找按帧缓存，每帧的重复调用不分配内存。
- 库没有编译过的主题仍会读到暗色调色板，所以自建主题的子树不会突然失去颜色。
