---
title: "Checkbox"
summary: "复选格，可附标签。"
entries:
  - "Checkbox"
order: 15
source: "https://github.com/vleny/vleny-ui/blob/main/ui/checkbox.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Checkbox"
---

切换 `*checked` 的复选格，可带标签；标签为空时只画盒子。指针、Space、焦点和状态由 MyGo 提供。

## 用法

```go title="view.go"
vui.Checkbox(c, &remember, "记住这台设备")

// Disable it and explain why.
vui.DisabledTip(c, "需要管理员权限", func() ui.Element {
	return vui.Checkbox(c, &systemWide, "应用到所有用户").Disabled(true)
})
```

## 签名

```go title="func" sig
func Checkbox(c *ui.Context, checked *bool, label string) ui.Element
```

## 行为与约束

- `checked` 为空指针是编程错误，会 panic。
- 单独的复选格是 Tab 停靠点；一组独立的复选用 `CheckboxGroup`。
- 盒面按 WinUI 的节奏分档：悬停时未选中格提亮底色、边框转 accent，按下再提亮一档并压低边框；已选中格走 `Primary` → `PrimaryHover` → `PrimaryActive`。勾是沿折线画上来的，不是缩放出现。
