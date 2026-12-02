---
title: "NavSection"
summary: "侧栏里的一个分组。"
kind: "函数"
order: 1
source: "https://github.com/vleny/vleny-ui/blob/main/ui/navpane.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#NavSection"
---
标题下的一个条目分组，`*open` 为真时显示；`nil` 表示保持展开。标题切换、层级语义和第一个分组之后的上间距由 MyGo 提供。

## 签名

```go title="func" sig
func NavSection(c *ui.Context, title string, open *bool, body func()) ui.Element
```

## 用法

```go title="view.go"
vui.NavSection(c, "基础", nil, func() {
	vui.NavItem(c, "overview", "概览", vui.NavItemProps{Selected: &selected, Icon: vui.Icon("star")})
})
vui.NavSection(c, "数据", &dataOpen, func() {
	vui.NavItem(c, "records", "记录", vui.NavItemProps{Selected: &selected, Icon: vui.Icon("list-checks")})
})
```

- 空标题仍保留分组语义；折叠侧栏里传空字符串。
- `body` 为 `nil` 时画空分组，可以先出现分组再添加条目。
