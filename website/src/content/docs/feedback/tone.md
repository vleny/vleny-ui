---
title: "Tone"
summary: "状态含义色：中性、成功、错误、警告与信息。"
entries:
  - "Tone"
order: 0
---

## 用法

状态的含义，徽标、标签、进度条与消息条共用。零值是中性；其它取值复用消息表面的颜色角色，同一种状态在每个标记上读起来一致。

```go title="view.go"
vui.Tag(c, "已连接", vui.TagProps{Tone: vui.ToneSuccess})
vui.Progress(c, 0.4, vui.ProgressProps{Tone: vui.ToneWarning})
```

## 参数

| 取值 | 含义 | 说明 |
| --- | --- | --- |
| ToneNeutral | 中性 | 零值；不携带好坏。 |
| ToneSuccess | 成功 | 完成、通过、已连接。 |
| ToneError | 错误 | 失败、冲突、需要处理。 |
| ToneWarning | 警告 | 可以继续，但有风险。 |
| ToneInfo | 信息 | 提示或参考。 |

## 行为与约束

- 颜色只是强化；文字本身必须说出状态。
- 用常量，不要写整数。集合之外的整数按中性处理，不会 panic。
- 消息条没有“中性”这一档，`ToneNeutral` 在 `MessageBar` 与 `InfoBar` 上画成信息。
