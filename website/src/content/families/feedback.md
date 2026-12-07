---
preview: "../../assets/previews/status.png"
previewAlt: "状态与反馈预览：消息条、进度、加载占位与空态。"
previewCaption: "状态与反馈页。四种严重程度共享同一套消息表面。"
leadHtml: "消息条、进度、加载占位、空态与通知。状态色来自同一组消息令牌，同一个严重程度在徽标、消息条和进度条上一致。"
noteHtml: "状态不只靠颜色，文字本身要说出状态。通知的开合由基座管理，库只画它的表面与图标。"
---
## 怎么选

| 场景 | 入口 |
| --- | --- |
| 状态含义色 | `Tone` |
| 用户可关闭的消息 | `InfoBar` |
| 页面或区块级消息 | `MessageBar` |
| 已知比例的进度 | `Progress` |
| 时长未知的工作 | `Spinner` |
| 内容到达前的占位 | `Skeleton`、`SkeletonText` |
| 区域没有内容 | `Empty` |
| 短暂的成功、警告或错误 | `ToastViewport` + `ui.Current().AddToast` |
