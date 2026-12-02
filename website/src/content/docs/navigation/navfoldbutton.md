---
title: "NavFoldButton"
summary: "只翻转调用方的折叠状态。"
kind: "函数"
order: 3
source: "https://github.com/vleny/vleny-ui/blob/main/ui/navpane.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#NavFoldButton"
---
放在工具栏或状态栏里的图标按钮：`*folded` 为假时显示折叠图标，为真时显示展开图标，点击翻转标志。图标由库选，两个无障碍名称由调用方给。

## 签名

```go title="func" sig
func NavFoldButton(c *ui.Context, folded *bool, foldLabel, unfoldLabel string) ui.Element
```

## 用法

```go title="view.go"
vui.NavFoldButton(c, &foldedByUser, "折叠导航", "展开导航")
```

- `folded` 为空指针是编程错误，会 panic。
- 按钮只翻转状态；侧栏宽度、条目标签和标题由调用方按标志调整。
