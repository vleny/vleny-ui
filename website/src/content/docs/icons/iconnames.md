---
title: "IconNames"
summary: "按名称排序列出全部图标。"
kind: "函数"
order: 1
source: "https://github.com/vleny/vleny-ui/blob/main/ui/icon.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#IconNames"
---
返回全部内嵌图标名，按字母排序，供选择器或搜索框使用。返回的是新副本，改它不会影响图标集合。

## 签名

```go title="func" sig
func IconNames() []string
```

## 用法

```go title="view.go"
for _, name := range vui.IconNames() {
	if !strings.Contains(name, query) {
		continue
	}
	vui.Chip(c, name, vui.ChipProps{Icon: vui.Icon(name)})
}
```

- 返回顺序稳定，适合直接做列表或索引。
- 只读名字不解析 SVG，列一整套图标也不会付出解析成本。
