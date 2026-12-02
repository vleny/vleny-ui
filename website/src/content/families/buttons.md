---
preview: "../../assets/previews/buttons.png"
previewAlt: "按钮预览：动作层级、尺寸阶梯、图标按钮、组合按钮与菜单。"
previewCaption: "按钮：四种层级并排，下面依次是尺寸阶梯、图标按钮与组合按钮。"
leadHtml: "从主操作到破坏性操作，再到图标、选择与组合按钮。示例里 <code>vui</code> 是 <code>github.com/vleny/vleny-ui/ui</code> 的别名，<code>ui</code> 是 MyGo 的 <code>github.com/egoist/mygo/ui</code>。"
noteHtml: "按钮文字都由调用方提供。禁用按钮不画 tooltip；需要说明原因时用 <code>DisabledTip</code>。"
---
## 怎么选

| 场景 | 入口 |
| --- | --- |
| 区域里唯一的主操作 | `PrimaryButton` |
| 常规操作 | `SecondaryButton` |
| 工具栏、标题旁的无边框操作 | `GhostButton`、`SmallGhostButton` |
| 破坏性操作，先问一句 | `DangerButton` 打开 `Confirm` |
| 破坏性操作，点下即执行 | `DangerConfirmButton` |
| 只有图标的操作 | `ActionIcon`；页头用 32 盒子的 `IconButton` |
| 自己管理开合的菜单 | `MenuButton`；自持状态时用 `StyleButton(Menu(...))` |
| 带箭头的选择入口 | `PickerButton`、`PickerButtonMarked` |
| 主动作与相关动作拼在一起 | `SplitButton` |
