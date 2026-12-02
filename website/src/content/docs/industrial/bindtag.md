---
title: "bind.Tag"
summary: "线程安全的缓存读数，加可选写入函数；零值可用。"
kind: "类型"
order: 3
source: "https://github.com/vleny/vleny-ui/blob/main/ui/bind/bind.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui/bind#Tag"
---
本库自带的绑定实现：一份线程安全的最新读数缓存，加上可选的写入函数。适配器在订阅或轮询循环里 `Publish`，控件在建帧时 `Snapshot`。

## 签名

```go title="type" sig
type Tag[T any] struct {
    Name string
    Unit string
    // 含互斥量，未导出字段从略
}

func NewTag[T any](send func(T) error) *Tag[T]
func (t *Tag[T]) SetSend(send func(T) error)
func (t *Tag[T]) SetNotify(notify func())
func (t *Tag[T]) Publish(r Reading[T])
func (t *Tag[T]) PublishValue(v T)
func (t *Tag[T]) Snapshot() Reading[T]
func (t *Tag[T]) Write(v T) error
func (t *Tag[T]) Writable() bool
```

## 用法

```go title="plant.go"
// 适配器循环：把设备读数推入缓存，并安排下一帧。
level.SetNotify(c.Invalidate) // c 是应用保存的 *ui.Context
level.Publish(bind.Reading[float64]{
    Value: 62, Quality: bind.Good, At: time.Now(),
})

// 视图：每帧只取缓存。
industrial.Tank(c, industrial.TankProps{
    Source: level, Min: 0, Max: 100, Unit: "%", Title: "液位",
})
```

## 参数

| 成员 | 类型 | 说明 |
| --- | --- | --- |
| Name | `string` | 给应用自己的点位标注；控件不读。 |
| Unit | `string` | 给应用自己的单位标注；可见单位仍由 Props 传入。 |
| `NewTag` | `func(send) *Tag[T]` | 构造时给出写入函数；`nil` 表示只读。 |
| `SetSend` | `func(func(T) error)` | 替换写入函数；`nil` 使标签只读。任意 goroutine 可调用。 |
| `SetNotify` | `func(func())` | 设置每次发布后的回调，用于安排下一帧；`nil` 不通知。任意 goroutine 可调用。 |
| `Publish` | `func(Reading[T])` | 替换缓存；任意 goroutine 可调用。 |
| `PublishValue` | `func(T)` | 以 `Good` 和当前时间发布一个值。 |
| `Snapshot` | `func() Reading[T]` | 读缓存；从未发布时返回 `Bad`。 |
| `Write` | `func(T) error` | 调用当前写入函数；没有写入函数时返回 `ErrReadOnly`。 |
| `Writable` | `func() bool` | 是否设置了写入函数。 |

- **为什么首次发布前是 Bad：**启动阶段零值 0 看起来像一个正常测量。报 `Bad` 让控件置灰，避免把“还没读到”伪装成“读到 0”。
- 传 `*Tag`，不要复制：它含互斥量。零值即可用。
- 写入函数在构造时交给 `NewTag`，也可以之后用 `SetSend` 补上；两者都与 `Write` 用同一把锁，跨 goroutine 调用是安全的。
- `Publish` 只替换缓存，本身不安排重绘；适配器用 `SetNotify(c.Invalidate)` 让轮询线程的新读数及时显示。只靠用户操作驱动的演示可以不设。
