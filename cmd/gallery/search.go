package main

import (
	"sort"
	"strings"

	"github.com/vleny/vleny-ui/internal/match"
)

// The sidebar's search is deliberately loose. A reader looking for a control
// knows what it does before knowing what this gallery calls it, so a query
// reaches a row whose names, notes, IDs or aliases hold its words as a
// substring, as an in-order subsequence ("btn" for a button, "buton" for the
// button) or as an associated word ("弹窗", "modal" and "dialog" all find the
// dialog). The loose scoring itself lives in internal/match, so the sidebar and
// the command palette match the same way; this file owns what the gallery
// searches, and the page order the results fall back to still comes from pages.

// searchAliases are the words a row answers to beyond the text drawn for it:
// the names other kits and readers use, English API names the ID does not
// carry, and the synonyms a search should not miss. Keyed by page or part ID.
// A word here matches like the drawn text, so it belongs only to the row it
// names: a word in a family's list keeps every component that family holds, so
// a word that points at one control stays on that control.
var searchAliases = map[string]string{
	// Families.
	"overview":   "home start 首页 开始",
	"page":       "页面骨架 命令栏 command bar appbar 指令带",
	"buttons":    "button 按钮",
	"icons":      "icon lucide 图标库",
	"inputs":     "input field 输入",
	"choices":    "choice 选择",
	"pickers":    "picker 选择器",
	"navigation": "nav 导航 展开",
	"overlays":   "overlay 浮层 弹层",
	"data":       "数据 展示",
	"status":     "feedback 状态 反馈",
	"layout":     "布局 文本 分栏 分隔",
	"graph":      "node editor 节点 编辑器 画布 连线 graph",
	"theme":      "typography 主题 字体 令牌 调色板 palette tokens",
	"settings":   "设置 高级 expander 展开器",
	"dock":       "dock 停靠 浮窗",

	// Page frame.
	"page/commandbar": "command bar 命令栏 操作栏 appbar 溢出 overflow",

	// Node editor.
	"graph/workflow": "workflow ci github actions 工作流 流水线 作业 job pipeline",
	"graph/network":  "network topology 拓扑 家庭 网络 路由器 交换机 无线 wifi 设备",
	"graph/compact":  "density compact 密度 紧凑 参数 popover 浮层 浮出 24 音频 audio 效果器",
	"graph/comfy":    "comfyui 工作流 文生图 参数 popover 浮层 紧凑 density",

	// Buttons.
	"buttons/button": "普通按钮 主按钮 次按钮 primary secondary danger",
	"buttons/icon":   "无文字 icon-only",
	"buttons/combo":  "split menu-button 拆分 下拉按钮",
	"buttons/toggle": "toggle button 切换按钮 按下 保持 pressed",

	// Inputs.
	"inputs/input":    "text field 文本框 单行",
	"inputs/password": "password 密码 遮蔽 隐藏",
	"inputs/textarea": "textarea 多行 大段",
	"inputs/search":   "search 查找 检索",
	"inputs/number":   "number 数值 数字",
	"inputs/decimal":  "decimal 金额 小数 定点 精确",
	"inputs/stepper":  "stepper 加减 微调",
	"inputs/scrub":    "scrub drag 拖动 拖拽 调值 数值 标签",
	"inputs/token":    "token 标签输入 邮箱 邮件 tag-input",
	"inputs/shortcut": "shortcut keybinding hotkey keymap 快捷键 键位 按键 录制 组合键 chord",
	"inputs/color":    "color 取色 选色 色板 pipette",
	"inputs/texthelp": "省略 快捷键 keycap 帮助",

	// Choices.
	"choices/checkbox":      "check 勾选 打勾 多选",
	"choices/checkboxstate": "tri-state indeterminate 三态 全选 部分选中 半选",
	"choices/radio":         "单选组 互斥",
	"choices/switch":        "toggle 拨动",
	"choices/slider":        "拖动 滑动 拖动条 调节 drag",
	"choices/sliderticks":   "tick marks 刻度 步进",
	"choices/range":         "范围 双滑块 手柄",
	"choices/chip":          "chip 筛选 filter",
	"choices/segmented":     "segmented 切换视图",
	"choices/rating":        "star 星级 评分 打分",

	// Pickers.
	"pickers/select":       "dropdown 下拉框 option",
	"pickers/combobox":     "autocomplete 自动完成 联想 下拉搜索",
	"pickers/autocomplete": "suggest 建议 联想 autosuggest 自动补全",
	"pickers/date":         "日历 date-picker 年月日",
	"pickers/time":         "时钟 时分秒",
	"pickers/calendar":     "月视图 月历",

	// Navigation.
	"navigation/breadcrumb":  "面包屑 路径 层级 crumb path",
	"navigation/tabs":        "tab 选项卡 页签",
	"navigation/collapsible": "accordion 手风琴 收起 折叠",
	"navigation/tree":        "文件树 目录 层级",
	"navigation/sidenav":     "sidebar navpane 侧边栏 导航栏",

	// Overlays.
	"overlays/dialog":      "modal 弹窗 模态框",
	"overlays/drawer":      "侧滑 侧边面板",
	"overlays/menu":        "context-menu 右键 子菜单",
	"overlays/popover":     "气泡",
	"overlays/teachingtip": "teaching tip coachmark 教学 引导",
	"overlays/tooltip":     "悬停 属性提示",
	"overlays/palette":     "command 命令 快捷搜索",
	"overlays/toast":       "notification 通知 消息 提示条",

	// Data.
	"data/badge":     "徽标 状态标记",
	"data/tag":       "分类 标记 removable",
	"data/avatar":    "头像 首字母",
	"data/metric":    "kpi chart 数据卡 统计 图表",
	"data/chart":     "chart linechart barchart piechart donut line bar pie donut 折线 柱状 饼图 环形 条形 堆叠 百分比 曲线 面积 十字 图例",
	"data/table":     "只读表格 静态表格",
	"data/datatable": "grid 数据表格 列宽",
	"data/list":      "list 虚拟列表 长列表 滚动",
	"data/grid":      "gridview 网格 缩略图 宫格 gallery",

	// Status.
	"status/message":  "infobar banner 消息条 横幅 可关闭",
	"status/progress": "进度条",
	"status/loading":  "spinner skeleton 骨架 加载中 占位",
	"status/empty":    "空状态 无数据",

	// Layout.
	"theme/type":     "typography 字体 字号 行高 阶梯",
	"theme/palette":  "color 调色板 色板 令牌",
	"theme/roles":    "role 角色 映射 焦点环 focus ring 控件表面 control fill 描边",
	"layout/card":    "card 卡片 媒体卡 图文 容器 预览",
	"layout/split":   "split-pane 分栏 分屏 拖动分隔 drag",
	"layout/divider": "分隔线 shortcut 快捷键",
	"settings/card":  "settings 设置卡片 card expander 展开器 高级 控件行",
}

