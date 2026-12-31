package main

import (
	"strings"

	vui "github.com/vleny/vleny-ui/ui"
)

// pageDef is one family of the gallery. A page with parts is a family whose
// sidebar section holds one row per component; a page without parts is a
// single destination of its own. The kit keeps no navigation model, so this
// file owns the families, their order, their icons and their names.
type pageDef struct {
	id, label, title, subtitle, icon string
	// draw builds a page without parts. A page with parts leaves it nil and
	// draws part by part.
	draw func(*gallery)
	// action builds the trailing control of the page header.
	action func(*gallery)
	// immersive draws the page with a window frame of its own instead of
	// inside the gallery's title bar, navigation, toolbar and status bands.
	immersive bool
	// parts are the components the page shows, in the order the sidebar
	// lists them and the page draws them.
	parts []partDef
}

// partDef is one component of a family: a sidebar row and the block it jumps
// to. The label is the row's name and the block's title; the note is the
// quiet line beside the title.
type partDef struct {
	id, label, note, icon string
	// plain leaves the sample on the page surface instead of putting it on
	// a specimen panel, for a block that already is a surface of its own.
	plain bool
	body  func(*gallery)
}

// pages is the gallery's information architecture. The order follows the
// path of a reader: start here, then actions, then the controls that take
// values, then the ways to move around, then the data shown back.
var pages = []pageDef{
	{
		id: "overview", label: "概览", title: "概览",
		subtitle: "Vleny UI 的组件画廊：按家族分页，所有控件都可以直接操作。",
		icon:     "house", draw: drawOverview,
		action: func(g *gallery) {
			vui.PrimaryButton("打开命令面板").OnClick(g.openPalette)
		},
	},
	{
		id: "page", label: "页面骨架", title: "页面骨架",
		subtitle: "命令栏把 primary 与 secondary 命令组织在一条带上，状态栏承接窗口底部的全局与上下文状态。",
		icon:     "panel-top",
		parts: []partDef{
			{id: "page/commandbar", label: "命令栏", note: "图标、标签、切换、菜单与尾部溢出。", icon: "panel-top", body: drawCommandBar},
			{id: "page/statusbar", label: "状态栏", note: "前缘与后缘分组的条目、图标、色调、进度、紧凑形态与禁用。", icon: "panel-bottom", body: drawStatusBar},
		},
	},
	{
		id: "buttons", label: "按钮", title: "按钮",
		subtitle: "动作的层级、尺寸、图标与组合形态。",
		icon:     "square",
		parts: []partDef{
			{id: "buttons/button", label: "基础按钮", note: "层级、尺寸、状态与危险动作。", icon: "square", body: drawButtons},
			{id: "buttons/icon", label: "图标按钮", note: "三种表面、三种尺寸，以及页面头的 32 盒子。", icon: "images", body: drawIconButtons},
			{id: "buttons/combo", label: "组合按钮", note: "拆分按钮、菜单按钮与筛选按钮。", icon: "ellipsis", body: drawComboButtons},
			{id: "buttons/toggle", label: "切换按钮", note: "按下后保持按下状态，再点一次松开。", icon: "toggle-left", body: drawToggleButton},
		},
	},
	{
		id: "icons", label: "图标", title: "图标",
		subtitle: "内嵌的 Lucide 常用集合，搜索后点击卡片复制代码。",
		icon:     "sparkles", draw: drawIcons,
	},
	{
		id: "inputs", label: "文本输入", title: "文本输入",
		subtitle: "字段、输入框、搜索、数字、令牌与颜色。",
		icon:     "list-checks",
		parts: []partDef{
			{id: "inputs/input", label: "输入框", note: "字段提供标签、说明、错误行与只读态。", icon: "pencil-line", body: drawInput},
			{id: "inputs/password", label: "密码框", note: "输入内容被遮蔽。", icon: "lock", body: drawPassword},
			{id: "inputs/textarea", label: "文本域", note: "多行文本按内容增长。", icon: "file-text", body: drawTextArea},
			{id: "inputs/search", label: "搜索框", note: "Escape 清除，Enter 提交。", icon: "search", body: drawSearch},
			{id: "inputs/number", label: "数字输入", note: "输入、按钮与键盘共用同一份值。", icon: "arrow-up-down", body: drawNumber},
			{id: "inputs/decimal", label: "小数输入", note: "精确小数，按步长的位数书写。", icon: "dollar-sign", body: drawDecimal},
			{id: "inputs/stepper", label: "步进器", note: "按住箭头连续步进。", icon: "chevrons-up-down", body: drawStepper},
			{id: "inputs/scrub", label: "拖动调值", note: "按住数值左右拖动改值，像设计软件。", icon: "move", body: drawScrub},
			{id: "inputs/token", label: "令牌输入", note: "按 Enter 或逗号添加，按 Backspace 删除。", icon: "tags", body: drawToken},
			{id: "inputs/shortcut", label: "快捷键录制", note: "点击后录制组合键，支持两段序列、清除与冲突提示。", icon: "key", body: drawShortcut},
			{id: "inputs/color", label: "颜色字段", note: "自绘取色器，多格式、色板与对比度提示。", icon: "pipette", body: drawColor},
			{id: "inputs/texthelp", label: "文本辅助", note: "省略、提示、说明、列表与快捷键。", icon: "circle-help", body: drawTextHelp},
		},
	},
	{
		id: "choices", label: "选择控件", title: "选择控件",
		subtitle: "复选框、单选、开关、滑块、胶囊与分段。",
		icon:     "circle-check",
		parts: []partDef{
			{id: "choices/checkbox", label: "复选框", note: "单个复选框各自一个 Tab 停靠点。", icon: "circle-check", body: drawCheckbox},
			{id: "choices/checkboxstate", label: "三态复选框", note: "全选框的三种状态：未选、已选与部分选中。", icon: "circle-minus", body: drawCheckboxState},
			{id: "choices/radio", label: "单选", note: "单选组是一个 Tab 停靠点，箭头切换。", icon: "target", body: drawRadio},
			{id: "choices/switch", label: "开关", note: "即时切换的设置项，标签由调用方给出。", icon: "toggle-right", body: drawSwitch},
			{id: "choices/slider", label: "滑块", note: "连续值拖动，键盘也能微调。", icon: "sliders-horizontal", body: drawSlider},
			{id: "choices/sliderticks", label: "带刻度滑块", note: "按步长在轨道下方画刻度。", icon: "ruler", body: drawSliderTicks},
			{id: "choices/range", label: "区间滑块", note: "两个手柄共享一条轨道与刻度。", icon: "sliders-vertical", body: drawRangeSlider},
			{id: "choices/chip", label: "胶囊", note: "可切换筛选；选中状态由调用方持有。", icon: "tag", body: drawChip},
			{id: "choices/segmented", label: "分段", note: "在同一行里切换视图，箭头也能移动。", icon: "puzzle", body: drawSegmented},
			{id: "choices/rating", label: "评分", note: "点击星星设置，再点一次清除。", icon: "star", body: drawRating},
		},
	},
	{
		id: "pickers", label: "选择器", title: "选择器",
		subtitle: "下拉、组合、日期、时间与月历。",
		icon:     "chevron-down",
		parts: []partDef{
			{id: "pickers/select", label: "下拉选择", note: "点击触发弹层，选项可以禁用。", icon: "chevron-down", body: drawSelect},
			{id: "pickers/combobox", label: "组合框", note: "输入即筛选选项。", icon: "filter", body: drawCombobox},
			{id: "pickers/autocomplete", label: "自动完成", note: "输入时在下方给出建议。", icon: "wand-sparkles", body: drawAutocomplete},
			{id: "pickers/date", label: "日期字段", note: "区域格式显示，日历用本库浮层，指针打开不抢焦点。", icon: "calendar-days", body: drawDateField},
			{id: "pickers/time", label: "时间字段", note: "写回保留时间与位置。", icon: "clock", body: drawTimeField},
			{id: "pickers/calendar", label: "月历", note: "独立月历带面板，方向键在日期间移动。", icon: "calendar", body: drawCalendar},
		},
	},
	{
		id: "navigation", label: "导航与展开", title: "导航与展开",
		subtitle: "面包屑、标签页、折叠、树与侧栏骨架。",
		icon:     "panel-left-close",
		parts: []partDef{
			{id: "navigation/breadcrumb", label: "面包屑", note: "长路径折进省略号，点击上层写回下标。", icon: "chevron-right", body: drawBreadcrumbBar},
			{id: "navigation/tabs", label: "标签页", note: "一个 Tab 停靠点，箭头与 Home/End 在其中移动。", icon: "folder", body: drawTabs},
			{id: "navigation/collapsible", label: "折叠面板", note: "Collapsible 与 Accordion 共用触发器与面板。", icon: "panel-bottom", body: drawCollapsible},
			{id: "navigation/expander", label: "展开器", note: "卡片式展开：整行标题开合，可向下或向上。", icon: "chevrons-up-down", body: drawExpander},
			{id: "navigation/tree", label: "树", note: "分支靠 Open 指针识别，选择写回 selected。", icon: "git-branch", body: drawTree},
			{id: "navigation/sidenav", label: "侧栏骨架", note: "NavPane 只固定宽度、内边距、表面与高度。", icon: "panel-left-close", plain: true, body: drawSideNav},
		},
	},
	{
		id: "overlays", label: "浮层", title: "浮层与菜单",
		subtitle: "菜单、弹出层、对话框、抽屉、命令面板与通知。",
		icon:     "layers",
		parts: []partDef{
			{id: "overlays/dialog", label: "对话框", note: "遮罩、焦点陷阱与 Escape 都由基座负责。", icon: "message-square", body: drawDialog},
			{id: "overlays/drawer", label: "抽屉", note: "沿用对话框的遮罩与焦点，从侧边滑入。", icon: "panel-right", body: drawDrawer},
			{id: "overlays/menu", label: "菜单", note: "支持快捷键、复选、分隔、子菜单与危险色。", icon: "menu", body: drawMenu},
			{id: "overlays/popover", label: "弹出层", note: "定位与关闭交给基座。", icon: "message-circle", body: drawPopover},
			{id: "overlays/teachingtip", label: "教学提示", note: "尾部指向目标，翻到另一侧时跟着转。", icon: "lightbulb", body: drawTeachingTip},
			{id: "overlays/tooltip", label: "提示", note: "由指针或焦点触发。", icon: "info", body: drawTooltip},
			{id: "overlays/palette", label: "命令面板", note: "查询、光标与开关由调用方持有。", icon: "terminal", body: drawPaletteDemo},
			{id: "overlays/toast", label: "通知", note: "类型决定色调与图标，关闭按钮由调用方命名。", icon: "bell", body: drawToastDemo},
		},
	},
	{
		id: "data", label: "数据展示", title: "数据展示",
		subtitle: "徽标、标签、头像、指标与表格。",
		icon:     "chart-no-axes-column",
		parts: []partDef{
			{id: "data/badge", label: "徽标", note: "短状态词，五种色调共用同一形状。", icon: "flag", body: drawBadges},
			{id: "data/tag", label: "标签", note: "静态分类；可移除的标签把动作交回调用方。", icon: "bookmark", body: drawTags},
			{id: "data/avatar", label: "头像", note: "图片缺省时显示姓名首字母。", icon: "user", body: drawAvatars},
			{id: "data/metric", label: "指标卡", note: "一个数字与它的上下文。", icon: "chart-line", body: drawMetrics},
			{id: "data/chart", label: "图表", note: "无外观坐标系之上只补色阶、刻度与十字浮层，文案都由调用方给。", icon: "chart-no-axes-column", body: drawCharts},
			{id: "data/table", label: "只读表格", note: "对话框与报告里的静态表格。", icon: "clipboard", body: drawReadonlyTable},
			{id: "data/datatable", label: "数据表格", note: "列可以拖动调整宽度，选中的行由调用方记录。", icon: "layout-list", body: drawDataTable},
			{id: "data/list", label: "列表", note: "只构建视口内的行，行内容与选择状态都由调用方给出。", icon: "list", body: drawListView},
			{id: "data/grid", label: "网格视图", note: "按最小列宽自动分列，只构建可见的项。", icon: "layout-grid", body: drawGridView},
		},
	},
	{
		id: "status", label: "状态与反馈", title: "状态与反馈",
		subtitle: "消息条、进度、加载占位与空态。",
		icon:     "activity",
		parts: []partDef{
			{id: "status/message", label: "消息条", note: "同一严重程度在库的每一页都读同一种颜色。", icon: "megaphone", body: drawMessages},
			{id: "status/progress", label: "进度", note: "确定进度条按色调取前景色，名称由调用方提供。", icon: "trending-up", body: drawProgress},
			{id: "status/loading", label: "加载与占位", note: "循环动画只有 Spinner；骨架是静态填充。", icon: "refresh-cw", body: drawLoading},
			{id: "status/empty", label: "空态", note: "图标、标题、说明与动作都来自调用方。", icon: "package", body: drawEmpty},
		},
	},
	{
		id: "layout", label: "布局与文本", title: "布局与文本",
		subtitle: "页面区块、卡片、分隔与分栏；文字辅助件在文本输入页。",
		icon:     "layout-list",
		parts: []partDef{
			{id: "layout/card", label: "卡片", note: "预览、头部操作、元信息、正文与分栏页脚；可整卡点击。", icon: "credit-card", body: drawCards},
			{id: "layout/split", label: "分栏", note: "分隔线可以拖动，方向与单位由调用方选择。", icon: "grip-vertical", plain: true, body: drawSplit},
			{id: "layout/divider", label: "分隔", note: "Divider 横贯，ColumnRule 只在动作之间。", icon: "minus", body: drawDividers},
		},
	},
	{
		id: "graph", label: "节点编辑器", title: "节点编辑器",
		subtitle: "同一块画布承载不同领域的图：作业流水线、家庭网络与 ComfyUI 风格的文生图工作流都由宿主数据驱动，画布负责命中、选择与缩放。",
		icon:     "git-branch",
		parts: []partDef{
			{id: "graph/workflow", label: "工作流图", note: "GitHub Actions 的作业依赖与运行状态。", icon: "workflow", plain: true, body: drawWorkflowGraph},
			{id: "graph/network", label: "网络拓扑", note: "家庭网络的设备、链路与流动的数据。", icon: "wifi", plain: true, body: drawNetworkTopology},
			{id: "graph/comfy", label: "ComfyUI 工作流", note: "类型端口、彩色连线、紧凑参数行与排队高亮。", icon: "sparkles", plain: true, body: drawComfyGraph},
			{id: "graph/compact", label: "紧凑参数节点", note: "24 高值行、标签不接指针，完整控件收进浮层。", icon: "sliders-horizontal", plain: true, body: drawCompactGraph},
			{id: "graph/iiot", label: "工业物联网", note: "高密度端口、异构节点、类型端口与三种模拟场景。", icon: "cpu", plain: true, body: drawIIoTGraph},
		},
	},
	{
		id: "theme", label: "主题", title: "主题",
		subtitle: "字体阶梯、调色板与设计令牌。",
		icon:     "palette",
		parts: []partDef{
			{id: "theme/type", label: "字体阶梯", note: "每一档都是 theme/scale.go 里的一对字号与行高。", icon: "book-open", body: drawTypeScale},
			{id: "theme/palette", label: "调色板", note: "颜色只来自 theme/tokens.go，表面四级、边框三档。", icon: "palette", body: drawPaletteSheet},
			{id: "theme/roles", label: "主题角色", note: "编译主题的每个字段取哪个令牌，以及它在原生控件与本库封装上的样子。", icon: "layers", body: drawThemeRoles},
		},
	},
	{
		id: "settings", label: "设置", title: "设置",
		subtitle: "设置页的一行与可折起的一组行。",
		icon:     "settings",
		parts: []partDef{
			{id: "settings/card", label: "设置卡片", note: "设置页的一行：标题、说明与右侧控件；展开器把一组行折起来。", icon: "settings", body: drawSettings},
		},
	},
	{
		id: "dock", label: "停靠布局", title: "停靠布局",
		subtitle: "用停靠树搭一个轻量代码工作区：文件树、编辑器、终端与大纲都是同一棵树上的标签。",
		icon:     "layout-dashboard", immersive: true, draw: drawDock,
	},
}

