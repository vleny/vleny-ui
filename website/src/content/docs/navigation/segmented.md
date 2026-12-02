---
title: "Segmented"
summary: "分段控件，切换视图。"
kind: "函数"
order: 7
source: "https://github.com/vleny/vleny-ui/blob/main/ui/segmented.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Segmented"
---
分段控件，`*selected` 是选中段的下标，用作视图之间的开关。点击选择，聚焦时方向键也选择。行为与 radio group 角色由 MyGo 提供；库负责轨道和段表面。

## 签名

```go title="func" sig
func Segmented(c *ui.Context, selected *int, labels []string) ui.Element
```

## 用法

```go title="view.go"
viewMode := 0
vui.Segmented(c, &viewMode, []string{"列表", "网格"}).Label("视图")
```

- 空标签列表画空轨道。
- 返回轨道用调用方的 `Label` 命名；库不提供文字。
- 轨道高 32，与输入框和按钮同高。
- 轨道宽度随段内容，`Column` 不会把它拉满；需要占满父宽并均分段宽时，对返回的元素调 `FillEqually()`。
