---
title: "SearchField"
summary: "带清除与提交语义的搜索框。"
entries:
  - "SearchField"
order: 2
source: "https://github.com/vleny/vleny-ui/blob/main/ui/searchfield.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#SearchField"
---

## 用法

包住 MyGo 的搜索框，编辑 `query`：放大镜、清除按钮、Escape 清空、Enter 提交和搜索语义都在基座；库让盒子和表面与 `Input` 对齐。

```go title="view.go"
vui.SearchField(query, vui.SearchFieldProps{
	Placeholder: "搜索组件",
	Label:       "搜索组件",
})

// The caller filters its own data on input or submit.
if q := query.Get(); q != lastQuery {
	results = filter(q)
	lastQuery = q
}
```

## 签名

```go title="func" sig
func SearchField(query *ui.Signal[string], p SearchFieldProps) *ui.TextInputElement
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Placeholder | string | 查询为空时的提示；空字符串连基座本地化的提示也不画。 |
| Width | float32 | 字段宽度；零值不限制，跟随父布局。 |
| Disabled | bool | 禁止输入、清除按钮和焦点。 |
| Label | string | 无障碍名称，也用于测试查找；空字符串不命名。 |

## 行为与约束

> **已知限制：**可见盒子是 32 高，但里面的无障碍输入只有一行高。MyGo 把内边距和描边放在外层字段上，公开 API 不能调整；点击字段内任意位置（包括内边距）都会聚焦输入。

- Escape 清空、Enter 提交由基座处理，不需要另写键盘代码。
- 占位文字属于调用方。
