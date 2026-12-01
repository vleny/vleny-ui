# Vleny UI

基于 [MyGo](https://github.com/egoist/mygo) 的 Go 原生界面库：暗色与亮色设计令牌、窗口骨架、常用控件和内嵌的 Lucide 图标。页面、导航结构和业务状态留在调用方。

- 纯 Go：不使用 WebView、JavaScript 或 Python。
- 直接依赖只有 MyGo，不引入应用或领域包。
- 控件结构对齐 WinUI 3 / Fluent 2，空间、配色和动效保留本库的选择。
- 令牌集中：颜色、字号、圆角、DIP 度量与动效各有唯一来源，控件不写裸值。

## 安装

需要 Go 1.27.3+ 与 MyGo v0.10.1-0.20261201050417-1272cd35872c+。

```sh
go get github.com/vleny/vleny-ui@latest
```

模块路径 `github.com/vleny/vleny-ui`，控件包 `github.com/vleny/vleny-ui/ui`（包名 `vlenyui`）；本文示例统一以 `vui` 别名引用。生产使用请 pin 精确版本，当前最新 tag 为 `v0.1.1`。

## 快速开始

下面的程序是一个可运行的窗口：设置库的主题，画标题栏、页头、页列和状态栏。

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	vui "github.com/vleny/vleny-ui/ui"
)

func main() {
	name := "Vleny"

	view := func(c *ui.Context) {
		c.SetTheme(vui.Theme())
		vui.Shell(c, vui.ShellProps{
			TitleBar: &vui.TitleBarProps{Title: "示例"},
		}, func() {
			vui.PageHeader(c, vui.PageColumnWidth, "设置", "一行说明", nil)
			vui.PageColumn(c, func() {
				vui.Section(c, "常规", "", func() {
					vui.Field(c, vui.FieldProps{
						Label:       "名称",
						Description: "显示在标题栏",
					}, func() {
						vui.Input(c, &name, vui.InputProps{Placeholder: "输入名称"})
					})
					vui.PrimaryButton(c, "保存")
				})
			})
		})
	}

	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:         "示例程序",
			Width:         1100,
			Height:        760,
			TitleBarStyle: mygo.TitleBarHidden,
			Content:       ui.View(view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```

`c.SetTheme(vui.Theme())` 把库的暗色主题交给 MyGo，`vui.LightTheme()` 是同一套几何与字号的亮色版本；不调用它，MyGo 自带控件仍用系统主题。`TitleBarStyle: mygo.TitleBarHidden` 保留系统窗口按钮并让页面铺满窗口；使用默认标题栏时 `c.TitleBar().Height == 0`，依附标题栏的状态要在此时复位。`PageColumn` 自带滚动和 720 宽的居中列，页头、工具栏等保持在滚动区之外。

## 文档与演示

- **文档站**：<https://ui.vleny.com/> — 每个控件独立成页，含签名、Go 示例、参数表与行为说明。
- **网页版画廊**：<https://ui-gallery.vleny.com/> — 全部常用控件，可直接操作。
- **本地画廊**：`go run ./cmd/gallery`，组件按家族分页；多数控件带参数调试台，改参数即时预览，并可复制当前参数对应的代码。
- **工业 HMI 演示**：`go run ./cmd/plant`，R-101 反应釜仿真，用工业控件和 `bind` 契约搭出可操作的画面。
- **API**：[pkg.go.dev](https://pkg.go.dev/github.com/vleny/vleny-ui/ui) 与 `go doc`。

十三组控件：页面骨架、按钮、表单、浮层与菜单、导航与展开、数据展示、状态与反馈、布局与文本、设置、主题、图标、工业与绑定、停靠布局。工业与绑定拆成 `ui/bind`（读数契约与写回）和 `ui/industrial`（工业控件）两个包，协议客户端留在库外。

换品牌色用 `theme.WithAccent(theme.Dark(), ui.RGB(123, 97, 255))`，它一次派生整套 accent ramp 并同步 `Primary*`、`Info*`，再交给 `theme.Compile`；手改单个 `Accent` 字段会让主按钮、消息条和选中态分成几种颜色。

图标来自 [Lucide](https://lucide.dev)，`vui.Icon("check")` 按去扩展名的文件名取用，`IconNames()` 返回全集；缺失的图标名是编程错误，会 panic。

## 范围

| 属于本库 | 不属于本库 |
|---|---|
| 设计令牌、主题、字号与间距 | 某个软件的页面与布局 |
| 页面骨架、标题栏/状态栏骨架 | 导航结构与信息架构（IA） |
| 通用控件与只读表格 | 业务状态、项目模型、数据库 |
| 缓存读数、质量与工业读数控件 | 协议客户端、设备连接、报警历史与联锁 |
| 图标集与无障碍约定 | 画布、业务交互、具体工具 |

## 版本

当前处于 `v0.x`，允许破坏性改动，每次在 GitHub Release 里写明变更。消费方 pin 精确版本，不要长期挂 `replace`。

## 开发

修改本库见 [docs/DEVELOPMENT.md](docs/DEVELOPMENT.md)；画廊与工业演示的运行、Web 构建和 justfile 命令也写在那里。
