---
title: "Reading"
summary: "值、质量与源时间；读取方据此判断回读。"
entries:
  - "Reading"
  - "Quality"
order: 2
source: "https://github.com/vleny/vleny-ui/blob/main/ui/bind/bind.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui/bind#Reading"
---

| 入口 | 用途 |
| --- | --- |
| [`Reading`](#reading) | 值、质量与源时间；读取方据此判断回读。 |
| [`Quality`](#quality) | 读数的可信度：Good、Uncertain、Bad；零值是 Good。 |

## 用法

### Reading

一个值连同质量与源时间。源时间用于判断“写入后是否有更新的回读”，不是界面上的时钟。

```go title="view.go"
r := pressure.Snapshot()
if r.Quality != bind.Good {
    // 界面会自行变淡并标出状态点；这里只决定是否记录或告警。
}
```

### Quality

一次读数有多可信。零值是 `Good`，所以“没有额外说明的读数”默认可用；`Uncertain` 表示可能过期或降级，`Bad` 表示不能当作测量值。

```go title="view.go"
tag.Publish(bind.Reading[float64]{Value: 62, Quality: bind.Uncertain, At: time.Now()})
```

## 签名

### Reading

```go title="type" sig
type Reading[T any] struct {
    Value   T
    Quality Quality
    At      time.Time
}
```

### Quality

```go title="type" sig
type Quality uint8

const (
    Good Quality = iota
    Uncertain
    Bad
)
```

## 参数

### Reading

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Value | T | 读数本体；零值就是类型的零值。 |
| Quality | Quality | 可信度；零值 `Good`。 |
| At | time.Time | 源时间；零值表示未知。 |

### Quality

| 取值 | 含义 | 控件表现 |
| --- | --- | --- |
| `Good` | 新鲜、可用 | 正常填色，弱化无状态点。 |
| `Uncertain` | 可能过期或降级 | 填充向容器色靠拢，右上角画 Warning 色状态点。 |
| `Bad` | 不能作为测量值 | 填充进一步变淡，画 Error 色状态点；指示灯边缘转红。 |

## 行为与约束

### Reading

- 时间由发布方填写，控件不读系统时钟来补。
- `Knob` 用它区分“写入后设备已回读”和“仍是本地草稿”。

### Quality

- 质量只改变呈现，不篡改数值；数值仍是快照里的那个数。
- 颜色不是唯一信号：状态点同时出现，屏幕阅读器读到的仍是范围与数值。
- 应用把设备状态映射到这三档；本库不认识任何协议状态码。
