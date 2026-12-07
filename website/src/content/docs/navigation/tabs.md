---
title: "Tabs"
summary: "切换视图的两种方式：标签页条与分段控件。"
entries:
  - "Tabs"
  - "Segmented"
order: 2
source: "https://github.com/vleny/vleny-ui/blob/main/ui/tabs.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Tabs"
---

| 入口 | 用途 |
| --- | --- |
| [`Tabs`](#tabs) | 标签页条，选择跟随方向键。 |
| [`Segmented`](#segmented) | 分段控件，切换视图。 |

## 用法

### Tabs

一排标签页，`selected` 是选中项的下标。点击选择，聚焦时方向键、Home / End 也移动选择（跳过禁用项），焦点跟随选择。行为与 tab 角色由 MyGo 提供；库负责条带的盒子和颜色。

```go title="view.go"
tab := ui.NewSignal(0)
vui.Tabs(tab, []string{"常规", "高级", "关于"}, vui.TabsProps{
	Disabled: []bool{false, true},
}).Label("设置分类")
```

### Segmented

分段控件，`selected` 是选中段的下标，用作视图之间的开关。点击选择，聚焦时方向键也选择。行为与 radio group 角色由 MyGo 提供；库负责轨道和段表面。

```go title="view.go"
viewMode := ui.NewSignal(0)
vui.Segmented(viewMode, []string{"列表", "网格"}).Label("视图")
```

## 签名

### Tabs

```go title="func" sig
func Tabs(selected *ui.Signal[int], labels []string, p TabsProps) ui.Element
```

### Segmented

```go title="func" sig
func Segmented(selected *ui.Signal[int], labels []string) ui.Element
```

## 参数

### Tabs

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Disabled | []bool | 与标签同下标的禁用标志；切片较短时，余下的标签保持可用。 |

## 行为与约束

### Tabs

- 条带非空时，基座会把 `selected` 夹到标签范围内。
- 返回元素用调用方的 `Label` 命名；库不提供可见或无障碍文字。
- 条带宽度随标签内容，`Column` 不会把它拉满。

### Segmented

- 空标签列表画空轨道。
- 返回轨道用调用方的 `Label` 命名；库不提供文字。
- 轨道高 32，与输入框和按钮同高。
- 轨道宽度随段内容，`Column` 不会把它拉满；需要占满父宽并均分段宽时，对返回的元素调 `FillEqually()`。
