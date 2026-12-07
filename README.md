# Vleny UI

基于 [MyGo](https://github.com/egoist/mygo) 的 Go 原生界面库：暗色与亮色设计令牌、窗口骨架、常用控件和内嵌的 Lucide 图标。页面、导航结构和业务状态留在调用方。

- 纯 Go：不使用 WebView、JavaScript 或 Python。
- 直接依赖只有 MyGo，不引入应用或领域包。
- 控件结构对齐 WinUI 3 / Fluent 2，空间、配色和动效保留本库的选择。
- 令牌集中：颜色、字号、圆角、DIP 度量与动效各有唯一来源，控件不写裸值。

## 安装

需要 Go 1.27.3+ 与 MyGo v1.0.0-beta.5+。

```sh
go get github.com/vleny/vleny-ui@latest
```

模块路径 `github.com/vleny/vleny-ui`，控件包 `github.com/vleny/vleny-ui/ui`（包名 `vlenyui`）；本文示例统一以 `vui` 别名引用。生产使用请 pin 精确版本，当前最新 tag 为 `v0.3.0`。

## 快速开始

下面的程序是一个可运行的窗口：应用库的主题，画标题栏、页面内容与状态栏。

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	vui "github.com/vleny/vleny-ui/ui"
	"github.com/vleny/vleny-ui/theme"
)

func main() {
	name := ui.NewSignal("Vleny")

	view := func() {
		theme.Apply(theme.Dark())
		vui.Shell(vui.ShellProps{
			TitleBar: &vui.TitleBarProps{Title: "示例"},
		}, func() {
			ui.Column().Style(style.Padding(vui.PageSidePadding), style.Gap(24)).Children(func() {
				vui.Field(vui.FieldProps{
					Label:       "名称",
					Description: "显示在标题栏",
				}, func() {
					vui.Input(name, vui.InputProps{Placeholder: "输入名称"})
				})
				vui.PrimaryButton("保存").OnClick(func() {
					save(name.Get())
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

`theme.Apply(theme.Dark())` 把令牌主题交给 MyGo，并让原生控件与库角色读同一份令牌；`theme.FollowSystem()` 改为跟随系统明暗。二者都在视图、handler 或 effect 里调用。`vui.Theme()` / `vui.LightTheme()` 仍可直接交给 `ui.Current().SetTheme`，运行时切换优先用 `theme.Apply`。`TitleBarStyle: mygo.TitleBarHidden` 保留系统窗口按钮并让页面铺满窗口；使用默认标题栏时 `ui.Current().TitleBar().Get().Height == 0`，依附标题栏的状态要在此时复位。库只提供外壳槽位；页面标题、正文列与滚动由应用自己排版，需要对齐时取 `vui.PageColumnWidth` 等度量令牌。`ui.View(view)` 的视图函数只运行一次，状态放在信号里、由绑定跟随。

## API 形态

- 视图是 `func()`，只在窗口打开时运行一次；状态放 `*ui.Signal`，状态分支与列表用 `Show` / `For` / `Dynamic`，不要用普通 `if` / `for` 等待更新。
- 文本与标签参数用 `ui.StringValue`：字符串、函数、信号、memo 或 async 都可以直接传给 `Button`、`StyleButton` 与预设按钮、`Badge`、`Tag`、`Chip`、`Avatar`；`Progress` 的数值用 `ui.FloatValue`。
- 选项列表用 `ui.ListValue`：`Select`、`Combobox`、`Autocomplete`、`TokenField` 接受切片、函数、信号、memo 或 async 列表，弹出层自动跟随变化。
- 单选与开关用 `*ui.Signal`，多选集合用 `*ui.Set[T]`。
- `Input`、`TextArea`、`SplitPane` 返回 MyGo 的类型化元素，可继续调用基座方法；`ColumnRule`、`StatusBar`、`DialogSection` 与静态表格 helper 返回根元素。
- 组件颜色读 `theme` 的包级角色（如 `theme.SurfaceRaised`、`theme.TextPrimary`、`theme.Success`）；明暗切换时角色在绘制中解析，不需要重建外壳。

侧栏用 parts 模型：先取 `*NavPaneParts`，再在 `Root.Children` 里建条目与分组。

```go
selected := ui.NewSignal("overview")
nav := vui.NavPane(selected, vui.NavPaneProps{Label: "主导航"})
nav.Root.Children(func() {
	nav.Section("基础", nil, func() {
		nav.Item("overview", "概览", vui.NavItemProps{Icon: vui.Icon("star")})
		nav.Item("settings", "设置", vui.NavItemProps{Icon: vui.Icon("settings")})
	})
})
```

## 文档与演示

- **文档站**：<https://ui.vleny.com/> — 按概念分页，一个控件连同兄弟形态与薄封装一页，含用法、签名、参数与行为说明。
- **网页版画廊**：<https://ui-gallery.vleny.com/> — 全部常用控件，可直接操作。
- **本地画廊**：`go run ./cmd/gallery`，组件按家族分页；多数控件带参数调试台，改参数即时预览，并可复制当前参数对应的代码。
- **API**：[pkg.go.dev](https://pkg.go.dev/github.com/vleny/vleny-ui/ui) 与 `go doc`。

十三组控件：页面骨架、按钮、表单、浮层与菜单、导航与展开、数据展示、状态与反馈、布局与文本、节点图、设置、主题、图标、停靠布局。节点图的模型在 `ui/graph`：不依赖界面，可单独保存、校验、迁移与执行。

换品牌色用 `theme.WithAccent(theme.Dark(), style.RGB(123, 97, 255))`，它一次派生整套 accent ramp 并同步 `Primary*`、`Info*`，再交给 `theme.Apply`（主题构建期则 `theme.Compile`）；手改单个 `Accent` 字段会让主按钮、消息条和选中态分成几种颜色。组件样式读 `theme` 的包级角色；静态角色表达不了的自定义颜色在 `theme.Dynamic` 里按主题重算，`Draw` / `DrawOver` 里用 `theme.OfPainter`。

图标来自 [Lucide](https://lucide.dev)，`vui.Icon("check")` 按去扩展名的文件名取用，`IconNames()` 返回全集；缺失的图标名是编程错误，会 panic。

## 范围

| 属于本库 | 不属于本库 |
|---|---|
| 设计令牌、主题、字号与间距 | 某个软件的页面与布局 |
| 页面骨架、标题栏/状态栏骨架 | 导航结构与信息架构（IA） |
| 通用控件、数据表与节点图画布 | 业务状态、项目模型、数据库 |
| 图标集与无障碍约定 | 具体节点类型、执行引擎与工具 |

## 版本

当前处于 `v0.x`，允许破坏性改动，每次在 GitHub Release 里写明变更。消费方 pin 精确版本，不要长期挂 `replace`。

## 开发

修改本库见 [docs/DEVELOPMENT.md](docs/DEVELOPMENT.md)；画廊的运行、Web 构建和 justfile 命令也写在那里。
