---
title: "Gauge"
summary: "270° 指针表，带刻度、预警弧带与数值。"
entries:
  - "Gauge"
order: 3
source: "https://github.com/vleny/vleny-ui/blob/main/ui/industrial/gauge.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui/industrial#Gauge"
---

270° 指针表：刻度、预警弧带、指针与数值。首次绘制直接落在读数上，之后数值变化用短动画过渡；它不会为了动画去等待设备。

## 用法

```go title="view.go"
industrial.Gauge(c, industrial.GaugeProps{
    Source: pressure, Min: 0, Max: 10, Unit: "MPa",
    Title: "釜内压力",
    Limits: &industrial.Limits{Hi: 7.5, HiHi: 9},
    Format: func(v float64) string { return fmt.Sprintf("%.1f", v) },
})
```

## 签名

```go title="func" sig
func Gauge(c *ui.Context, p GaugeProps) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Value | `float64` | `Source == nil` 时使用的字面值；零值画 0..100 的表。 |
| Source | `bind.Source[float64]` | 有值时优先于 `Value`。 |
| Min, Max | `float64` | 量程；空或倒置时回退 0..100。 |
| Unit | `string` | 数值下方的单位；空串不画。 |
| Title | `string` | 表盘上方的标题；空串不画。 |
| Label | `string` | 无障碍名称；空串回退 `Title`。 |
| Limits | `*Limits` | 预警与危险色带；`nil` 不画。 |
| Format | `func(float64) string` | 数值与无障碍值文本；`nil` 用最短十进制。 |
| Size | `float32` | 表盘边长（DIP）；0 取 `ui.GaugeSize`。 |

## 行为与约束

- 无障碍角色是 progress indicator，范围与当前值来自 Props；超出量程时可访问值夹在端点，可见文本仍是原读数。
- 指针角度按 135° 到 405° 扫过，底部缺口放数值与单位；标题在表盘外。
- 没有趋势图：`Source` 只给最新快照，历史与回放由应用保存。
