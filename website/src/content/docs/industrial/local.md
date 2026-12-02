---
title: "Local"
summary: "可写的内存 Tag，用于演示、测试与纯界面值。"
kind: "函数"
order: 4
source: "https://github.com/vleny/vleny-ui/blob/main/ui/bind/bind.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui/bind#Local"
---
创建一个可写的内存 `Tag`：写入会立刻以 `Good` 发布回自己。只用于演示、测试和纯界面值，不用于现场数据。

## 签名

```go title="func" sig
func Local[T any](v T) *Tag[T]
```

## 用法

```go title="view.go"
setpoint := bind.Local(90.0) // 演示或测试
industrial.Knob(c, industrial.KnobProps{
    Bind: setpoint, Min: 0, Max: 200, Step: 5, Unit: "°C", Title: "温度设定",
})
```

- 写入立即回读，因此旋钮的草稿在下一帧就被确认。
- 现场数据请用 `NewTag` 或 `SetSend` 给出写入函数的 `Tag`，由适配器负责设备往返。
