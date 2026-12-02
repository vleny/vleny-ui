---
title: "StatusBar"
summary: "窗口底部状态带、它的条目与推开左右两组的空隙。"
entries:
  - "StatusBar"
  - "StatusItem"
  - "StatusItemColor"
  - "StatusSpacer"
order: 2
source: "https://github.com/vleny/vleny-ui/blob/main/ui/shell.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#StatusBar"
---

| 入口 | 用途 |
| --- | --- |
| [`StatusBar`](#statusbar) | 窗口底部状态带，条目由调用方填充。 |
| [`StatusItem`](#statusitem) | 状态带里的一行文字，可带提示与点击。 |
| [`StatusItemColor`](#statusitemcolor) | 带颜色的状态条目，用于成功或问题。 |
| [`StatusSpacer`](#statusspacer) | 推开状态带左右两组内容。 |

## 用法

### StatusBar

窗口底部的状态带，条目由 `body` 填。写什么、分几组、能否点击都由调用方决定。

```go title="view.go"
vui.StatusBar(c, func() {
	vui.StatusItem(c, "就绪", "", nil)
	vui.StatusSpacer(c)
	vui.StatusItemColor(c, "已连接", "网络正常", theme.Of(c).Success, nil)
})
```

### StatusItem

状态带里的一行文字，可带提示与点击。`onClick` 为 `nil` 时是纯文本。

```go title="view.go"
vui.StatusItem(c, "12 项", "当前页面的条目数", nil)
vui.StatusItem(c, "同步", "打开同步面板", func() { syncOpen = true })
```

### StatusItemColor

`StatusItem` 的带色版本，用于成功或问题状态。

```go title="view.go"
vui.StatusItemColor(c, "同步失败", "点击查看详情", theme.Of(c).Error, openSyncLog)
vui.StatusItemColor(c, "已保存", "", theme.Of(c).Success, nil)
```

### StatusSpacer

可伸展的空隙，把状态带分成左右两组。

```go title="view.go"
vui.StatusBar(c, func() {
	vui.StatusItem(c, "就绪", "", nil)
	vui.StatusSpacer(c)
	vui.StatusItem(c, "100%", "", nil)
})
```

## 签名

### StatusBar

```go title="func" sig
func StatusBar(c *ui.Context, body func())
```

### StatusItem

```go title="func" sig
func StatusItem(c *ui.Context, label, tooltip string, onClick func())
```

### StatusItemColor

```go title="func" sig
func StatusItemColor(c *ui.Context, label, tooltip string, col ui.Color, onClick func())
```

### StatusSpacer

```go title="func" sig
func StatusSpacer(c *ui.Context)
```

## 行为与约束

### StatusBar

- 在 `Shell` 的 `Status` 槽里调用，或直接放在窗口底部。
- 带高 28，条目高 24，上下各留 2。

### StatusItem

- `tooltip` 为空时不挂提示。
- 回调在点击发生的帧执行。

### StatusItemColor

- 颜色取令牌，状态色已为暗色页降低饱和。
- 颜色不是唯一的信息：文字本身要说出状态。
