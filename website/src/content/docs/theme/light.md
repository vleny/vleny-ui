---
title: "theme.Light"
summary: "返回库的亮色调色板值。"
kind: "函数 · theme"
order: 6
source: "https://github.com/vleny/vleny-ui/blob/main/theme/tokens.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/theme#Light"
---
返回库的亮色调色板值。它与 `theme.Dark()` 是同一套字段的两种取值，组件代码不需要区分主题。

## 签名

```go title="func" sig
func Light() Tokens
```

## 用法

```go title="main.go"
t := theme.Light()
t.SurfaceRaised = ui.RGB(255, 255, 255)
th := theme.Compile(t)
```
