---
title: "Confirm"
summary: "确认对话框，返回用户是否确认。"
kind: "函数"
order: 9
source: "https://github.com/vleny/vleny-ui/blob/main/ui/confirm.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Confirm"
---
`*open` 为真时显示确认对话框。建在 `DialogBase` 而不是 `ui.AlertDialog` 上，用库自己的表面绘制。只在提交按钮被点击的那一帧返回 `true`，并把 `*open` 置为 `false`；取消、Escape、点击遮罩和已关闭的对话框都返回 `false`。

## 签名

```go title="func" sig
func Confirm(c *ui.Context, open *bool, p ConfirmProps) bool
```

## 用法

```go title="view.go"
if vui.Confirm(c, &deleteOpen, vui.ConfirmProps{
	Title:        "删除这个项目？",
	Description:  "项目及其历史会被移除，且无法恢复。",
	ConfirmLabel: "删除",
	CancelLabel:  "取消",
	Danger:       true,
}) {
	removeProject()
}
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Title | string | 标题；空字符串不画。 |
| Description | string | 说明；空字符串不画。 |
| ConfirmLabel | string | 提交动作的文字；空字符串不画提交按钮。 |
| CancelLabel | string | 退出的文字；空字符串不画取消按钮。 |
| Danger | bool | 把提交标成破坏性动作，用错误色。 |

- 零值没有标题、没有说明、没有按钮；调用方必须提供文字。
- 提交画在最左、退出画在最右，和 `Dialog` 的动作行同一套次序。确认框只是 `Dialog` 的薄封装，认准这两个槽位。
- 只在回调为 `true` 时执行动作；点击遮罩或按 Escape 关闭不返回 `true`。
- 宽度固定为 `DialogWidthConfirm`（420）。
