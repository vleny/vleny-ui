package main

import (
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The sidebar's search is deliberately loose. A reader looking for a control
// knows what it does before knowing what this gallery calls it, so a query
// reaches a row whose names, notes, IDs or aliases hold its words as a
// substring, as an in-order subsequence ("btn" for a button, "buton" for the
// button) or as an associated word ("弹窗", "modal" and "dialog" all find the
// dialog). The kit keeps no search (L-004): this file owns the gallery's, and
// the page order the results fall back to still comes from pages.

// searchAliases are the words a row answers to beyond the text drawn for it:
// the names other kits and readers use, English API names the ID does not
// carry, and the synonyms a search should not miss. Keyed by page or part ID.
// A word here matches like the drawn text, so it belongs only to the row it
// names: a word in a family's list keeps every component that family holds, so
// a word that points at one control stays on that control.
var searchAliases = map[string]string{
	// Families.
	"overview":   "home start 首页 开始",
	"buttons":    "button 按钮",
	"icons":      "icon lucide 图标库",
	"inputs":     "input field 输入",
	"choices":    "choice 选择",
	"pickers":    "picker 选择器",
	"navigation": "nav 导航 展开",
	"overlays":   "overlay 浮层 弹层",
	"industrial": "hmi plc 工业",
	"data":       "数据 展示",
	"status":     "feedback 状态 反馈",
	"layout":     "布局 文本 分栏 分隔",
	"theme":      "typography 主题 字体 令牌 调色板 palette tokens",
	"settings":   "设置 高级 expander 展开器",
	"dock":       "dock 停靠 浮窗",

	// Buttons.
	"buttons/button": "普通按钮 主按钮 次按钮 primary secondary danger",
	"buttons/icon":   "无文字 icon-only",
	"buttons/combo":  "split menu-button 拆分 下拉按钮",

	// Inputs.
	"inputs/input":    "text field 文本框 单行",
	"inputs/textarea": "textarea 多行 大段",
	"inputs/search":   "search 查找 检索",
	"inputs/number":   "number 数值 数字",
	"inputs/stepper":  "stepper 加减 微调",
	"inputs/token":    "token 标签输入 邮箱 邮件 tag-input",
	"inputs/color":    "color 取色 选色 色板 pipette",
	"inputs/texthelp": "省略 快捷键 keycap 帮助",

	// Choices.
	"choices/checkbox":  "check 勾选 打勾 多选",
	"choices/radio":     "单选组 互斥",
	"choices/switch":    "toggle 拨动",
	"choices/slider":    "拖动 滑动 拖动条 调节 drag",
	"choices/range":     "范围 双滑块 手柄",
	"choices/chip":      "chip 筛选 filter",
	"choices/segmented": "segmented 切换视图",

	// Pickers.
	"pickers/select":   "dropdown 下拉框 option",
	"pickers/combobox": "autocomplete 自动完成 联想 下拉搜索",
	"pickers/date":     "日历 date-picker 年月日",
	"pickers/time":     "时钟 时分秒",
	"pickers/calendar": "月视图 月历",

	// Navigation.
	"navigation/breadcrumb":  "面包屑 路径 层级 crumb path",
	"navigation/tabs":        "tab 选项卡 页签",
	"navigation/collapsible": "accordion 手风琴 收起 折叠",
	"navigation/tree":        "文件树 目录 层级",
	"navigation/sidenav":     "sidebar navpane 侧边栏 导航栏",

	// Overlays.
	"overlays/dialog":  "modal 弹窗 模态框",
	"overlays/drawer":  "侧滑 侧边面板",
	"overlays/menu":    "context-menu 右键 子菜单",
	"overlays/popover": "气泡",
	"overlays/tooltip": "悬停 属性提示",
	"overlays/palette": "command 命令 快捷搜索",
	"overlays/toast":   "notification 通知 消息 提示条",

	// Industrial.
	"industrial/readings": "仪表 液位 温度 数码管 指示灯 gauge",
	"industrial/setpoint": "knob 旋钮",
	"industrial/alarm":    "报警 告警 警报",
	"industrial/binding":  "source sink 数据源 协议 缓存",

	// Data.
	"data/badge":     "徽标 状态标记",
	"data/tag":       "分类 标记 removable",
	"data/avatar":    "头像 首字母",
	"data/metric":    "kpi chart 数据卡 统计 图表",
	"data/table":     "只读表格 静态表格",
	"data/datatable": "grid 数据表格 列宽",

	// Status.
	"status/message":  "infobar banner 消息条 横幅 可关闭",
	"status/progress": "进度条",
	"status/loading":  "spinner skeleton 骨架 加载中 占位",
	"status/empty":    "空状态 无数据",

	// Layout.
	"theme/type":     "typography 字体 字号 行高 阶梯",
	"theme/palette":  "color 调色板 色板 令牌",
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
			if s, ok := termScore(field.text, term); ok {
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

const (
	// searchSubstringScore is where an exact substring match starts.
	searchSubstringScore = 600
	// searchSubsequenceScore is where an in-order match starts, well below any
	// substring, so a literal hit always ranks above a loose one.
	searchSubsequenceScore = 200
	// searchRuneScore rewards a longer term, which says more about the row.
	searchRuneScore = 10
)

// termScore scores how well a lowercased term matches a lowercased field. A
// field holding the term as a substring scores highest, more so at the start
// of the field, at the start of a word, and when the term is the whole field.
// Without a substring, the term still matches when its characters appear in
// one word of the field in order, which catches a skipped letter or two; that
// score falls with the gaps it skips, and a word too scattered to hold the
// term rejects it. A one-character term only ever matches literally, since any
// field would otherwise hold it.
func termScore(field, term string) (int, bool) {
	if at := strings.Index(field, term); at >= 0 {
		score := searchSubstringScore + searchRuneScore*utf8.RuneCountInString(term)
		switch {
		case at == 0 && len(term) == len(field):
			score += 400
		case at == 0:
			score += 200
		case atWordStart(field[:at]):
			score += 100
		}
		return score, true
	}
	if utf8.RuneCountInString(term) < 2 {
		return 0, false
	}
	// A loose match stays inside one word. Letting it cross a space would
	// stitch "date" out of "data metric" and turn every long note into a hit.
	best, found := 0, false
	for word := range strings.FieldsSeq(field) {
		if s, ok := subsequenceScore(word, term); ok {
			found = true
			best = max(best, s)
		}
	}
	return best, found
}

// atWordStart reports whether a match after prefix begins a word: the
// character before it is a separator, or it is a Han character, which stands
// alone as a word. The prefix ends at a known match start, which sits on a
// rune boundary, so the last rune decodes cleanly.
func atWordStart(prefix string) bool {
	r, _ := utf8.DecodeLastRuneInString(prefix)
	return !unicode.IsLetter(r) || unicode.In(r, unicode.Han)
}

// subsequenceScore scores term against word when its runes appear there in
// order. Unbroken runs earn more and skipped characters cost a little; a term
// that skips more characters than it has is too weak to be a match, which
// keeps the loose path from finding every row in a long note.
func subsequenceScore(word, term string) (int, bool) {
	runes := []rune(word)
	wanted := []rune(term)
	score, gaps, run, at := searchSubsequenceScore, 0, 0, 0
	for _, want := range wanted {
		found := -1
		for j := at; j < len(runes); j++ {
			if runes[j] == want {
				found = j
				break
			}
		}
		if found < 0 {
			return 0, false
		}
		if skipped := found - at; skipped == 0 {
			run++
			score += min(run, 6) * 20
		} else {
			run = 0
			gaps += skipped
			score += searchRuneScore
		}
		at = found + 1
	}
	if gaps > 3*len(wanted)/2 {
		return 0, false
	}
	return score - 2*gaps, true
}
