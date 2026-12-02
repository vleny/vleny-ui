---
title: "Quality"
summary: "读数的可信度：Good、Uncertain、Bad；零值是 Good。"
kind: "类型"
order: 0
source: "https://github.com/vleny/vleny-ui/blob/main/ui/bind/bind.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui/bind#Quality"
---
一次读数有多可信。零值是 `Good`，所以“没有额外说明的读数”默认可用；`Uncertain` 表示可能过期或降级，`Bad` 表示不能当作测量值。

## 签名

```go title="type" sig
type Quality uint8

const (
    Good Quality = iota
    Uncertain
    Bad
)
```

## 用法

```go title="view.go"
tag.Publish(bind.Reading[float64]{Value: 62, Quality: bind.Uncertain, At: time.Now()})
```

## 参数

| 取值 | 含义 | 控件表现 |
| --- | --- | --- |
| `Good` | 新鲜、可用 | 正常填色，弱化无状态点。 |
| `Uncertain` | 可能过期或降级 | 填充向容器色靠拢，右上角画 Warning 色状态点。 |
| `Bad` | 不能作为测量值 | 填充进一步变淡，画 Error 色状态点；指示灯边缘转红。 |

- 质量只改变呈现，不篡改数值；数值仍是快照里的那个数。
- 颜色不是唯一信号：状态点同时出现，屏幕阅读器读到的仍是范围与数值。
- 应用把设备状态映射到这三档；本库不认识任何协议状态码。
