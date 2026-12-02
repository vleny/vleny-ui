---
title: "Tank"
summary: "竖罐液位，填充从底部升起。"
kind: "函数"
order: 10
source: "https://github.com/vleny/vleny-ui/blob/main/ui/industrial/scale.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui/industrial#Tank"
---
竖罐液位：外壳、从底部升起的填充、三条刻度线与数值行。填充色跟随 `Limits`，质量差时变淡并加状态点。

## 签名

```go title="func" sig
func Tank(c *ui.Context, p TankProps) ui.Element
```

## 用法

```go title="view.go"
industrial.Tank(c, industrial.TankProps{
    Source: level, Min: 0, Max: 100, Unit: "%", Title: "液位",
    Limits: &industrial.Limits{Hi: 85, HiHi: 95},
})
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Value | `float64` | `Source == nil` 时的字面值。 |
| Source | `bind.Source[float64]` | 有值时优先于 `Value`。 |
| Min, Max | `float64` | 量程；空或倒置时回退 0..100。 |
| Unit | `string` | 数值后的单位。 |
| Title | `string` | 罐体上方的标题。 |
| Label | `string` | 无障碍名称；空串回退 `Title`。 |
| Limits | `*Limits` | 填充色阈值；`nil` 只用 Primary。 |
| Format | `func(float64) string` | 数值文本；`nil` 用最短十进制。 |
| Width, Height | `float32` | 外框尺寸（DIP）；0 取 `ui.TankWidth` / `ui.TankHeight`。 |

- 填充高度按夹紧后的比例；超出量程时罐体满或空，但数值行仍显示原读数。
- 无障碍角色是 progress indicator，范围与值来自 Props。
- 液位是参数，不是业务状态：本库不保存、不计算体积或密度。
