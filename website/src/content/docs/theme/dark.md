---
title: "theme.Dark"
summary: "返回两套调色板的值拷贝，可派生变体。"
kind: "函数 · theme"
order: 5
source: "https://github.com/vleny/vleny-ui/blob/main/theme/tokens.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/theme#Dark"
---
返回库的暗色调色板值。拿到的是值拷贝，可以在此基础上改字段，再做变体。

## 签名

```go title="func" sig
func Dark() Tokens
```

## 用法

```go title="main.go"
t := theme.Dark()
t.Accent = ui.RGB(96, 205, 255)
th := theme.Compile(t) // Compile once and keep the result.
```

- 改完必须 `theme.Compile`，`theme.Of` 才能找到这组令牌。
- 深色表面之间只差几档灰，控件靠半透明填充和描边浮出；改色时按阶梯整体调整，别只动一个值。
