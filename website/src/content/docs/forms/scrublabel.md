---
title: "ScrubLabel"
summary: "按住标签左右拖动改值的数值标签。"
entries:
  - "ScrubLabel"
order: 5
source: "https://github.com/vleny/vleny-ui/blob/main/ui/scrublabel.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#ScrubLabel"
---

## 用法

像设计软件一样调节 `value`：标签显示标题与数值，按住左键左右拖动改值，全程 `ScrubTravel`（200 DIP）走完整个区间，Shift 精调到十分之一。聚焦后方向键按步长步进，Page Up / Down 走十步，Home / End 到两端；读屏读作 slider。

```go title="view.go"
vui.ScrubLabel(opacity, 0, 100, 1, vui.ScrubLabelProps{
	Caption: "不透明度",
	Format:  func(v float64) string { return fmt.Sprintf("%.0f%%", v) },
}).Label("不透明度")

// 连续值，不吸附步长，保留三位小数。
vui.ScrubLabel(scale, 0.1, 4, 0, vui.ScrubLabelProps{Caption: "缩放"})
```

## 签名

```go title="func" sig
func ScrubLabel(value *ui.Signal[float64], lo, hi, step float64, p ScrubLabelProps) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Caption | string | 数值前的可见标题；空字符串只画数值。 |
| Label | string | 无障碍名称；空字符串时由标题与数值组成名字。也可以对返回元素调用 `Label`。 |
| Format | func(float64) string | 把数值渲染成文本，用于调用方自己的单位；`nil` 按 `step` 的小数位数画普通数字。 |
| Width | float32 | 整行宽度；零值按内容宽度。 |
| Disabled | bool | 禁止指针与按键；用 `DisabledTip` 说明原因。 |
| OnCommit | func(float64) | 用户改完后回报一次：指针松开，或按键步进。拖动中的每一次变化不回报。 |

## 行为与约束

- `step > 0` 时数值吸附为从 `lo` 起的步长倍数，显示的小数位数也由步长决定；`step` 为零时连续，保留三位小数。
- 一次按下期间的位移都从按下那一刻的数值算起，所以把指针拖回原处就回到原值；越过端点后不吞位移，指针一往回值就跟着回来。
- 系统取消这次按下（窗口失去焦点、控件被移出构建）会把值恢复成按下前的数值，不触发 `OnCommit`。
- 方向键跟随阅读方向：RTL 窗口里 Left 增、Right 减；拖动本身始终按物理左右。
- `lo >= hi` 时没有拖动比例，只剩键盘可改。
- 不使用 MyGo 的 `Element.Scrub` 是有意选择，不是遗漏：基座把 Shift 当十步粗调、Alt 当细调，并在越过端点后从夹取值继续累计；本控件要保持 Shift 细调到十分之一，且整段位移都从按下时读到的基准值计算，拖回原处即回原值。两种手感不同，因此保留自绘拖动；焦点、按下、键盘与 slider 语义仍借 `ButtonBase`。
- `value` 为 nil 信号是编程错误，会 panic；超出区间的初值先照原样保留，用户第一次改动时才夹回区间。