// navResult is one family of the search results: the component indexes that
// matched, in the order to draw them, and the best score that orders the
// family among the others. A family without parts draws itself and leaves
// parts empty.
type navResult struct {
	page  int
	parts []int
	score int
}

// searchField is one piece of a row's text and how much a match in it says
// about the row. Weight is a percentage of the term's score: the name a row
// draws outranks the words it answers to, and both outrank its prose.
type searchField struct {
	text   string
	weight int
}

const (
	searchLabelWeight    = 100
	searchIDWeight       = 90
	searchAliasWeight    = 80
	searchNoteWeight     = 55
	searchSubtitleWeight = 55
)

// searchFamilies holds each family's searchable fields, by page index.
var searchFamilies = buildSearchFamilies()

// searchParts holds each component's searchable fields, by page and part
// index; a family without parts has a nil entry.
var searchParts = buildSearchParts()

func buildSearchFamilies() [][]searchField {
	out := make([][]searchField, len(pages))
	for i, p := range pages {
		fields := searchFields([]string{p.label, p.title}, searchLabelWeight)
		fields = append(fields, searchIDFields(p.id)...)
		fields = append(fields, aliasFields(searchAliases[p.id])...)
		if len(p.parts) == 0 {
			// A family page stands for itself, so its subtitle is part of what
			// the row is. A family with parts leaves the subtitle out: it lists
			// every member, and a word in it would pull them all in.
			fields = append(fields, searchFields([]string{p.subtitle}, searchSubtitleWeight)...)
		}
		out[i] = fields
	}
	return out
}

