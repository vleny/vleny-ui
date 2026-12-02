---
title: "theme.WithAccent"
summary: "从一种颜色派生整套 accent ramp：hover、pressed、tint、边框与前景。"
kind: "函数 · theme"
order: 8
source: "https://github.com/vleny/vleny-ui/blob/main/theme/theme.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/theme#WithAccent"
---
从一种颜色派生整套 accent ramp：`Accent`、`AccentHover`、`AccentActive`、tint、边框与前景，并让 `Primary*` 与 `Info*` 跟着走。需要换品牌色时用它，不要手填十几个字段——漏一个就会出现主按钮和消息条不同色。

## 签名

```go title="func" sig
func WithAccent(t Tokens, c ui.Color) Tokens
```

## 用法

```go title="view.go"
t := theme.WithAccent(theme.Dark(), ui.RGB(123, 97, 255))
th := theme.Compile(t)
```

- hover 与 pressed 沿亮度走：暗色主题变暗，亮色主题变浅，方向与 WinUI 的半透明 accent 一致。
- 前景按 accent 自身的对比度在黑、白之间选，所以浅色品牌色会自动配黑字。
- tint 与边框沿用原调色板的 alpha；传透明色则原样返回，不改动调色板。
