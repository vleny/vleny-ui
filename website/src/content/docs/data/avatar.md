---
title: "Avatar"
summary: "头像或姓名首字母。"
entries:
  - "Avatar"
order: 1
source: "https://github.com/vleny/vleny-ui/blob/main/ui/avatar.go"
api: "https://pkg.go.dev/github.com/vleny/vleny-ui/ui#Avatar"
---

## 用法

画一个名为 `name` 的人或事物：图片裁成圆形，或者姓名首字母叠在 spotlight 填充上。辅助技术看到一张名为 `name` 的图片。

```go title="view.go"
vui.Avatar("Ada Lovelace", nil, vui.AvatarProps{})
vui.Avatar("Grace Hopper", nil, vui.AvatarProps{Size: 40})
```

## 签名

```go title="func" sig
func Avatar[V ui.StringValue](name V, image *ui.Bitmap, p AvatarProps) ui.Element
```

## 参数

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| Size | float32 | 直径（DIP）；零或负数取 `AvatarSize`（32）。 |

## 行为与约束

- 空名称且没有图片时什么都不画，而不是画一个无名的图片节点。
- `name` 可以是字符串、函数、信号、memo 或 async；无障碍名称与首字母随值更新。
- MyGo 的 Avatar 在构建时固定直径、子图大小、首字母字号和名称派生色，返回元素无法替换；库自己组合圆形，以遵循 `Size` 和库的填充与文字令牌。
