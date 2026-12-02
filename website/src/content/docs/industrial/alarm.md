---
title: "Alarm"
summary: "一条活动报警：ID、级别、标题、详情、时间与确认。"
kind: "类型"
order: 14
source: "https://github.com/vleny/vleny-ui/blob/main/ui/industrial/alarm.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui/industrial#Alarm"
---
一条活动报警。标题与详情都是调用方文案；`ID` 用于确认回调，`At` 用于排序。

## 签名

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

## 用法

```go title="view.go"
app.alarms = append(app.alarms, industrial.Alarm{
    ID: "trip-1", Level: industrial.AlarmCritical,
    Title: "冷却水流量低", Detail: "检查回流管路与泵状态。",
    At: time.Now(),
})
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| ID | `string` | 确认回调的参数；显示中的报警里应唯一。 |
| Level | `AlarmLevel` | 严重程度；决定排序与色调。 |
| Title | `string` | 一行标题。 |
| Detail | `string` | 可选的第二行，最多两行。 |
| At | `time.Time` | 发生时间；同级内新的在前，也交给 `FormatTime`。 |
| Acked | `bool` | 已确认的报警不画。 |

- 结构体是值类型；横幅只读它，不修改 `Acked`。
- 确认动作由 `OnAck` 交给应用；本库不持久化报警历史。
