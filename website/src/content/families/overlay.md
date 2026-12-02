---
preview: "../../assets/previews/overlays.png"
previewAlt: "浮层预览：菜单、弹出层、对话框、抽屉与命令面板。"
previewCaption: "浮层。菜单、弹层、对话框、抽屉与命令面板共用一套面板表面。"
leadHtml: "菜单、提示与模态。开合状态由调用方持有；焦点、Escape、点击外部和键盘由 MyGo 提供，库提供面板表面与行样式。"
noteHtml: "开合指针必须非空；<code>Confirm</code> 只在提交的那一帧返回 <code>true</code>。关闭动画由基座负责。下拉选择与可输入的下拉属于表单，见<a href=\"/components/forms/\">表单</a>。"
---
## 怎么选

| 场景 | 入口 |
| --- | --- |
| 锚在控件旁的面板 | `Popover` |
| 指向某个控件的新手引导 | `TeachingTip` |
| 悬停或聚焦时的一行说明 | `Tooltip` |
| 禁用控件的原因（悬停） | `DisabledTip` |
| 菜单、菜单按钮、右键菜单 | `Menu`、`MenuButton`、`ContextMenu` |
| 模态内容 | `Dialog`、`Drawer` |
| 对话框里的带标题区块 | `DialogSection` |
| 需要用户明确回答的问题 | `Confirm` |
| 命令搜索与快速跳转 | `CommandPalette` |
