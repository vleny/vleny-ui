---
title: "Switch"
summary: "无可见标签的开关。"
entries:
  - "Switch"
order: 17
source: "https://github.com/vleny/vleny-ui/blob/main/ui/switch.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Switch"
---

切换 `*on` 的开关，没有可见标签。用返回元素的 `Label` 命名，或放进带标签的 `Field`。

## 用法

```go title="view.go"
vui.Switch(c, &autoSave).Label("自动保存")
```

## 签名

```go title="func" sig
func Switch(c *ui.Context, on *bool) ui.Element
```

## 行为与约束

- `on` 为空指针是编程错误，会 panic。
- 轨道 36×20，旋钮 16，高度和复选格一致，所以同一行里的控件保持一条线。
- 悬停时轨道提亮、Handle 放大；按下时 Handle 向轨道中间拉伸，切换后回落。基座目前只响应点击，不提供拖动切换。
