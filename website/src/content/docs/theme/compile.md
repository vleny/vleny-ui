---
title: "theme.Compile"
summary: "把令牌转成 MyGo 原生控件绘制时使用的主题，并记住令牌，让 theme.Of 找得到。"
kind: "函数 · theme"
order: 4
source: "https://github.com/vleny/vleny-ui/blob/main/theme/theme.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/theme#Compile"
---
把令牌转成 MyGo 原生控件绘制时使用的主题，并记住令牌，让 `theme.Of` 找得到。每份调色板编译一次并保留结果：返回的主题由所有调用方共享。

## 签名

```go title="func" sig
func Compile(t Tokens) *ui.Theme
```

## 用法

```go title="main.go"
t := theme.Dark()
t.Canvas = ui.RGB(14, 16, 21)
appTheme := theme.Compile(t)

view := func(c *ui.Context) {
	c.SetTheme(appTheme)
	ui.Themed(c, appTheme).Children(func() {
		// theme.Of(c) reads the same tokens here.
	})
}
```

- 零值字段由 `Compile` 补默认，不必手填字体、焦点环和滚动条宽度。
- 每次编译都会新建并登记主题；不要在大循环里编译。
- `theme.Of` 返回的副本来自编译时登记的那份令牌。
