---
title: "bind.Tag"
summary: "线程安全的缓存读数：构造、发布、回读，以及内存实现与只读哨兵。"
entries:
  - "bind.Tag"
  - "Local"
  - "ErrReadOnly"
order: 1
source: "https://github.com/vleny/vleny-ui/blob/main/ui/bind/bind.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui/bind#Tag"
---

| 入口 | 用途 |
| --- | --- |
| [`bind.Tag`](#bindtag) | 线程安全的缓存读数，加可选写入函数；零值可用。 |
| [`Local`](#local) | 可写的内存 Tag，用于演示、测试与纯界面值。 |
| [`ErrReadOnly`](#errreadonly) | Tag 没有写入函数时，Write 返回的哨兵错误。 |

## 用法

### bind.Tag

本库自带的绑定实现：一份线程安全的最新读数缓存，加上可选的写入函数。适配器在订阅或轮询循环里 `Publish`，控件在建帧时 `Snapshot`。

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

### Local

创建一个可写的内存 `Tag`：写入会立刻以 `Good` 发布回自己。只用于演示、测试和纯界面值，不用于现场数据。

```go title="view.go"
setpoint := bind.Local(90.0) // 演示或测试
industrial.Knob(c, industrial.KnobProps{
    Bind: setpoint, Min: 0, Max: 200, Step: 5, Unit: "°C", Title: "温度设定",
})
```

### ErrReadOnly

`Tag.Write` 在 `Send == nil` 时返回的哨兵错误。可写控件通常先用 `Writable` 判断，而不是把写入错误当成正常路径。

```go title="view.go"
if errors.Is(err, bind.ErrReadOnly) {
    // 控件本应禁用；这里通常是配置错误。
}
```

## 签名

### bind.Tag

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

### Local

```go title="func" sig
func Local[T any](v T) *Tag[T]
```

### ErrReadOnly

```go title="var" sig
var ErrReadOnly = errors.New("bind: read-only tag")
```

## 参数

### bind.Tag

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

## 行为与约束

### bind.Tag

- **为什么首次发布前是 Bad：**启动阶段零值 0 看起来像一个正常测量。报 `Bad` 让控件置灰，避免把“还没读到”伪装成“读到 0”。
- 传 `*Tag`，不要复制：它含互斥量。零值即可用。
- 写入函数在构造时交给 `NewTag`，也可以之后用 `SetSend` 补上；两者都与 `Write` 用同一把锁，跨 goroutine 调用是安全的。
- `Publish` 只替换缓存，本身不安排重绘；适配器用 `SetNotify(c.Invalidate)` 让轮询线程的新读数及时显示。只靠用户操作驱动的演示可以不设。

### Local

- 写入立即回读，因此旋钮的草稿在下一帧就被确认。
- 现场数据请用 `NewTag` 或 `SetSend` 给出写入函数的 `Tag`，由适配器负责设备往返。

### ErrReadOnly

- 用 `errors.Is` 判断，不要比较错误文本。
- 本库不会把这个错误弹给用户；调用方决定是否提示。
