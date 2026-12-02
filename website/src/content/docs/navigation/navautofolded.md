---
title: "NavAutoFolded"
summary: "回答窗口是否窄于折叠阈值。"
kind: "函数"
order: 4
source: "https://github.com/vleny/vleny-ui/blob/main/ui/navpane.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#NavAutoFolded"
---
回答窗口是否窄到应该自动折叠侧栏：窄于 `NavFoldWidth`（1280）时为 `true`。调用方把它和自己的手动标志组合。

## 签名

```go title="func" sig
func NavAutoFolded(c *ui.Context) bool
```

## 用法

```go title="view.go"
// foldedByUser is the flag NavFoldButton toggles.
folded := foldedByUser || (vui.NavAutoFolded(c) && !userUnfolded)
```

- 它只回答“窗口窄不窄”，不保存任何状态，也不画东西。
- 阈值是库的令牌；页面不要自己写 1280。
