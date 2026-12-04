---
title: "Rating"
summary: "星级评分，点击设置，方向键与 Home / End 调整。"
entries:
  - "Rating"
order: 23
source: "https://github.com/vleny/vleny-ui/blob/main/ui/rating.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Rating"
---

## 用法

一组星星表示 `*value` 分，共 `max` 分。点击星星、方向键、Home / End 与无障碍的 slider 语义由 MyGo 提供；本库把星星重新着色为 WinUI 的角色：选中星用 accent，未选星用次级文字色，悬停时的淡染也随 accent。

```go title="view.go"
vui.Rating(c, &score, 5, vui.RatingProps{Label: "评分"})
```

## 签名

```go title="func" sig
func Rating(c *ui.Context, value *int, max int, p RatingProps) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Label | string | 评分的无障碍名称；空字符串不命名，本库不提供默认文案。 |

## 行为与约束

- 星星、点击、方向键、Home / End、焦点与 slider 角色（范围 0..max）都来自 MyGo。
- 基座用编译主题的 `Warning` 画实心星、`TextMuted` 画空心星，且没有换色钩子；本库因此套一层主题变体：`Warning` 取 accent，`TextMuted` 仍来自次级文字色。
- 再点一次已选中的星会清除评分（归零）。
- `max` 小于等于零画空行，不 panic；`value` 为空指针是编程错误，会 panic。
- 用 `Label` 命名评分。
