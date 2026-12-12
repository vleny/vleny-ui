---
title: "Slider"
summary: "单值滑块，可按步长在轨道下方画出刻度。"
entries:
  - "Slider"
order: 6
source: "https://github.com/vleny/vleny-ui/blob/main/ui/slider.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Slider"
---

## 用法

在 `[lo, hi]` 内设置 `value`。拖动、方向键、Home / End 与范围语义由 MyGo 提供；库画轨道、已填部分与滑块，两端各留半个滑块，所以滑块不会越出边缘。

```go title="view.go"
vui.Slider(volume, 0, 100, vui.SliderProps{Step: 5}).Label("音量")
```

## 签名

```go title="func" sig
func Slider(value *ui.Signal[float64], lo, hi float64, p SliderProps) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Step | float64 | 取值从 `lo` 起按 `Step` 取倍数，方向键在这些值之间移动；零值连续，按范围的百分之一步进。 |
| Ticks | bool | 在轨道下方画出刻度；需要 `Step`，没有 `Step` 时不画。 |

## 行为与约束

- `value` 为 nil 信号是编程错误，会 panic；超出范围的值画在端点。
- 用返回元素的 `Label` 命名，不是 `SliderProps` 字段。
- 最小宽度 80，避免放在行里时被挤成滑块宽度。
- 滑块是中性圆盘内嵌 accent 圆点：指针移上来时圆点放大，按下或拖动时缩小并换成强调色的按下档，圆盘与描边保持不动，和 WinUI 3 一致。
- 刻度画在轨道下方，位于 `lo` 与从 `lo` 起的每个 `Step` 倍数处，直到 `hi`。
- 刻度需要 `Step`；`Step` 为零时没有刻度可画。
- 填充到达的刻度用 accent，越过滑块的刻度用中性色。
- 超过 101 个刻度时不画：它们会挤得比 1 DIP 还近，看起来像一条实线。
- 刻度不改变滑块的高度。
