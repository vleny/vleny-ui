---
title: "Source"
summary: "只读快照、写入与两者合一；控件按需取用。"
entries:
  - "Source / Sink / Binding"
order: 0
source: "https://github.com/vleny/vleny-ui/blob/main/ui/bind/bind.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui/bind#Source"
---

读、写两种能力分开：只读控件只要 `Source`，可写控件才要 `Binding`。这样同一份 `Tag` 可以同时给只读与可写控件使用，也不会逼只读场景实现一个假的写入。

## 用法

```go title="view.go"
// 只读：罐体液位只取快照。
industrial.Tank(c, industrial.TankProps{
    Source: level, Min: 0, Max: 100, Unit: "%", Title: "液位",
})

// 可写：同一份 Tag 也能交给旋钮，只要它有 Send。
industrial.Knob(c, industrial.KnobProps{
    Bind: setpoint, Min: 0, Max: 200, Step: 5, Unit: "°C", Title: "温度设定",
})
```

## 签名

```go title="type" sig
type Source[T any] interface {
    Snapshot() Reading[T]
}

type Sink[T any] interface {
    Write(T) error
}

type Binding[T any] interface {
    Source[T]
    Sink[T]
    Writable() bool
}
```

## 参数

| 方法 | 返回 | 说明 |
| --- | --- | --- |
| `Snapshot()` | `Reading[T]` | 取最新缓存；不得阻塞、不得做 I/O。 |
| `Write(T)` | `error` | 把新值入队给适配器，不等待设备。 |
| `Writable()` | `bool` | `false` 时可写控件画成禁用态。 |

## 行为与约束

- **为什么叫 Snapshot 而不是 Read：**界面每帧都会构建，`Snapshot` 只返回已经缓存的值；真正读设备的是适配器自己的订阅或轮询循环。叫 Read 会诱导在渲染函数里做同步 I/O，卡住整帧。
- `Write` 返回错误时，`Knob` 放弃本地草稿，下一次快照重新成为显示值。
- 自定义实现只需满足这两个方法；不必使用 `Tag`。
