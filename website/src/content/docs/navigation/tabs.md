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

### 可关闭与可拖动

`OnClose` 非空时，每个可用标签带一个 ×，按 Delete 也关闭聚焦的标签；`Reorder` 非空时，标签可以拖动换位。指针移动 6 DIP 以内仍算点击，超过后开始拖动；跟随指针的副本是不透明的浮起卡片（`SurfaceRaised`、细边、圆角与浮层阴影），不是默认的半透明虚影。拖动时基座在落点处画一条强调色落点线；标签自身不缩成占位符（上游仍在支持中），落点只由这条线标示。回调拿到下标，调用方删改自己的标签切片并重建条带——把标签放在信号里、用 `Dynamic` 读取即可。基座在关闭或拖动后维护 `selected`：关掉选中项后选中后一个（最后一个则选前一个），拖动的标签成为选中项。

```go title="view.go"
files := ui.NewSignalFunc([]string{"概览.md", "活动.md"}, slices.Equal[[]string])
tab := ui.NewSignal(0)
ui.Dynamic(func() {
	vui.Tabs(tab, files.Get(), vui.TabsProps{
		OnClose: func(i int) {
			files.Set(slices.Delete(slices.Clone(files.Peek()), i, i+1))
		},
		Reorder: func(from, to int) {
			files.Set(ui.MoveItems(files.Peek(), []int{from}, to))
		},
	}).Label("打开的文件")
})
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
| OnClose | func(i int) | 非空时每个可用标签带关闭按钮，Delete 也关闭聚焦项；拿到要关闭的下标，删掉标签后重建条带。 |
| Reorder | func(from, to int) | 非空时标签可拖动；拿到被拖动的下标与它要落到的下标（末尾为 `len(labels)`），移动后重建条带。 |

## 行为与约束

### Tabs

- `selected` 原样使用；越界时不选中任何标签。
- `OnClose` 与 `Reorder` 只报告下标，不持有标签列表：调用方删改切片并重建条带，通常是在 `Dynamic` 里读取一个信号。
- 返回元素用调用方的 `Label` 命名；库不提供可见或无障碍文字。
- 条带宽度随标签内容，`Column` 不会把它拉满。

### Segmented

- 空标签列表画空轨道。
- 返回轨道用调用方的 `Label` 命名；库不提供文字。
- 轨道高 32，与输入框和按钮同高。
- 轨道宽度随段内容，`Column` 不会把它拉满；需要占满父宽并均分段宽时，对返回的元素调 `FillEqually()`。
