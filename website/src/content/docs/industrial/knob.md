---
title: "Knob"
summary: "可写旋钮，拖动改草稿、释放写回一次。"
entries:
  - "Knob"
order: 4
source: "https://github.com/vleny/vleny-ui/blob/main/ui/industrial/knob.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui/industrial#Knob"
---

## 用法

可写旋钮：拖动上下（或左右）修改草稿，松手才写入一次；方向键、Home、End 立即步进并写入。只读、未接绑定或 `Disabled` 时画成禁用态。

```go title="view.go"
setpoint := &bind.Tag[float64]{
    Send: func(v float64) error { return client.Write("TT-101.SP", v) },
}
setpoint.PublishValue(90)

industrial.Knob(c, industrial.KnobProps{
    Bind: setpoint, Min: 0, Max: 200, Step: 5,
    Unit: "°C", Title: "温度设定",
})
```

## 签名

```go title="func" sig
func Knob(c *ui.Context, p KnobProps) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Bind | `bind.Binding[float64]` | 读快照、写提交值；`nil` 或只读时禁用。 |
| Min, Max | `float64` | 量程；空或倒置时回退 0..100。 |
| Step | `float64` | 键盘与量化的步长；0 取量程的百分之一。 |
| Unit | `string` | 数值后的单位；空串不画。 |
| Title | `string` | 旋钮上方的标题。 |
| Label | `string` | 无障碍名称；空串回退 `Title`。 |
| Format | `func(float64) string` | 数值文本；`nil` 用最短十进制，返回空串隐藏数字。 |
| Size | `float32` | 旋钮边长（DIP）；0 取 `ui.KnobSize`。 |
| Disabled | `bool` | 阻止拖动与键盘，无需把绑定置空。 |

## 行为与约束

- **草稿与回读：**拖动期间只改本地草稿；写入后不立刻相信设备，直到出现源时间更新的快照。若两秒内没有回读，草稿让位给源值，避免界面永远停在未确认值。
- 写入返回错误时放弃草稿，下一帧显示缓存读数；调用方可以在自己的 `Send` 里记日志或提示。
- 无障碍角色是 slider，带范围、当前值与步长；键盘在点击或 Tab 聚焦后生效。
- 旋钮只发一个数字，不负责单位换算、权限或联锁；这些留在应用或适配器。
