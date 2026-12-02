---
title: "DangerButton"
summary: "破坏性操作的入口，通常打开确认框。"
kind: "函数"
order: 7
source: "https://github.com/vleny/vleny-ui/blob/main/ui/widgets.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#DangerButton"
---
破坏性操作的入口。它自己不执行动作，点击后通常打开 `Confirm` 再确认一次。

## 签名

```go title="func" sig
func DangerButton(c *ui.Context, label string) ui.Element
```

## 用法

```go title="view.go"
if vui.DangerButton(c, "删除项目").Clicked() {
	confirmOpen = true
}
vui.Confirm(c, &confirmOpen, vui.ConfirmProps{
	Title:        "删除这个项目？",
	Description:  "项目及其历史会被移除，且无法恢复。",
	ConfirmLabel: "删除",
	CancelLabel:  "取消",
	Danger:       true,
})
```
