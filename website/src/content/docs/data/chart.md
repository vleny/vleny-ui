---
title: "Chart"
summary: "折线、面积、柱状、饼图与环形图：在 MyGo 无外观坐标系之上补分类色阶、刻度、选区交互与悬停详情。"
entries:
  - "LineChart"
  - "BarChart"
  - "PieChart"
  - "PieSlice"
  - "PieChartProps"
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

这组控件是 MyGo `ui/chart` 的外观与交互封装：比例尺、刻度计算、路径与扇区几何仍由 MyGo 负责，本库补分类色阶、刻度样式、网格、选区高亮与 Fluent 浮层详情。

- `LineChart`：多系列折线、面积填充、堆叠面积与百分比堆叠面积，十字线与共享分类详情卡。
- `BarChart`：分组、堆叠、百分比堆叠柱状图，`Horizontal` 切换为横向条形图。
- `PieChart`：饼图与环形图（`Donut`），带可悬停联动、点击固定的内置图例；环形图在中心显示读数，纯饼图在扇区旁显示详情卡。

放进 `Card` 的 `Preview` 或正文都可以：图表自身不画卡片底，直接落在父级表面上。

```go title="view.go"
labels := []string{"1月", "2月", "3月", "4月"}
vui.LineChart(vui.LineChartProps{
	ChartProps: vui.ChartProps{
		Labels: labels, Height: 220, Tooltip: true, TotalLabel: "合计",
		Label: "月度收入趋势",
		FormatValue: func(v float64) string { return fmt.Sprintf("%.1f 万元", v) },
	},
	Series: []vui.ChartSeries{
		{Name: "企业版", Values: []float64{32, 45, 41, 58}, Area: true, Curve: vui.ChartCurveMonotone},
		{Name: "团队版", Values: []float64{20, 26, 31, 29}, Curve: vui.ChartCurveMonotone},
	},
	Stacked: true,
})

vui.BarChart(vui.BarChartProps{
	ChartProps: vui.ChartProps{
		Labels: []string{"企业客户支持", "数据同步服务", "权限中心"}, Height: 220,
		Tooltip: true, TotalLabel: "合计", Label: "工单排行",
	},
	Series: []vui.ChartSeries{
		{Name: "处理中", Values: []float64{46, 38, 18}},
		{Name: "已解决", Values: []float64{32, 28, 26}},
	},
	Horizontal: true, Stacked: true,
})

vui.PieChart(vui.PieChartProps{
	Donut: true, Size: 180, CenterTitle: "总量", Label: "存储空间占比",
	Slices: []vui.PieSlice{
		{Name: "文档", Value: 42}, {Name: "图片", Value: 28}, {Name: "视频", Value: 18},
	},
	FormatValue: func(v float64) string { return fmt.Sprintf("%.0f GB", v) },
})
```

## 签名

```go title="func" sig
func LineChart(p LineChartProps) ui.Element
func BarChart(p BarChartProps) ui.Element
func PieChart(p PieChartProps) ui.Element
func theme.ChartSeries(i int) style.Color
```

`ChartCurve` 是 MyGo `chart.Curve` 的别名，五个常量 `ChartCurveLinear`、`ChartCurveMonotone`、`ChartCurveStep`、`ChartCurveStepBefore`、`ChartCurveStepAfter` 对应直线、保单调平滑、阶梯与前后阶梯插值。

## 参数

### ChartProps

`LineChartProps` 与 `BarChartProps` 都内嵌 `ChartProps`。

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Labels | []string | 分类名。纵向图放底轴，横向条形图放左轴（自上而下，第一个在最上）。 |
| Height | float32 | 绘图区根元素高度（DIP），含四周刻度列；零或负取默认 200。宽度跟随父级。 |
| YMin, YMax | float64 | 当 `YMax > YMin` 时作为精确数值域，不再取整；否则从 `Labels` 范围内的数据自动求域（柱与堆叠含 0）并 `Nice` 取整。百分比模式默认 0–100%。 |
| Ticks | int | 目标数值轴刻度数，默认 4；百分比模式默认 0/25/50/75/100%。 |
| FormatY | func(float64) string | 自定义数值轴刻度文字；nil 用 MyGo 按步长自动格式化，百分比模式默认整数百分号。 |
| FormatValue | func(float64) string | 详情卡数值格式化；nil 用最短十进制表示。百分比模式下传入各系列份额（0–1，负值向零轴下方）与合计行份额和，默认一位小数百分号。 |
| Tooltip | bool | 是否画悬停详情卡；默认 false。 |
| HideGrid | bool | 为 true 时不画网格细线（纵向图为水平线，横向条形图为垂直线）。 |
| TotalLabel | string | 堆叠/百分比模式下详情卡底部合计行的文字标签；空字符串不画合计行。 |
| Label | string | 绘图区的无障碍名称（未选中项时读它）。 |
| Describe | func(int) string | 选中点的无障碍描述；指针或方向键选中时作为绘图区名称并播报。 |

