---
preview: "../../assets/previews/layout.png"
previewAlt: "布局预览：卡片与可拖动的双栏分隔。"
previewCaption: "布局页。卡片有填充、描边与安静三档外观；分栏之间的分隔线可以拖动，双击回到默认比例。"
leadHtml: "页面里的卡片、分隔与分栏，以及一组行内辅助件：键帽、提示与省略文字。它们不带业务含义，只把 MyGo 的布局元素按库的令牌包一层。"
noteHtml: "卡片有填充、描边与安静三档表面，预览由圆角裁剪；细分隔线统一 1 DIP；文本阶梯取 <code>ui</code> 包令牌。辅助件只做视觉，焦点、按键和语义仍由底层控件提供。设置页的行与展开器见<a href=\"/components/settings/\">设置</a>。"
---
## 怎么选

| 场景 | 入口 |
| --- | --- |
| 把一组内容放到独立表面 | `Card` |
| 两个可拖动调整的工作区 | `SplitPane` |
| 区块之间的分隔 | `Divider` |
| 快捷键提示 | `Keycap` |
| 单行说明 | `Hint` |
| 一行放不下、但完整值要可读 | `EllipsisText` |
