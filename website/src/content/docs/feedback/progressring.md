---
title: "ProgressRing"
summary: "确定进度环，值被夹在 0 到 1。"
entries:
  - "ProgressRing"
order: 4
source: "https://github.com/vleny/vleny-ui/blob/main/ui/progressring.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#ProgressRing"
---

## 用法

确定进度环，按 `value` 从顶部顺时针填充：轨道取三级填充，弧取色调前景，笔画宽度是直径的十分之一。`value` 可以是数字、函数或信号；弧随值更新。值被夹在 `[0,1]`；负数或 NaN 只画轨道。用 `Label` 命名。

```go title="view.go"
vui.ProgressRing(float32(done)/float32(total), vui.ProgressRingProps{Tone: vui.ToneSuccess}).Label("上传进度")
```

## 签名

```go title="func" sig
func ProgressRing[V ui.FloatValue](value V, p ProgressRingProps) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Size | float32 | 外径（DIP）；零值取 `ProgressRingSize`（32）。 |
| Tone | Tone | 弧的颜色；零值中性。 |

## 行为与约束

- 基座没有环形进度控件，本库自绘两条弧，但复用进度条的 role 与 0 到 1 的范围，辅助技术读到的是进度指示器。
- 条与环的量程一致：`Progress` 画横条，`ProgressRing` 画环，二者读同一个值。
- 时长未知时用 `Spinner`。
