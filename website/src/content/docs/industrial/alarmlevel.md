---
title: "AlarmLevel"
summary: "信息、警告、严重；映射到消息条色调。"
kind: "类型"
order: 13
source: "https://github.com/vleny/vleny-ui/blob/main/ui/industrial/alarm.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui/industrial#AlarmLevel"
---
报警严重程度。零值是 `AlarmInfo`；排序时数值越大越靠前，颜色映射到消息条的 Info / Warning / Error。

## 签名

```go title="type" sig
type AlarmLevel int

const (
    AlarmInfo AlarmLevel = iota
    AlarmWarning
    AlarmCritical
)

func (l AlarmLevel) Tone() vui.Tone
```

## 用法

```go title="view.go"
level := industrial.AlarmCritical
tone := level.Tone() // 交给 MessageBar 的色调
```

## 参数

| 取值 | 含义 | 消息条外观 |
| --- | --- | --- |
| `AlarmInfo` | 提示 | Info 色与信息图标。 |
| `AlarmWarning` | 警告 | Warning 色与三角图标。 |
| `AlarmCritical` | 严重 | Error 色与圆形警示图标。 |

- 用常量，不要写整数。
- `Tone` 让报警复用库内统一的状态色，而不是另起一套颜色。
