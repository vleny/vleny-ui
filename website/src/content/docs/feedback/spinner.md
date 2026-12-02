---
title: "Spinner"
summary: "未知时长的工作指示。"
entries:
  - "Spinner"
order: 3
source: "https://github.com/vleny/vleny-ui/blob/main/ui/spinner.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Spinner"
---

## 用法

时长未知的工作指示：MyGo 的旋转辐条，按库的图标色调绘制。辅助技术看到的是未知长度的进度指示器，名字由周围文字提供。

```go title="view.go"
vui.Spinner(c, 0) // zero takes IconSize (18)
vui.Spinner(c, 32)
```

## 签名

```go title="func" sig
func Spinner(c *ui.Context, size float32) ui.Element
```

## 行为与约束

- `size` 是宽高（DIP）；零或负数取 `IconSize`。
- 放进带文字的已命名状态区域，读屏软件才知道它在忙什么。
