---
title: "Chart"
summary: "折线、面积与分组/堆叠柱状图：在 MyGo 无外观坐标系之上补色阶、刻度、十字选择与共享 X 悬停卡。"
entries:
  - "LineChart"
  - "BarChart"
  - "ChartProps"
  - "ChartSeries"
  - "LineChartProps"
  - "BarChartProps"
  - "ChartCurve"
  - "theme.ChartSeries"
  - "ChartCurveLinear / ChartCurveMonotone / ChartCurveStep / ChartCurveStepBefore / ChartCurveStepAfter"
order: 7
source: "https://github.com/vleny/vleny-ui/blob/main/ui/chart.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#LineChart"
---

## 用法

`LineChart` 与 `BarChart` 是 MyGo `ui/chart` 的外观与交互封装：比例尺、刻度计算、路径几何和键盘/指针选择仍由 MyGo 负责，本库只补上分类色阶、刻度字号与颜色、水平网格、十字线、高亮点，以及一张共享当前 X 的 Fluent 浮层卡。

分类标签 `Labels` 同时决定底轴刻度、柱的分组和点的横向位置（每个分类的中点）。数值越界时夹到绘图区边缘，`NaN` 断开折线并跳过该柱。

```go title="view.go"
labels := []string{"1月", "2月", "3月", "4月"}
vui.LineChart(vui.LineChartProps{
	ChartProps: vui.ChartProps{
		Labels: labels, Height: 220, Tooltip: true,
		Label: "月度收入趋势",
		FormatValue: func(v float64) string { return fmt.Sprintf("%.1f 万元", v) },
	},
	Series: []vui.ChartSeries{
		{Name: "企业版", Values: []float64{32, 45, 41, 58}, Area: true, Curve: vui.ChartCurveMonotone},
		{Name: "团队版", Values: []float64{20, 26, 31, 29}, Curve: vui.ChartCurveMonotone},
	},
})

vui.BarChart(vui.BarChartProps{
	ChartProps: vui.ChartProps{Labels: labels, Height: 200, Tooltip: true, Label: "渠道订单"},
	Series: []vui.ChartSeries{
		{Name: "直销", Values: []float64{42, 58, 51, 70}},
		{Name: "伙伴", Values: []float64{26, 31, 40, 45}},
	},
	Stacked: true,
})
```

放进 `Card` 的 `Preview` 或正文都可以：图表自身不画卡片底，直接落在父级表面上。

## 签名

```go title="func" sig
func LineChart(p LineChartProps) ui.Element
func BarChart(p BarChartProps) ui.Element
func theme.ChartSeries(i int) style.Color
```

`ChartCurve` 是 MyGo `chart.Curve` 的别名，五个常量 `ChartCurveLinear`、`ChartCurveMonotone`、`ChartCurveStep`、`ChartCurveStepBefore`、`ChartCurveStepAfter` 对应直线、保单调平滑、阶梯与前后阶梯插值。

## 参数

### ChartProps

`LineChartProps` 与 `BarChartProps` 都内嵌 `ChartProps`。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Labels | []string | 分类名，底轴刻度文字；点、柱与选择位置取各分类带的中点。 |
| Height | float32 | 绘图区根元素高度（DIP），含四周刻度列；零或负取默认 200。宽度跟随父级。 |
| YMin, YMax | float64 | 当 `YMax > YMin` 时作为精确 y 域，不再取整；否则从 `Labels` 范围内的数据自动求域（柱与堆叠柱含 0）并 `Nice` 取整。 |
| Ticks | int | 目标 y 轴刻度数，默认 4。 |
| FormatY | func(float64) string | 自定义 y 刻度文字；nil 用 MyGo 按步长自动格式化。 |
| FormatValue | func(float64) string | 悬停卡数值格式化；nil 用最短十进制表示。 |
| Tooltip | bool | 是否画悬停详情卡；默认 false，只画十字线与高亮点。 |
| HideGrid | bool | 为 true 时不画水平网格细线。 |
| Label | string | 绘图区的无障碍名称（未选中点时读它）。 |
| Describe | func(int) string | 选中点的无障碍描述；指针或方向键选中时作为绘图区名称并由屏幕阅读器播报。 |

### ChartSeries

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Name | string | 悬停卡里的系列名，显示在色块后；空字符串只画色块与数值。 |
| Values | []float64 | 每分类一个值；少于 `Labels` 的尾部不画，超出 `Labels` 的值忽略，不撑大坐标域。 |
| Color | style.Color | 线条、柱与色块颜色；零颜色自动取 `theme.ChartSeries(系列序号)`。 |
| Width | float32 | `LineChart` 线宽（DIP），默认 2；`BarChart` 忽略。 |
| Curve | ChartCurve | `LineChart` 插值曲线，零值 `ChartCurveLinear`；`BarChart` 忽略。 |
| Area | bool | `LineChart` 是否在该线下方填 14% 同色面积；`BarChart` 忽略。 |

### 构造函数专有字段

| 字段 | 所在 | 说明 |
| --- | --- | --- |
| Series | 两者 | `[]ChartSeries`，按顺序绘制；前面的系列先画，折线描边统一压在面积填充之上。 |
| Stacked | BarChartProps | 为 true 时用 MyGo `StackStandard` 堆叠（负值从 0 向下堆），所有系列共享整条分类带宽度；默认 false 为分组并列柱。 |

### theme.ChartSeries

`theme.ChartSeries(i)` 返回第 `i` 档分类色角色，也可给自定义标记或外部图例用：

- 第 0 档是 `s.Palette.Accent`，跟随当前主题或 `Themed` 子树的 accent。
- 第 1 到第 7 档依次是橙、青、紫、品红、橄榄金、靛蓝、棕，浅暗色各有一套值，不使用语义状态绿/红充当普通分类色。
- 负数或大于等于 8 的下标按模 8 循环。

## 行为与约束

- **零值可用**：空 `Labels`、空 `Series` 画空坐标系而不 panic；零 `Tooltip` 不画卡片；空 `Label` 不捏造无障碍名。`Name`、数值文字、刻度与无障碍描述全由调用方给。
- **指针与键盘选择**：指针移入绘图区选中最近分类，移出清除（键盘选中的除外）；Tab 聚焦后用左右方向键、`Home`/`End` 移动，`Esc` 清除。选择交互由 MyGo `chart.Select` 提供。
- **悬停卡外观与位置**：卡片用 `SurfaceRaised`、hairline 边与 tooltip 阴影；在绘图区顶部下方 8 DIP、十字线右侧 8 DIP 处出现，当点位于绘图宽度 60% 之后时整体翻到十字线左侧。卡片标记 `PassThrough`，不会挡住指针或抢焦点。高亮点与十字线同理不拦截命中。
- **标签抽稀**：底轴分类超过 12 个时按步长抽稀刻度，避免刻度文字相互覆盖；抽稀只减标签数量，不改变柱或点的位置。
- **数据更新**：`Labels`、`Series`、`Values` 在构造器执行时读取并复制。数据变化时由调用方在 `Dynamic` / `DynamicOn` 里重建图表；悬停移动本身只走信号绑定，不重建元素。
- **主题跟随**：刻度、网格、十字线、悬停卡读包级角色，随 `theme.Apply` 或 `Themed` 切换立即换色；折线与柱在 `Draw` 中通过画笔下的主题解析颜色，自定义 accent、自定义表面色板和非活动窗口弱化 accent 都能正确到达图元。
