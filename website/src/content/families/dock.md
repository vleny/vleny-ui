---
preview: "../../assets/previews/dock.png"
previewAlt: "停靠布局预览：带标题栏、菜单栏、活动栏与状态栏的轻量代码工作区。"
previewCaption: "停靠布局页：整页变成一个轻量代码工作区，标题栏、菜单栏、活动栏与状态栏齐全；标签可拖出成浮窗，边栏分组可以开合。"
leadHtml: "可拖动的分栏、标签页与浮窗。布局树由调用方持有，库只画它并改写拖放结果；页面清单、标签标题和业务状态都不进库。"
noteHtml: "布局指针为空、非空标签 ID 重复、同一边出现两个边界面板都是编程错误，会 panic；<code>DockDecode</code> 把同样的存档错误变成返回值。默认只构建选中标签的正文，需要保留滚动、焦点和组件内的信号状态时给标签打开 <code>KeepAlive</code>；跨标签组移动与最大化仍会重建其他正文。"
---
## 怎么选

| 场景 | 入口 |
| --- | --- |
| 整个多文档工作区 | `Dock` 加一份 `DockLayout` |
| 左右或上下分栏 | `NewDockSplit` |
| 一组同位置的标签 | `NewDockTabset` 与 `DockTab` |
| 贴边的可收起面板 | `DockBorder` |
| 拖动后留下的浮窗 | `DockFloat` |
| 关闭标签 | `OnClose` 里决定，接受后调 `DockRemoveTab` |
| 把标签弹成独立窗口 | `OnPopout` |
| 保存、恢复与迁移布局 | `DockEncode` / `DockDecode` |
| 多窗口工作台存档与屏幕恢复 | `DockWorkspace` |
| 切换标签时保留正文状态 | `DockTab.KeepAlive` |
| 锁定整个布局 | `DockProps.Locked` |
| 保护主工作区 | `DockNode.Protected` |
| 观察焦点、拖动与生命周期 | `OnFocus` 等 `DockProps` 回调 |
