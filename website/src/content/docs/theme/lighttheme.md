---
title: "LightTheme"
summary: "返回库编译好的共享亮色主题指针。"
kind: "函数"
order: 2
source: "https://github.com/vleny/vleny-ui/blob/main/ui/tokens.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#LightTheme"
---
返回库编译好的亮色主题。与 `Theme()` 一样在包初始化时编译一次，所有调用方共享。

## 签名

```go title="func" sig
func LightTheme() *ui.Theme
```

## 用法

```go title="view.go"
th := vui.Theme()
if light {
    th = vui.LightTheme()
}
c.SetTheme(th)
```

- 切换主题就是切换 `c.SetTheme` 的实参；`theme.Of(c)` 随之返回对应调色板。
- 亮色不是深色的反相：表面靠白与浅灰分层，阴影承担更多深度。
