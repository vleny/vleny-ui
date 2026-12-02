---
title: "Slider"
summary: "单值滑块，可带刻度。"
entries:
  - "Slider"
order: 6
source: "https://github.com/vleny/vleny-ui/blob/main/ui/slider.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Slider"
---

## 用法

在 `[lo, hi]` 内设置 `*value`。拖动、方向键、Home / End 与范围语义由 MyGo 提供；库画轨道、已填部分与滑块，两端各留半个滑块，所以滑块不会越出边缘。

```go title="view.go"
vui.Slider(c, &volume, 0, 100, vui.SliderProps{Step: 5}).Label("音量")
```

## 签名

```go title="func" sig
func Slider(c *ui.Context, value *float64, lo, hi float64, p SliderProps) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Step | float64 | 取值从 `lo` 起按 `Step` 取倍数，方向键在这些值之间移动；零值连续，按范围的百分之一步进。 |

## 行为与约束

- `value` 为空指针是编程错误，会 panic；超出范围的值画在端点。
- 用返回元素的 `Label` 命名，不是 `SliderProps` 字段。
- 最小宽度 80，避免放在行里时被挤成滑块宽度。
