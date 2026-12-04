---
title: "ToastViewport"
summary: "窗口角落的提示堆栈。"
entries:
  - "ToastViewport"
order: 6
source: "https://github.com/vleny/vleny-ui/blob/main/ui/toast.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#ToastViewport"
---

## 用法

在窗口的指定角落绘制通知堆栈，每条通知用自己 `Type` 的图标和色调。默认右下角；`Position` 可选四角之一，堆栈从该角向外生长，最新的通知最靠近角。视图里调用一次，位置随意；没有通知时不构建。显示与关闭时机由 MyGo 决定，库只管外观。

```go title="view.go"
// Call once per view; it floats above the status bar.
vui.ToastViewport(c, vui.ToastViewportProps{CloseLabel: "关闭通知"}).
	Bottom(vui.StatusBarHeight)

// A top corner grows downward and starts below the window controls.
vui.ToastViewport(c, vui.ToastViewportProps{
	Position:   vui.ToastTopRight,
	CloseLabel: "关闭通知",
}).
	Top(vui.TitleBarRoom(c))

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
| Position | ToastPosition | 弹出位置，取 `ToastBottomRight`（零值）、`ToastBottomLeft`、`ToastTopRight` 或 `ToastTopLeft`；未知值回落到右下角。 |
| CloseLabel | string | 关闭按钮的无障碍名称与 tooltip；空字符串不画关闭按钮。 |

## 行为与约束

- 通知的 `Action` 画成文字按钮；只有当 `CloseLabel` 非空时才有关闭按钮。
- 不会超时且没有 Action 的通知，在 `CloseLabel` 为空时只能靠 Escape 关闭；需要指针关闭就给它命名。
- 堆栈从所选角落向外生长：底部堆栈最新的通知在最下方，顶部堆栈最新的在最上方；进出动画分别向上或向下移动 4 DIP。
- 四角按物理方向解释，在从右到左的窗口里仍然如此；与外距的 `Top`/`Bottom` 无关，避让标题栏或状态栏仍由调用方设置。
- 宽度上限 360；长描述换行，不横跨宽窗口。
