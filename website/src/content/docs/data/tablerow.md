---
title: "TableRow"
summary: "按列宽画出一行。"
kind: "函数"
order: 6
source: "https://github.com/vleny/vleny-ui/blob/main/ui/table.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#TableRow"
---
按列宽画一行。`key` 在兄弟行之间唯一，`last` 为真时省掉闭合分隔线。

## 签名

```go title="func" sig
func TableRow(c *ui.Context, key string, cols []TableCol, last bool, cell func(col int))
```

## 用法

```go title="view.go"
for i, f := range files {
	vui.TableRow(c, f.ID, cols, i == len(files)-1, func(col int) {
		switch col {
		case 0:
			vui.TableCell(c, cols[col], f.Name, theme.Of(c).Text)
		default:
			vui.TableCell(c, cols[col], f.Size, theme.Of(c).TextSecondary)
		}
	})
}
```

- 动态列表的每一行都要给唯一的 key；重复 key 是编程错误，增删行也会让状态错位。
