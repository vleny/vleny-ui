---
preview: "../../assets/previews/overview.png"
previewAlt: "窗口预览：自绘标题栏、导航侧栏、页面标题、指令带与状态带围出的完整窗口。"
previewCaption: "完整窗口由这几个控件搭成。"
leadHtml: "窗口横条、指令带与状态带。每个槽位都由调用方填；全屏时没有自绘标题栏。页面标题与正文列属于应用的页面结构，库只给槽位。"
noteHtml: "全屏窗口没有自绘标题栏：<code>ui.Current().TitleBar().Get().Height == 0</code>，<code>TitleBar</code> 与 <code>Shell</code> 返回 <code>false</code>。"
---
## 怎么选

| 场景 | 入口 |
| --- | --- |
| 一次叠出整个窗口外壳 | `Shell` |
| 只画程序自绘的窗口横条 | `TitleBar` |
| 浮层要避开窗口按钮 | `TitleBarRoom` |
| 页面上的指令带 | `Toolbar` |
| 底部状态带 | `StatusBar` + `StatusLeading` / `StatusTrailing` + `StatusItem` |
