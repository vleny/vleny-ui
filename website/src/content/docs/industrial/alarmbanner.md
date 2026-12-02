---
title: "AlarmBanner"
summary: "按严重程度排序的报警列，支持确认与溢出说明。"
kind: "函数"
order: 15
source: "https://github.com/vleny/vleny-ui/blob/main/ui/industrial/alarm.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui/industrial#AlarmBanner"
---
把未确认报警画成一列消息条：严重程度高的在前，同级里新的在前。每行可以带一个确认按钮；超过上限的数量由调用方文案说明。

## 签名

```go title="func" sig
func AlarmBanner(c *ui.Context, p AlarmBannerProps) ui.Element
```

## 用法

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

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Alarms | `[]Alarm` | 完整活动列表；已确认的跳过，排序在副本上进行。 |
| Max | `int` | 行数上限；0 取 3，负数画全部。 |
| AckLabel | `string` | 确认按钮文字；空串隐藏按钮。 |
| OnAck | `func(string)` | 收到被确认报警的 `ID`；`nil` 隐藏按钮。 |
| MoreLabel | `func(int) string` | 超出上限后的说明行，参数是隐藏数量；`nil` 不画。 |
| FormatTime | `func(time.Time) string` | 标题旁的时间文本；`nil` 不画。 |

- **横幅不持有状态：**`OnAck` 只报告 ID；应用把对应 `Alarm.Acked` 置真，下一帧它自然消失。
- 所有可见文案由调用方给出，库内没有“确认”“更多”这类写死的字符串。
- 没有报警时返回一个空列，不占高度，也不画空态。
- 排序不会改动传入的切片；应用仍按自己的顺序保存报警。
