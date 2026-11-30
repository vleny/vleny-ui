# Vleny UI

基于 [MyGo](https://github.com/egoist/mygo) 的 Go 原生界面库。提供一套暗色与亮色设计令牌、页面骨架和常用控件；页面、导航结构和业务状态留在调用方。

- 纯 Go：不使用 WebView、JavaScript 或 Python。
- 直接依赖只有 MyGo，不引入应用或领域包。
- 控件结构对齐 WinUI 3 / Fluent 2，空间、配色和动效保留本库的选择。

## 环境与安装

需要 Go 1.27.3+；直接依赖 MyGo v0.10.0+。

模块路径 `github.com/vleny/vleny-ui`，控件包 `github.com/vleny/vleny-ui/ui`（包名 `vlenyui`）；本文示例统一以 `vui` 别名引用：

```sh
go get github.com/vleny/vleny-ui@latest
```

生产使用请 pin 精确版本；当前最新 tag 为 `v0.1.1`。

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

type app struct {
	name string
}

func (a *app) view(c *ui.Context) {
	c.SetTheme(vui.Theme())
	vui.Shell(c, vui.ShellProps{
		TitleBar: &vui.TitleBarProps{Title: a.name},
		Status: func() {
			vui.StatusItem(c, "就绪", "", nil)
			vui.StatusSpacer(c)
			vui.StatusItem(c, "已保存", "", nil)
		},
	}, func() {
		vui.PageHeader(c, vui.PageColumnWidth, "设置", "一行说明", func() {
			vui.PrimaryButton(c, "保存")
		})
		vui.PageColumn(c, func() {
			vui.Section(c, "常规", "", func() {
				vui.Field(c, vui.FieldProps{
					Label:       "名称",
					Description: "显示在标题栏",
				}, func() {
					vui.Input(c, &a.name, vui.InputProps{Placeholder: "输入名称"})
				})
			})
		})
	})
}

func main() {
	a := &app{name: "Vleny"}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:         "示例程序",
			Width:         1100,
			Height:        760,
			TitleBarStyle: mygo.TitleBarHidden,
			Content:       ui.View(a.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```

`c.SetTheme(vui.Theme())` 把库的暗色主题交给 MyGo，`vui.LightTheme()` 是同一套几何与字号的亮色版本。不调用它，MyGo 自带控件仍用系统主题，和本库令牌对不上。

`TitleBarStyle: mygo.TitleBarHidden` 保留系统窗口按钮并让页面铺满窗口；`Shell` 堆叠标题栏、内容区和状态栏，`TitleBar` 画标题栏横条并给按钮留位。使用默认标题栏时 `c.TitleBar().Height == 0`，标题栏不画；`Shell` 和 `TitleBar` 都返回 `false`，依附标题栏的状态要在此时复位。

`PageColumn` 自带滚动和 720 宽的居中列；页头、工具栏等保持在滚动区之外。

换品牌色用 `theme.WithAccent(theme.Dark(), ui.RGB(123, 97, 255))`，它一次派生整套 accent ramp 并同步 `Primary*`、`Info*`，再交给 `theme.Compile`。手改单个 `Accent` 字段会让主按钮、消息条和选中态分成几种颜色。

## 组件画廊

仓库自带一个可运行的组件画廊：按控件家族分页，覆盖全部常用控件，每个控件都可以直接操作。

```sh
go run ./cmd/gallery
```

不打开窗口、只渲染一页 PNG 时，加 `-page` 与 `-png`：

```sh
go run ./cmd/gallery -page data -png gallery-data.png
```

### 在浏览器运行

MyGo 自带 web 后端，画廊也可以直接跑在浏览器里。开发时用 dev 命令：它编译成 WebAssembly，在 `http://localhost:5174` 起静态服务并打开页面，Go 代码变化后自动重编译、刷新：

```sh
go run github.com/egoist/mygo/cmd/mygo@v0.10.0 dev -web ./cmd/gallery
```

端口冲突时加 `-port 5185` 换成别的端口。

构建可部署的静态站：

```sh
go run github.com/egoist/mygo/cmd/mygo@v0.10.0 build -platform web ./cmd/gallery
```

产物在 `cmd/gallery/dist/web/`：`index.html`、`wasm_exec.js` 和约 15 MB 的 `*.wasm`。这是纯静态目录，可以交给任意 Web 服务器；需要保证 `.wasm` 以 `application/wasm` 返回，否则 `WebAssembly.instantiateStreaming` 会拒绝加载，浏览器还需要支持 WebGL 2。部署时建议对 wasm 开启 gzip，传输体积会明显下降。

浏览器里还有几处 MyGo web 后端的限制，画廊已针对它们做了适配：

- 没有应用标题栏，`c.TitleBar().Height` 为 0，`TitleBar` 不绘制；画廊把导航折叠按钮放进工具栏。
- 没有桌面通知、原生文件对话框和全局快捷键。
- 读屏软件读不到画布里的原生 UI。
- 宽度小于 720 时导航折叠成图标轨道，状态栏和工具栏的次要动作也会收起。

画廊是演示程序，不属于库的 API；页面、导航结构和状态都在 `cmd/gallery` 里，正是调用方该做的事（L-004）。

## 工业 HMI 演示

`cmd/plant` 是另一个独立的演示程序：内置 R-101 反应釜单元的仿真，用工业控件和 `bind` 契约搭出一套可操作的 HMI。和画廊一样，它属于演示，不属于库 API。

```sh
go run ./cmd/plant
```

六个页面：

- **总览**：工艺流程图、现场仪表（Gauge、Thermometer、Tank、SevenSegment、LED）、报警横幅与运行摘要。
- **趋势**：每秒采样，支持 1/5/15 分钟窗口；坏值处断线，设定值叠加，纵轴自动量程。
- **控制**：两个回路旋钮与设备开关；写回经 700 ms 设备确认，高温联锁禁用停搅拌器，紧急停止二次确认。
- **报警**：活动列表、单项与全部确认、事件日志，以及可复现的过滤器差压报警。
- **诊断**：测点质量表、通信断开、坏值与不确定注入、写回日志与重置。
- **接入**：适配器骨架，以及把仿真换成真实协议的步骤。

演示自带 250 ms 扫描循环，把读数 `Publish` 进 `bind.Tag`；画面只读缓存快照，过程时间加速 4 倍。断开通信会冻结读数并发布 `Bad`；注入故障可观察控件的置灰与状态点。真实协议只需替换适配器，页面不用改。

单页渲染 PNG：

```sh
go run ./cmd/plant -page trends -png plant-trends.png
```

## 能提供什么

完整 API 见 `go doc` 或 [pkg.go.dev](https://pkg.go.dev/github.com/vleny/vleny-ui/ui)。

| 类别 | 常用入口 |
|---|---|
| 页面骨架 | `Shell`、`TitleBar`、`StatusBar`、`PageHeader`、`PageColumn`、`Toolbar`、`NavPane` |
| 按钮 | `Button`、`PrimaryButton`、`SecondaryButton`、`GhostButton`、`DangerButton`、`IconButton`、`ActionIcon`、`PickerButton`、`SplitButton` |
| 表单 | `Field`、`Input`、`TextArea`、`SearchField`、`DateField`、`Calendar`、`TimeField`、`ColorField`、`NumberField`、`Stepper`、`TokenField`、`Checkbox`、`CheckboxGroup`、`Switch`、`RadioGroup`、`Slider`、`RangeSlider` |
| 选择与浮层 | `Select`、`Combobox`、`Popover`、`Menu`、`MenuButton`、`ContextMenu`、`Dialog`、`Confirm`、`Drawer`、`CommandPalette`、`ToastViewport`、`Tooltip` |
| 导航与展开 | `NavItem`、`NavFoldButton`、`NavAutoFolded`、`Tabs`、`Segmented`、`Collapsible`、`Accordion`、`Tree` |
| 筛选与标签 | `Chip`、`Tag` |
| 展示与反馈 | `Badge`、`Progress`、`Avatar`、`Empty`、`Spinner`、`Skeleton`、`MessageBar`、`MetricCard`、`DataTable`、`DataText`、`TableHeader`、`TableRow`、`TableCell` |
| 布局与文本 | `Section`、`SplitPane`、`Divider`、`ColumnRule`、`NoteLine`、`NoteList`、`Hint`、`RowAction`、`RowPrimary`、`Keycap` |
| 停靠布局 | `Dock`、`DockLayout`、`NewDockTabset`、`NewDockSplit`、`DockBorder`、`DockFloat` |
| 主题与图标 | `Theme()`、`LightTheme()`、`theme.Of(c)`、`Icon(name)`、`IconNames()`、`Lucide(c, ...)` |
| 工业与绑定 | `bind.Tag`、`bind.Source`、`bind.Binding`、`industrial.Gauge`、`Knob`、`LED`、`Tank`、`Thermometer`、`SevenSegment`、`AlarmBanner` |

工业与绑定拆成两个包：`ui/bind` 只定义读数质量、缓存快照与写回契约，`ui/industrial` 只画控件。协议客户端（OPC UA、Modbus、PLC、DAQ）留在库外，由适配器把读数推入 `Tag`。

自定义绘制时，用 `theme.Of(c)` 取当前主题的颜色、字号和圆角（包路径 `github.com/vleny/vleny-ui/theme`）；DIP 度量是包级常量，完整列表以 `go doc` 为准。

## 范围

| 属于本库 | 不属于本库 |
|---|---|
| 设计令牌、主题、字号与间距 | 某个软件的页面与布局 |
| 页面骨架、标题栏/状态栏骨架 | 导航结构与信息架构（IA） |
| 通用控件与只读表格 | 业务状态、项目模型、数据库 |
| 缓存读数、质量与工业读数控件 | 协议客户端、设备连接、报警历史与联锁 |
| 图标集与无障碍约定 | 画布、业务交互、具体工具 |
| 组件结构与可填槽位 | 硬编码的产品名、菜单项、提示文案 |

## 版本

当前处于 `v0.x`，允许破坏性改动，每次在 GitHub Release 里写明变更。消费方 pin 精确版本，不要长期挂 `replace`。

## 图标

`ui/icons/` 来自 [Lucide](https://lucide.dev)，收录一组覆盖界面常用场景的图标，许可证见 `ui/icons/LICENSE`。图标按去扩展名的文件名取用：

```go
vui.Icon("check") // 取 *ui.SVG
```

`Lucide(c, name, size, color)` 直接画在页面上。缺失的图标名是编程错误，会 panic。

`IconNames()` 返回按名称排序的全部图标名，适合做选择器或搜索：

```go
for _, name := range vui.IconNames() {
	// name 可直接交给 Icon、Lucide
}
```

画廊的「图标」页可以按名称搜索全部图标，点击卡片把对应的 `vui.Icon("...")` 代码复制到剪贴板。

## 开发

修改本库见 [docs/DEVELOPMENT.md](docs/DEVELOPMENT.md)。

仓库根目录的 `justfile` 提供常用命令（需要 [just](https://github.com/casey/just)）：

```sh
just check     # gofmt、build、vet、test
just gallery   # 打开组件画廊
just previews  # 重新生成站点预览图
```
