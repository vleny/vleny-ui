---
title: "AlarmBanner"
summary: "按严重程度排序的报警列，以及报警与它的严重程度。"
entries:
  - "AlarmBanner"
  - "Alarm"
  - "AlarmLevel"
order: 8
source: "https://github.com/vleny/vleny-ui/blob/main/ui/industrial/alarm.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui/industrial#AlarmBanner"
---

| 入口 | 用途 |
| --- | --- |
| [`AlarmBanner`](#alarmbanner) | 按严重程度排序的报警列，支持确认与溢出说明。 |
| [`Alarm`](#alarm) | 一条活动报警：ID、级别、标题、详情、时间与确认。 |
| [`AlarmLevel`](#alarmlevel) | 信息、警告、严重；映射到消息条色调。 |

## 用法

### AlarmBanner

把未确认报警画成一列消息条：严重程度高的在前，同级里新的在前。每行可以带一个确认按钮；超过上限的数量由调用方文案说明。

```go title="view.go"
industrial.AlarmBanner(c, industrial.AlarmBannerProps{
    Alarms:   app.alarms,
    AckLabel: "确认",
    OnAck:    func(id string) { app.ack(id) },
    MoreLabel: func(n int) string {
        return fmt.Sprintf("还有 %d 条报警未显示", n)
    },
    FormatTime: func(t time.Time) string { return t.Format("15:04") },
})
```

### Alarm

一条活动报警。标题与详情都是调用方文案；`ID` 用于确认回调，`At` 用于排序。

```go title="view.go"
app.alarms = append(app.alarms, industrial.Alarm{
    ID: "trip-1", Level: industrial.AlarmCritical,
    Title: "冷却水流量低", Detail: "检查回流管路与泵状态。",
    At: time.Now(),
})
```

### AlarmLevel

报警严重程度。零值是 `AlarmInfo`；排序时数值越大越靠前，颜色映射到消息条的 Info / Warning / Error。

```go title="view.go"
level := industrial.AlarmCritical
tone := level.Tone() // 交给 MessageBar 的色调
```

## 签名

### AlarmBanner

```go title="func" sig
func AlarmBanner(c *ui.Context, p AlarmBannerProps) ui.Element
```

### Alarm

```go title="type" sig
type Alarm struct {
    ID     string
    Level  AlarmLevel
    Title  string
    Detail string
    At     time.Time
    Acked  bool
}
```

### AlarmLevel

```go title="type" sig
type AlarmLevel int

const (
    AlarmInfo AlarmLevel = iota
    AlarmWarning
    AlarmCritical
)

func (l AlarmLevel) Tone() vui.Tone
```

## 参数

### AlarmBanner

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Alarms | `[]Alarm` | 完整活动列表；已确认的跳过，排序在副本上进行。 |
| Max | `int` | 行数上限；0 取 3，负数画全部。 |
| AckLabel | `string` | 确认按钮文字；空串隐藏按钮。 |
| OnAck | `func(string)` | 收到被确认报警的 `ID`；`nil` 隐藏按钮。 |
| MoreLabel | `func(int) string` | 超出上限后的说明行，参数是隐藏数量；`nil` 不画。 |
| FormatTime | `func(time.Time) string` | 标题旁的时间文本；`nil` 不画。 |

### Alarm

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| ID | `string` | 确认回调的参数；显示中的报警里应唯一。 |
| Level | `AlarmLevel` | 严重程度；决定排序与色调。 |
| Title | `string` | 一行标题。 |
| Detail | `string` | 可选的第二行，最多两行。 |
| At | `time.Time` | 发生时间；同级内新的在前，也交给 `FormatTime`。 |
| Acked | `bool` | 已确认的报警不画。 |

### AlarmLevel

| 取值 | 含义 | 消息条外观 |
| --- | --- | --- |
| `AlarmInfo` | 提示 | Info 色与信息图标。 |
| `AlarmWarning` | 警告 | Warning 色与三角图标。 |
| `AlarmCritical` | 严重 | Error 色与圆形警示图标。 |

## 行为与约束

### AlarmBanner

- **横幅不持有状态：**`OnAck` 只报告 ID；应用把对应 `Alarm.Acked` 置真，下一帧它自然消失。
- 所有可见文案由调用方给出，库内没有“确认”“更多”这类写死的字符串。
- 没有报警时返回一个空列，不占高度，也不画空态。
- 排序不会改动传入的切片；应用仍按自己的顺序保存报警。

### Alarm

- 结构体是值类型；横幅只读它，不修改 `Acked`。
- 确认动作由 `OnAck` 交给应用；本库不持久化报警历史。

### AlarmLevel

- 用常量，不要写整数。
- `Tone` 让报警复用库内统一的状态色，而不是另起一套颜色。
