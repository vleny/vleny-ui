---
title: "Icon"
summary: "按文件名取一枚内嵌 Lucide 图标。"
kind: "函数"
order: 0
source: "https://github.com/vleny/vleny-ui/blob/main/ui/icon.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Icon"
---
按文件名（不带扩展名）取一个内嵌的 Lucide 图标，返回 `*ui.SVG`，可直接交给接受图标的控件，例如 `TagProps.Icon`、`ChipProps.Icon`。第一次取某个名字时解析并缓存；整套图标内嵌在二进制里，缺失的名字是编程错误，会 panic。

## 签名

```go title="func" sig
func Icon(name string) *ui.SVG
```

## 用法

```go title="view.go"
vui.ActionIcon(c, vui.Icon("settings"), vui.ActionIconProps{Title: "设置"})
vui.Tag(c, "已归档", vui.TagProps{Icon: vui.Icon("archive")})
```

- 名字取 Lucide 的文件名，例如 `circle-check`、`chevron-right`、`trash-2`。
- 名字来自代码常量，不是用户输入；做图标选择器时先用 `IconNames` 校验。
- 名字列表在第一次调用时读取目录，不解析任何 SVG；解析按需发生。
