---
title: "DangerConfirmButton"
summary: "直接提交破坏性动作，红色保留三态。"
kind: "函数"
order: 8
source: "https://github.com/vleny/vleny-ui/blob/main/ui/widgets.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#DangerConfirmButton"
---
直接执行破坏性操作的按钮。红色保留静止、悬停与按下三种状态，所以不套主按钮；至少 80 宽。

## 签名

```go title="func" sig
func DangerConfirmButton(c *ui.Context, label string) ui.Element
```

## 用法

```go title="view.go"
// The final submit in the footer after the first prompt.
if vui.DangerConfirmButton(c, "永久删除").Clicked() {
	remove()
}
```

- 用于确认对话框的最终提交；首次入口用 `DangerButton` 打开 `Confirm`。
