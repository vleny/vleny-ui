---
title: "theme.Mix"
summary: "按权重把 a 混向 b，权重按 alpha 计算，和库的悬停与按下状态做法一致。"
entries:
  - "theme.Mix"
order: 4
source: "https://github.com/vleny/vleny-ui/blob/main/theme/theme.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/theme#Mix"
---

## 用法

按权重把 `a` 混向 `b`，权重按 alpha 计算，和库的悬停与按下状态做法一致。`t` 被夹在 `[0,1]`；两者都透明时返回透明。

```go title="view.go"
tk := theme.Of()
edge := theme.Mix(tk.Border, tk.TextPrimary, 0.2)
```

## 签名

```go title="func" sig
func Mix(a, b style.Color, t float32) style.Color
```

## 行为与约束

- 混合按 alpha 加权，半透明颜色不会因直接插值而发灰。
- 按钮、开关与滑块的悬停、按下过渡都用它，两种主题走同一段代码。
