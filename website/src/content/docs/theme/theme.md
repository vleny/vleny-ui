---
title: "Theme"
summary: "返回库编译好的共享主题指针，不得修改。"
kind: "函数"
order: 1
source: "https://github.com/vleny/vleny-ui/blob/main/ui/tokens.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Theme"
---
返回库编译好的暗色主题，在视图里用 `c.SetTheme` 交给 MyGo。主题共享，调用方不得修改；需要变体时新建调色板并 `theme.Compile`。

## 签名

```go title="func" sig
func Theme() *ui.Theme
```

## 用法

```go title="main.go"
view := func(c *ui.Context) {
	c.SetTheme(vui.Theme())
	// ...
}
```

- 同一主题值被所有调用方共享；改它会让别处一起变。
- 库内部的 `darkTheme` 由 `theme.Compile(theme.Dark())` 在包初始化时生成。
