---
title: "StatusItemColor"
summary: "带颜色的状态条目，用于成功或问题。"
kind: "函数"
order: 6
source: "https://github.com/vleny/vleny-ui/blob/main/ui/shell.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#StatusItemColor"
---
`StatusItem` 的带色版本，用于成功或问题状态。

## 签名

```go title="func" sig
func StatusItemColor(c *ui.Context, label, tooltip string, col ui.Color, onClick func())
```

## 用法

```go title="view.go"
vui.StatusItemColor(c, "同步失败", "点击查看详情", theme.Of(c).Error, openSyncLog)
vui.StatusItemColor(c, "已保存", "", theme.Of(c).Success, nil)
```

- 颜色取令牌，状态色已为暗色页降低饱和。
- 颜色不是唯一的信息：文字本身要说出状态。
