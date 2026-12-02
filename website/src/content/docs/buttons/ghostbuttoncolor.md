---
title: "GhostButtonColor"
summary: "指定文字颜色的幽灵按钮。"
kind: "函数"
order: 6
source: "https://github.com/vleny/vleny-ui/blob/main/ui/widgets.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#GhostButtonColor"
---
指定文字颜色的幽灵按钮，用于只用文字色强调的警示操作。

## 签名

```go title="func" sig
func GhostButtonColor(c *ui.Context, label string, col ui.Color) ui.Element
```

## 用法

```go title="view.go"
vui.GhostButtonColor(c, "移除", theme.Of(c).Error)
vui.GhostButtonColor(c, "稍后处理", theme.Of(c).Warning)
```

- 颜色取 `theme.Of(c)` 的令牌，不要写裸色值。
- 颜色只是强化；文字本身要说清楚动作。
