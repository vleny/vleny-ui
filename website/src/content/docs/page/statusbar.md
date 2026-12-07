---
title: "StatusBar"
summary: "窗口底部状态带、它的条目与推开左右两组的空隙。"
entries:
  - "StatusBar"
  - "StatusItem"
  - "StatusItemColor"
  - "StatusSpacer"
order: 3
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
vui.StatusBar(func() {
	vui.StatusItem("就绪", "", nil)
	vui.StatusSpacer()
	vui.StatusItemColor("已连接", "网络正常", theme.Success, nil)
})
```

### StatusItem

状态带里的一行文字，可带提示与点击。`onClick` 为 `nil` 时是纯文本。

```go title="view.go"
vui.StatusItem("12 项", "当前页面的条目数", nil)
vui.StatusItem("同步", "打开同步面板", func() { syncOpen.Set(true) })
```

### StatusItemColor

`StatusItem` 的带色版本，用于成功或问题状态。

```go title="view.go"
vui.StatusItemColor("同步失败", "点击查看详情", theme.Error, openSyncLog)
vui.StatusItemColor("已保存", "", theme.Success, nil)
```

### StatusSpacer

可伸展的空隙，把状态带分成左右两组。

```go title="view.go"
vui.StatusBar(func() {
	vui.StatusItem("就绪", "", nil)
	vui.StatusSpacer()
	vui.StatusItem("100%", "", nil)
})
```

## 签名

### StatusBar

```go title="func" sig
func StatusBar(body func()) ui.Element
```

### StatusItem

```go title="func" sig
func StatusItem(label, tooltip string, onClick func()) ui.Element
```

### StatusItemColor

```go title="func" sig
func StatusItemColor(label, tooltip string, col style.Color, onClick func()) ui.Element
```

### StatusSpacer

```go title="func" sig
func StatusSpacer() ui.Element
```

## 行为与约束

### StatusBar

- 在 `Shell` 的 `Status` 槽里调用，或直接放在窗口底部。
- 带高 28，条目高 24，上下各留 2。
- 返回状态带根元素，可以继续 `.Style(...)` 或交给外层布局。

### StatusItem

- `tooltip` 为空时不挂提示。
- 回调在点击发生的帧执行。
- 返回条目根元素，可继续 `.Style(...)`。

### StatusItemColor

- 颜色取 `theme` 的包级角色（`theme.Success`、`theme.Error` 等），状态色已为暗色页降低饱和；明暗切换时角色在绘制中解析。
- 颜色不是唯一的信息：文字本身要说出状态。
- 返回条目根元素，可继续 `.Style(...)`。
