---
title: "RangeSlider"
summary: "双端区间滑块。"
entries:
  - "RangeSlider"
order: 7
source: "https://github.com/vleny/vleny-ui/blob/main/ui/rangeslider.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#RangeSlider"
---

## 用法

设置 `low` 与 `high` 的区间，例如价格或置信范围。每个旋钮都能获得焦点，Tab 在两者之间移动，方向键、Home / End 移动聚焦的旋钮；按轨道会把最近的旋钮移过去。

```go title="view.go"
vui.RangeSlider(priceLow, priceHigh, 0, 1000, vui.RangeSliderProps{
	Step:  10,
	Label: "价格",
})
```

## 签名

```go title="func" sig
func RangeSlider(low, high *ui.Signal[float64], lo, hi float64, p RangeSliderProps) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Step | float64 | 步长并画出刻度；零值连续移动。 |
| Label | string | 无障碍名称；本库会给每个旋钮追加 `minimum` / `maximum`。 |
| Disabled | bool | 禁止拖动和按键。 |

## 行为与约束

- 两个信号任一为 nil 都是编程错误，会 panic。
- 超出范围或顺序交叉的一对值在旋钮移动时被校正。
- 轨道、区间填充、刻度与两个圆盘把手按编译好的主题绘制，与 `Slider` 同一套外观，按下或拖动旋钮时圆点同样缩小；聚焦时焦点环围着整条轨道。
- 不使用 MyGo 的 `ui.RangeSlider` 是有意选择：基座画 AppKit 式胶囊把手，按住时透空成透镜，焦点环是围着把手的直角方框，与本库的圆盘把手和整条轨道焦点环不一致。按下、焦点与两个无障碍滑块仍由基座提供，拖动、按键与吸附由本库维护。
