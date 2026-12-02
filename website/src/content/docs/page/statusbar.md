---
title: "StatusBar"
summary: "窗口底部状态带，条目由调用方填充。"
kind: "函数"
order: 4
source: "https://github.com/vleny/vleny-ui/blob/main/ui/shell.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#StatusBar"
---
窗口底部的状态带，条目由 `body` 填。写什么、分几组、能否点击都由调用方决定。

## 签名

```go title="func" sig
func StatusBar(c *ui.Context, body func())
```

## 用法

```go title="view.go"
vui.StatusBar(c, func() {
	vui.StatusItem(c, "就绪", "", nil)
	vui.StatusSpacer(c)
	vui.StatusItemColor(c, "已连接", "网络正常", theme.Of(c).Success, nil)
})
```

- 在 `Shell` 的 `Status` 槽里调用，或直接放在窗口底部。
- 带高 28，条目高 24，上下各留 2。
