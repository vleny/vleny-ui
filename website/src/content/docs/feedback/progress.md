---
title: "Progress"
summary: "确定进度条，值被夹在 0 到 1。"
entries:
  - "Progress"
order: 2
source: "https://github.com/vleny/vleny-ui/blob/main/ui/progress.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Progress"
---

## 用法

确定进度条，按 `value` 填充：色调前景叠在三级填充上，圆角是高度的一半。`value` 可以是数字、函数或信号；填充随值更新。值被夹在 `[0,1]`；负数或 NaN 画空条。用 `Label` 命名。

```go title="view.go"
vui.Progress(float32(done)/float32(total), vui.ProgressProps{Tone: vui.ToneSuccess}).Label("导出进度")
```

## 签名

```go title="func" sig
func Progress[V ui.FloatValue](value V, p ProgressProps) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Tone | Tone | 进度色；零值中性。 |

## 行为与约束

- role 和范围由 MyGo 提供：辅助技术看到 0 到 1 的进度指示器；库只替换轨道与填充色。
- 条带取父布局给的宽度；放在单独一行里让它伸展或填满。
- 环形进度用 `ProgressRing`；时长未知时用 `Spinner`。