// selection returns the page and the part a sidebar ID names. A page without
// parts returns a nil part; an unknown ID falls back to the overview, as a
// stale link should.
func selection(id string) (pageDef, *partDef) {
	for _, p := range pages {
		if p.id == id {
			return p, nil
		}
		for i := range p.parts {
			if p.parts[i].id == id {
				return p, &p.parts[i]
			}
		}
	}
	return pages[0], nil
}

// firstSelection is the row a page opens on: its first component, or the
// page itself when it has none.
func firstSelection(p pageDef) string {
	if len(p.parts) > 0 {
		return p.parts[0].id
	}
	return p.id
}

// selectedLabel names the row the pane has chosen, for the toolbar and the
// status bar. A component keeps its own name; the family shows in the page
// header.
func selectedLabel(id string) string {
	p, part := selection(id)
	if part != nil {
		return part.label
	}
	return p.label
}

// searchTerms splits a query into the lowercased terms every match has to
// hold. Spaces alone make no terms, which matches everything. The sidebar
// scores its rows with these terms in search.go; the icon page uses them
// literally, since an icon name is exact.
func searchTerms(query string) []string {
	return strings.Fields(strings.ToLower(query))
}

// hasTerms reports whether text holds every term, ignoring case.
func hasTerms(text string, terms []string) bool {
	text = strings.ToLower(text)
	for _, term := range terms {
		if !strings.Contains(text, term) {
			return false
		}
	}
	return true
}
