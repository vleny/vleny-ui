# Vleny UI

Vleny 系列的 MyGo 界面库。提供设计令牌、页面骨架和小组件；页面、导航结构与业务状态留在调用方。

## 与 MyGo 的关系

本库是薄层，不重写 MyGo 的组件：MyGo 提供即时模式 UI 框架（`ui.Context`、布局、绘制、路由、Tester）和控件的行为与无障碍；本库只固定 Vleny 自己的选择——调校后的暗色令牌、字号/间距阶梯、页面骨架、只读表格、消息条、按钮与浮层外观、图标集、窗口上下两条 band。

依赖方向是单向的：**本库不导入任何应用或领域包**，只允许标准库与 MyGo（`dependency_test.go` 守护，L-006）。

## 安装

模块路径 `github.com/vleny/vleny-ui`，包名 `uikit`：

```sh
go get github.com/vleny/vleny-ui@v0.1.0
```

## 用法

```go
import (
	"github.com/egoist/mygo/ui"
	vui "github.com/vleny/vleny-ui"
)

func page(c *ui.Context) {
	vui.PageHeader(c, vui.PageColumnWidth, "标题", "一行说明", func() {
		vui.PrimaryButton(c, "保存")
	})
	vui.PageColumn(c, func() {
		vui.Section(c, "分组", "", func() {
			vui.NoteLine(c, "正文说明")
		})
	})
}
```

外壳给槽位，不替软件决定内容：

```go
drawn := vui.TitleBar(c, vui.TitleBarProps{
	Mark:    mark,          // 产品图标，nil 可省
	Title:   "示例程序",     // 程序名
	Context: projectName,   // 可选第二段身份，如项目名
	Actions: func() { /* 菜单、设置、帮助 */ },
})
if !drawn {
	// 全屏下没有标题栏，依附它的状态要在这里复位
}

vui.StatusBar(c, func() {
	vui.StatusItem(c, "待处理 12", "查看待处理项", openPending)
	vui.StatusSpacer(c)
	vui.StatusItem(c, "已保存 14:32", "", nil)
})
```

## 结构

| 文件 | 内容 |
|---|---|
| `doc.go` | 包说明与边界 |
| `theme/` | 暗色令牌、主题编译、令牌取用与阴影层级 |
| `tokens.go` | 字号/间距/对话框宽度/窗口 band 等尺度常量 |
| `button.go` | 按钮与图标按钮的变体、尺寸和状态色 |
| `field.go` + `input.go` + `textarea.go` | 表单字段与文本输入 |
| `searchfield.go` | 搜索框 |
| `datefield.go` + `timefield.go` | 日期与时间输入 |
| `calendar.go` | 独立月历 |
| `colorfield.go` | 颜色字段与取色浮层 |
| `numberfield.go` | 数值输入与步进器 |
| `tokenfield.go` | 标签输入 |
| `checkbox.go` + `checkboxgroup.go` + `switch.go` + `radio.go` | 复选框、复选组、开关与单选组 |
| `chip.go` + `tag.go` | 可切换胶囊与静态标签 |
| `popover.go` + `select.go` | 锚定浮层与下拉选择 |
| `dialog.go` + `confirm.go` + `toast.go` | 对话框、确认框与提示视口 |
| `drawer.go` | 侧边与底部抽屉 |
| `menu.go` | 菜单、子菜单与菜单按钮 |
| `splitbutton.go` | 主操作与下拉菜单的组合按钮 |
| `contextmenu.go` | 右键菜单 |
| `tabs.go` + `segmented.go` | 标签页与分段控件 |
| `collapsible.go` + `accordion.go` | 折叠与手风琴 |
| `splitpane.go` | 可拖拽分栏 |
| `tree.go` | 树、层级缩进与展开收起 |
| `badge.go` + `progress.go` + `avatar.go` | 徽标、进度与头像 |
| `empty.go` + `spinner.go` + `skeleton.go` | 空态、加载指示与骨架屏 |
| `slider.go` + `rangeslider.go` + `combobox.go` | 滑块、区间滑块与可输入的选择框 |
| `tooltip.go` + `motion.go` + `spring.go` | 提示浮层、缓动曲线与弹簧预设 |
| `widgets.go` | 分隔线、页头、消息条、指标卡、分组、键帽 |
| `layout.go` | 页面列、行内按钮、说明列表 |
| `table.go` | 对话框只读表格与分组标题 |
| `icon.go` + `icons/` | 内嵌 Lucide 图标与取用函数 |
| `shell.go` | 标题栏、状态栏与状态条目 |
| `toolbar.go` | 工具栏 band、键盘漫游与溢出菜单 |
| `navpane.go` | 导航侧栏槽位（条目与分组由调用方构建，不含 IA） |
| `docs/DECISIONS.md` | 为什么这么定，编号被代码注释引用 |

## 属于本库 / 不属于本库

| 属于 | 不属于 |
|---|---|
| 设计令牌、主题、字号与间距 | 某个软件的页面与布局 |
| 页面骨架、标题栏/状态栏骨架 | 导航结构与信息架构（IA） |
| 通用小组件与只读表格 | 业务状态、项目模型、数据库 |
| 图标集与无障碍约定 | 画布、业务交互、具体工具 |
| 组件结构与可填槽位 | 硬编码的产品名、菜单项、提示文案 |

## 设计规则

- **令牌优先**：颜色、圆角、尺寸、字号只来自 `tokens.go` 或 `theme.TokensOf(c)`；组件里不写死十六进制值。
- **不持有状态**：组件不存全局或应用状态，一切经由参数和 `*ui.Context`。
- **不带产品文案**：用户可见字符串由调用方传入，包括无障碍名。库不假设自己只服务中文界面。
- **IA 不进库**：外壳只给槽位；导航项、分组、页面清单由软件决定（L-004）。
- **API 形状**：首参固定 `*ui.Context`；两个以上字段用 `Props` 结构；可选回调接受 `nil`；零值可用。
- **渲染纪律**：渲染函数里不同步解码或读图；可变长列表每项给 `c.Key`；重复 Key 在 Tester 里 panic。
- **注释英文，文档中文**；注释解释为什么，不重复代码。

## 版本与发布

- 当前处于 `v0.x`：允许破坏性改动，每次都在 GitHub Release 里写变更。
- 消费方 pin 精确版本；升级由一个 PR 完成，并跑该软件的完整检查。
- 消费方不要长期挂 `replace`。临时验证可以，合并前去掉，否则又变成「库跟着软件走」。
- 发布流程：`main` 上 `go build ./... && go vet ./... && go test ./...` 通过 → 打 tag `v0.x.y` → `git push origin v0.x.y` → 消费方 `go get`。

## 开发

```sh
go build ./...
go vet ./...
go test ./...
gofmt -l .
```

GitHub Actions 在 push 和 PR 上跑同一组检查（`.github/workflows/ci.yml`）。

提交信息用中文，前缀 `feat:` `fix:` `refactor:` `perf:` `test:` `docs:` `style:` `chore:`。一个 PR 只做一件事。

## 图标

`icons/` 来自 [Lucide](https://lucide.dev)，许可证见 `icons/LICENSE`。新增图标直接放 SVG 文件，`Icon(name)` 以去扩展名的文件名取用；缺失名字是编程错误，会 panic。