### ChartSeries

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Name | string | 详情卡里的系列名，显示在色块后；空字符串只画色块与数值。 |
| Values | []float64 | 每分类一个值；少于 `Labels` 的尾部不画，超出 `Labels` 的值忽略，不撑大坐标域。 |
| Color | style.Color | 线条、柱与色块颜色；零颜色自动取 `theme.ChartSeries(系列序号)`。 |
| Width | float32 | `LineChart` 线宽（DIP），默认 2；`BarChart` 忽略。 |
| Curve | ChartCurve | `LineChart` 插值曲线，零值 `ChartCurveLinear`；`BarChart` 忽略。 |
| Area | bool | `LineChart` 是否填同色面积（14% alpha）；堆叠模式下自动开启填充（85% alpha）。 |

### 构造函数专有字段

| 字段 | 所在 | 说明 |
| --- | --- | --- |
| Series | LineChartProps / BarChartProps | `[]ChartSeries`，按顺序绘制；堆叠时从下到上依次叠放。 |
| Stacked | 两者 | 堆叠：柱共享整条分类带，折线在相邻系列上下界之间填层，浮层高亮点落在各系列上沿。 |
| Normalized | 两者 | 百分比堆叠（蕴含 `Stacked`）：用 MyGo `StackNormalized` 按绝对值总和归一到 0–1，默认轴与数值格式化为百分号；详情卡按系列显示份额（0–1），合计行为份额之和。 |
| Horizontal | BarChartProps | 横向条形：类别从左轴自上而下排列，数值沿底轴；行悬停有底色提示，支持并列与堆叠。 |

### PieSlice 与 PieChartProps

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| PieSlice.Name | string | 图例与环心/浮层里的扇区名；空字符串不画名字。 |
| PieSlice.Value | float64 | 扇区数值，份额按正数值总和计算；≤0、`NaN`、Inf 不占份额，仍在图例里显示为 0%。 |
| PieSlice.Color | style.Color | 扇区与图例色块颜色；零值取 `theme.ChartSeries(下标)`。 |
| Slices | []PieSlice | 从十二点方向顺时针依次绘制。 |
| Size | float32 | 圆的正方形外框边长（DIP），默认 180。 |
| Donut | bool | 为 true 画环形图并在中心显示读数；false 为纯饼图并在扇区旁画悬停卡。 |
| Thickness | float32 | 环形厚度占外半径比例，0.1–0.9，默认 0.3；非 `Donut` 忽略。 |
| HideLegend | bool | 不画右侧内置图例，供调用方自绘图例时用。 |
| FormatValue | func(float64) string | 环心/浮层数值格式化；nil 用最短十进制。 |
| FormatShare | func(float64) string | 图例与浮层份额格式化（入参 0–1）；nil 显示一位小数百分号。 |
| CenterTitle | string | 环形中心未选中项时的说明文字（如「总量」），空则不画该说明。 |
| Label | string | 未选中扇区时的无障碍名称。 |
| Describe | func(int) string | 键盘选中扇区时的无障碍描述。 |

### theme.ChartSeries

`theme.ChartSeries(i)` 返回第 `i` 档分类色角色，也可给自定义标记或外部图例用：

- 第 0 档是 `s.Palette.Accent`，跟随当前主题或 `Themed` 子树的 accent。
- 第 1 到第 7 档依次是橙、青、紫、品红、橄榄金、靛蓝、棕，浅暗色各有一套值，不使用语义状态绿/红充当普通分类色。
- 负数或大于等于 8 的下标按模 8 循环。

## 行为与约束

- **零值可用**：空 `Labels`、空 `Series` 画空坐标系，全零或非正的饼图画空轨道而不 panic；`Tooltip` 默认关闭；空文案不捏造标签。名称、格式化、合计行标签与无障碍文案全由调用方给。
- **选择交互**：
  - 折线与柱状（含横向）用 Tab 聚焦后方向键移动，`Home`/`End` 跳首尾，`Esc` 清除；横向图上下左右键均可，移出指针后键盘选中保持。横向条形图的浮层固定在绘图区右上角，不遮挡条形。
  - 饼图与环形图悬停扇区或图例行临时高亮，点击（扇区或图例行）固定选中，再点一次或按 `Esc` 取消；聚焦圆盘后方向键循环切换扇区（同时清除指针悬停），`Home`/`End` 跳首尾，`Enter`/`Space` 固定或取消固定当前扇区，并通过 `Describe` 播报。
- **选中外观与指针穿透**：十字线、高亮点、横向行底色、环心文字与所有浮层卡都设了 `PassThrough`，不挡指针也不抢焦点。悬停/选中时扇区沿径向外扩 3 DIP 强调。
- **标签抽稀**：纵向底轴分类超过 12 个时按步长抽稀刻度，抽稀只减标签数量，不改变柱或点的位置。横向左轴标签不抽稀，按自然宽度排布并留出 `Gap`。
- **数据更新**：切片在构造器执行时读取并复制。数据或开关变化时由调用方在 `Dynamic` / `DynamicOn` 里重建图表；悬停移动本身只走信号绑定，不重建元素。
- **主题跟随**：刻度、网格、浮层卡读包级角色，随 `theme.Apply` 或 `Themed` 切换立即换色；线条、柱与扇区在 `Draw` 中通过画笔下的主题解析颜色，自定义 accent 与非活动窗口弱化 accent 都能正确到达图元。
