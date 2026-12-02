---
title: "ErrReadOnly"
summary: "Tag 没有写入函数时，Write 返回的哨兵错误。"
kind: "变量"
order: 5
source: "https://github.com/vleny/vleny-ui/blob/main/ui/bind/bind.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui/bind#ErrReadOnly"
---
`Tag.Write` 在 `Send == nil` 时返回的哨兵错误。可写控件通常先用 `Writable` 判断，而不是把写入错误当成正常路径。

## 签名

```go title="var" sig
var ErrReadOnly = errors.New("bind: read-only tag")
```

## 用法

```go title="view.go"
if errors.Is(err, bind.ErrReadOnly) {
    // 控件本应禁用；这里通常是配置错误。
}
```

- 用 `errors.Is` 判断，不要比较错误文本。
- 本库不会把这个错误弹给用户；调用方决定是否提示。
