---
title: "LED"
summary: "圆形状态灯；无障碍上是一个 switch。"
entries:
  - "LED"
order: 5
source: "https://github.com/vleny/vleny-ui/blob/main/ui/industrial/led.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui/industrial#LED"
---

圆形状态灯：亮时用 Success 色并带一层淡光，灭时是安静的填充。它是指示器，不是按钮；输入请用 `Switch`。

## 用法

```go title="view.go"
industrial.LED(c, industrial.LEDProps{Source: pumpRunning, Label: "泵运行"})
```

## 签名

```go title="func" sig
func LED(c *ui.Context, p LEDProps) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| On | `bool` | `Source == nil` 时的状态。 |
| Source | `bind.Source[bool]` | 有值时优先于 `On`。 |
| Label | `string` | 无障碍名称；空串不命名。 |
| Size | `float32` | 直径（DIP）；0 取 `ui.LEDSize`。 |

## 行为与约束

- 无障碍角色是 switch，`Checked` 就是灯的状态；名字必须由调用方给出，否则屏幕阅读器只知道“开 / 关”。
- `Bad` 时边缘转 Error 色，`Uncertain` 时转 Warning 色；灯芯本身变淡。
- 没有内置闪烁；闪烁会干扰注意力，需要时由应用切 `On`。
