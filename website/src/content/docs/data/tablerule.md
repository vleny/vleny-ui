---
title: "TableRule"
summary: "表格里的一条分隔线。"
kind: "函数"
order: 10
source: "https://github.com/vleny/vleny-ui/blob/main/ui/table.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#TableRule"
---
表格表头与行之间、以及行与行之间的细线。

## 签名

```go title="func" sig
func TableRule(c *ui.Context, color ui.Color)
```

## 用法

```go title="view.go"
vui.TableRule(c, theme.Of(c).BorderHairline)
```
