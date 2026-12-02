---
title: "SevenSegment"
summary: "固定位数的七段数码面板。"
entries:
  - "SevenSegment"
order: 7
source: "https://github.com/vleny/vleny-ui/blob/main/ui/industrial/sevensegment.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui/industrial#SevenSegment"
---

固定位数的七段数码面板。前导零默认留空；数值放不下、NaN 或无穷时画一排短横线，而不是截断成一个假数字。

## 用法

```go title="view.go"
industrial.SevenSegment(c, industrial.SevenSegmentProps{
    Source: flow, Digits: 4, Decimals: 1, Unit: "m³/h", Title: "流量",
    Limits: &industrial.Limits{Hi: 18},
})
```

## 签名

```go title="func" sig
func SevenSegment(c *ui.Context, p SevenSegmentProps) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Value | `float64` | `Source == nil` 时的字面值。 |
| Source | `bind.Source[float64]` | 有值时优先于 `Value`。 |
| Digits | `int` | 总位数，含小数位；0 取 4，小于 1 抬到 1。 |
| Decimals | `int` | 小数位数；夹紧到至少留一个整数位（负数还要留符号位）。 |
| PadZeros | `bool` | 未用到的整数位填 0，而不是留空。 |
| Unit | `string` | 面板下方的单位行；空串不画。 |
| Title | `string` | 面板上方的标题。 |
| Label | `string` | 无障碍名称；空串回退 `Title`。 |
| Limits | `*Limits` | 亮段颜色阈值。 |
| Width, Height | `float32` | 面板尺寸（DIP）；0 取 `ui.SevenSegmentWidth` / `ui.SevenSegmentHeight`。 |

## 行为与约束

- 数码管没有 `Format`：小数位由 `Decimals` 固定，保证位数稳定；四舍五入使用 `strconv` 的定点格式。
- 小数点画在前一个数字格的右下角，不单独占一位。
- 屏幕阅读器读到的是精确数字（例如 `12345`），即使面板已经放不下、画成短横线。
- 面板按可用高度定尺寸，再按宽度等比缩小；不会裁剪字符。