func buildSearchParts() [][][]searchField {
	out := make([][][]searchField, len(pages))
	for i, p := range pages {
		if len(p.parts) == 0 {
			continue
		}
		out[i] = make([][]searchField, len(p.parts))
		for j, part := range p.parts {
			fields := searchFields([]string{part.label}, searchLabelWeight)
			fields = append(fields, searchIDFields(part.id)...)
			fields = append(fields, aliasFields(searchAliases[part.id])...)
			fields = append(fields, searchFields([]string{part.note}, searchNoteWeight)...)
			out[i][j] = fields
		}
	}
	return out
}

// searchFields lowercases texts into one field per text, so a term never
// matches across two of them.
func searchFields(texts []string, weight int) []searchField {
	fields := make([]searchField, 0, len(texts))
	for _, text := range texts {
		if text = strings.ToLower(strings.TrimSpace(text)); text != "" {
			fields = append(fields, searchField{text: text, weight: weight})
		}
	}
	return fields
}

// aliasFields splits an alias list into one field per word, so a word matches
// alone rather than as part of one long string.
func aliasFields(text string) []searchField {
	var fields []searchField
	for word := range strings.FieldsSeq(strings.ToLower(text)) {
		fields = append(fields, searchField{text: word, weight: searchAliasWeight})
	}
	return fields
}

// searchIDFields adds an ID as the words it carries, which are the English
// names the gallery does not draw: "buttons/icon" reads as "buttons icon".
func searchIDFields(id string) []searchField {
	return searchFields([]string{strings.ReplaceAll(id, "/", " ")}, searchIDWeight)
}

// searchWords is a row's words beyond the text it draws: its associated words
// and the English names its ID carries. The command palette folds them into
// Command.Keywords, so a query that finds the row in the sidebar finds the same
// command, and the two searches answer to one set of aliases.
func searchWords(id string) string {
	words := strings.ReplaceAll(id, "/", " ")
	if alias := searchAliases[id]; alias != "" {
		words = alias + " " + words
	}
	return words
}

// searchNav ranks the families against query. A family whose own text matches
// keeps every component it holds, since a search should not hide a family's
// members behind one word; otherwise only the components that match are kept.
// Families rank by their best score, and so do the components within a family
// its own text did not match. A query with no terms matches nothing.
func searchNav(query string) []navResult {
	terms := searchTerms(query)
	if len(terms) == 0 {
		return nil
	}
	results := make([]navResult, 0, len(pages))
	for i, p := range pages {
		familyScore, familyHit := rowScore(searchFamilies[i], terms)
		result := navResult{page: i, score: familyScore}
		switch {
		case len(p.parts) == 0:
			if !familyHit {
				continue
			}
		case familyHit:
			result.parts = make([]int, len(p.parts))
			for j := range p.parts {
				result.parts[j] = j
			}
		default:
			type hit struct{ part, score int }
			var hits []hit
			for j := range p.parts {
				if s, ok := rowScore(searchParts[i][j], terms); ok {
					hits = append(hits, hit{part: j, score: s})
				}
			}
			if len(hits) == 0 {
				continue
			}
			sort.SliceStable(hits, func(a, b int) bool { return hits[a].score > hits[b].score })
			result.parts = make([]int, len(hits))
			for k, h := range hits {
				result.parts[k] = h.part
				result.score = max(result.score, h.score)
			}
		}
		results = append(results, result)
	}
	sort.SliceStable(results, func(a, b int) bool { return results[a].score > results[b].score })
	return results
}

// rowScore scores a row against every term of a query. A term matches when any
// of the row's fields holds it; the row's score adds the best weighted field
// score of each term, so a row matching both words of a query outranks one
// matching only the first, and a hit on a row's name outranks the same hit in
// its prose. A row scores nothing when a term matches none of its fields.
func rowScore(fields []searchField, terms []string) (int, bool) {
	total := 0
	for _, term := range terms {
		best, found := 0, false
		for _, field := range fields {
			if s, ok := match.Score(field.text, term); ok {
				found = true
				best = max(best, s*field.weight/100)
			}
		}
		if !found {
			return 0, false
		}
		total += best
	}
	return total, true
}
