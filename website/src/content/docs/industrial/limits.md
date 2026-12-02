---
title: "Limits"
summary: "低低、低、高、高高四个阈值，驱动预警与危险色。"
entries:
  - "Limits"
order: 9
source: "https://github.com/vleny/vleny-ui/blob/main/ui/industrial/common.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui/industrial#Limits"
---

## 用法

刻度的预警与危险阈值。指针弧带、液位填充和数字颜色都从这组值取色；`nil` 表示没有阈值。

```go title="view.go"
industrial.Gauge(c, industrial.GaugeProps{
    Source: pressure, Min: 0, Max: 10, Unit: "MPa",
    Limits: &industrial.Limits{Hi: 7.5, HiHi: 9},
})
```

## 签名

```go title="type" sig
type Limits struct {
    LoLo, Lo, Hi, HiHi float64
}
```

## 参数

| 字段 | 含义 | 说明 |
| --- | --- | --- |
| LoLo | 低低限 | 低于它用 Error 色。 |
| Lo | 低限 | `LoLo..Lo` 是低预警带。 |
| Hi | 高限 | `Hi..HiHi` 是高预警带。 |
| HiHi | 高高限 | 达到或超过它用 Error 色。 |

## 行为与约束

- 只设高限时把低端两个字段留在 0；不成对、或不递增的一对不画色带。
- 阈值不参与范围计算；范围仍由 `Min` / `Max` 决定。
- 色带只是强化；可访问值仍是数字。
