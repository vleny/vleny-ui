---
title: "ToastViewport"
summary: "窗口右下角的提示堆栈。"
entries:
  - "ToastViewport"
order: 6
source: "https://github.com/vleny/vleny-ui/blob/main/ui/toast.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#ToastViewport"
---

## 用法

在窗口右下角绘制通知堆栈，每条通知用自己 `Type` 的图标和色调。视图里调用一次，位置随意；没有通知时不构建。显示与关闭时机由 MyGo 决定，库只管外观。

```go title="view.go"
// Call once per view; it floats above the status bar.
vui.ToastViewport(c, vui.ToastViewportProps{CloseLabel: "关闭通知"}).
	Bottom(vui.StatusBarHeight)

// Added by the caller; Type is success, error, warning, otherwise info.
c.AddToast(ui.Toast{
	Title:       "已保存",
	Description: "更改已写入。",
	Type:        "success",
	Timeout:     4 * time.Second,
})
```

## 签名

```go title="func" sig
func ToastViewport(c *ui.Context, p ToastViewportProps) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| CloseLabel | string | 关闭按钮的无障碍名称与 tooltip；空字符串不画关闭按钮。 |

## 行为与约束

- 通知的 `Action` 画成文字按钮；只有当 `CloseLabel` 非空时才有关闭按钮。
- 不会超时且没有 Action 的通知，在 `CloseLabel` 为空时只能靠 Escape 关闭；需要指针关闭就给它命名。
- 宽度上限 360；长描述换行，不横跨宽窗口。
