---
title: "Reading"
summary: "值、质量与源时间；读取方据此判断回读。"
kind: "类型"
order: 1
source: "https://github.com/vleny/vleny-ui/blob/main/ui/bind/bind.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui/bind#Reading"
---
一个值连同质量与源时间。源时间用于判断“写入后是否有更新的回读”，不是界面上的时钟。

## 签名

```go title="type" sig
type Reading[T any] struct {
    Value   T
    Quality Quality
    At      time.Time
}
```

## 用法

```go title="view.go"
r := pressure.Snapshot()
if r.Quality != bind.Good {
    // 界面会自行变淡并标出状态点；这里只决定是否记录或告警。
}
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Value | T | 读数本体；零值就是类型的零值。 |
| Quality | Quality | 可信度；零值 `Good`。 |
| At | time.Time | 源时间；零值表示未知。 |

- 时间由发布方填写，控件不读系统时钟来补。
- `Knob` 用它区分“写入后设备已回读”和“仍是本地草稿”。
