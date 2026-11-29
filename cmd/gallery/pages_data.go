package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
)

// demoFiles is the row set the data tables show.
var demoFiles = []struct {
	name, kind, size, modified string
}{
	{"main.go", "Go", "4 KB", "11-29 10:30"},
	{"app.go", "Go", "6 KB", "11-29 10:28"},
	{"gallery.go", "Go", "9 KB", "11-29 10:25"},
	{"theme.go", "Go", "3 KB", "11-29 09:58"},
	{"tokens.go", "Go", "2 KB", "11-29 09:40"},
	{"README.md", "Markdown", "12 KB", "11-28 18:12"},
	{"AGENTS.md", "Markdown", "4 KB", "11-28 17:50"},
	{"go.mod", "Go module", "1 KB", "11-28 16:03"},
	{"go.sum", "Checksums", "2 KB", "11-28 16:03"},
	{"logo.svg", "SVG", "8 KB", "11-27 14:21"},
	{"banner.png", "PNG", "184 KB", "11-27 14:20"},
	{"cover.jpg", "JPEG", "320 KB", "11-27 14:19"},
	{"notes.txt", "Text", "1 KB", "11-26 09:02"},
	{"config.json", "JSON", "2 KB", "11-26 08:44"},
	{"build.sh", "Shell", "1 KB", "11-25 19:31"},
	{"release.md", "Markdown", "5 KB", "11-25 16:10"},
	{"icon.svg", "SVG", "3 KB", "11-24 13:08"},
	{"palette.json", "JSON", "2 KB", "11-24 11:55"},
}

func drawData(g *gallery, c *ui.Context) {
	tk := theme.Of(c)
	vui.Section(c, "徽标与标签", "徽标表示状态，标签是静态的；胶囊才是可切换控件", func() {
		ui.Column(c).Gap(10).Children(func() {
			ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
				for _, badge := range []struct {
					name string
					tone vui.Tone
				}{
					{"中性", vui.ToneNeutral},
					{"成功", vui.ToneSuccess},
					{"错误", vui.ToneError},
					{"警告", vui.ToneWarning},
					{"信息", vui.ToneInfo},
				} {
					vui.Badge(c, badge.name, vui.BadgeProps{Tone: badge.tone})
				}
			})
			ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
				vui.Tag(c, "设计", vui.TagProps{})
				vui.Tag(c, "已发布", vui.TagProps{Variant: vui.TagFilled, Tone: vui.ToneSuccess})
				vui.Tag(c, "信息", vui.TagProps{DotColor: tk.Info})
				vui.Tag(c, "带图标", vui.TagProps{Icon: vui.Icon("check")})
				for _, tag := range g.tags {
					vui.Tag(c, tag, vui.TagProps{
						Variant:     vui.TagFilled,
						Tone:        vui.ToneInfo,
						OnRemove:    func() { g.removeTag(tag) },
						RemoveLabel: "移除 " + tag,
					})
				}
			})
			vui.Hint(c, "点击标签后面的移除按钮可以删除。")
		})
	})

	vui.Section(c, "头像与指标", "头像显示首字母，指标卡承载一个数字与上下文", func() {
		ui.Column(c).Gap(16).Children(func() {
			ui.Row(c).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
				vui.Avatar(c, "Ada Lovelace", nil, vui.AvatarProps{Size: 24})
				vui.Avatar(c, "Grace Hopper", nil, vui.AvatarProps{})
				vui.Avatar(c, "Linus Torvalds", nil, vui.AvatarProps{Size: 48})
				vui.Avatar(c, "林", nil, vui.AvatarProps{Size: 32})
			})
			ui.Row(c).FillWidth().Gap(12).Children(func() {
				vui.MetricCard(c, "128", "项目", "按状态分组", "项目数", nil)
				vui.MetricCard(c, "92%", "完成率", "较上周 +4", "完成率", nil)
				vui.MetricCard(c, "3", "问题", "需要处理", "问题数", nil)
			})
		})
	})

	vui.Section(c, "只读表格", "对话框与报告里的静态表格", func() {
		ui.Column(c).Gap(8).Children(func() {
			cols := []vui.TableCol{
				{Title: "文件"},
				{Title: "大小", Width: 90, Align: ui.End},
				{Title: "状态", Width: 90, Align: ui.End},
				{Title: "说明", Width: 220},
			}
			vui.TableCaption(c, "构建产物")
			vui.TableHeader(c, cols)
			rows := []struct {
				name, size, status, note string
			}{
				{"gallery.exe", "11.4 MB", "通过", "可执行文件，已签名"},
				{"gallery.pdb", "2.1 MB", "通过", "调试符号"},
				{"checksums.txt", "1 KB", "等待", "换行单元格：这一行说明会占用两行，用来演示 TableCellWrap 的高度。"},
			}
			for i, row := range rows {
				vui.TableRow(c, fmt.Sprintf("artifact-%d", i), cols, i == len(rows)-1, func(col int) {
					switch col {
					case 0:
						vui.TableCell(c, cols[col], row.name, tk.Text)
					case 1:
						vui.TableCell(c, cols[col], row.size, tk.TextSecondary)
					case 2:
						color := tk.TextSecondary
						if row.status == "通过" {
							color = tk.Success
						}
						vui.TableCell(c, cols[col], row.status, color)
					default:
						vui.TableCellWrap(c, cols[col], row.note, tk.TextSecondary)
					}
				})
			}
		})
	})

	vui.Section(c, "数据表格", "列可以拖动调整宽度，点击行由 ListState 记录选择", func() {
		ui.Column(c).Gap(8).Children(func() {
			ui.Column(c).Height(320).FillWidth().Children(func() {
				vui.DataTable(c, &g.table, vui.DataTableProps{
					Columns: []ui.TableColumn{
						{Title: "名称", ID: "name", Width: 220},
						{Title: "类型", ID: "kind", Width: 110},
						{Title: "大小", ID: "size", Width: 100, Align: ui.End},
						{Title: "修改时间", ID: "modified", Width: 150},
					},
					Rows:  len(demoFiles),
					Label: "文件数据表格",
				}, func(row, col int) {
					f := demoFiles[row]
					switch col {
					case 0:
						vui.DataText(c, f.name)
					case 1:
						vui.DataText(c, f.kind)
					case 2:
						vui.DataText(c, f.size)
					default:
						vui.DataText(c, f.modified)
					}
				})
			})
			if g.tableRow >= 0 && g.tableRow < len(demoFiles) {
				vui.NoteLine(c, "已选择："+demoFiles[g.tableRow].name)
			} else {
				vui.Hint(c, "尚未选择行。")
			}
		})
	})
}

// removeTag takes a tag out of the removable row.
func (g *gallery) removeTag(tag string) {
	for i, t := range g.tags {
		if t == tag {
			g.tags = append(g.tags[:i], g.tags[i+1:]...)
			return
		}
	}
}

func drawStatusPage(g *gallery, c *ui.Context) {
	tk := theme.Of(c)
	vui.Section(c, "消息条", "同一严重程度在库的每一页都读同一种颜色", func() {
		ui.Column(c).Gap(8).Children(func() {
			overviewMessage(c, vui.MessageInfo, "这是一条信息消息。")
			overviewMessage(c, vui.MessageSuccess, "保存成功，所有更改已写入。")
			overviewMessage(c, vui.MessageWarning, "连接较慢，部分内容可能延迟。")
			overviewMessage(c, vui.MessageError, "同步失败，请检查网络连接。")
		})
	})

	vui.Section(c, "进度", "确定进度条按色调取前景色，名称由调用方提供", func() {
		ui.Column(c).Gap(12).Children(func() {
			for _, bar := range []struct {
				name  string
				value float32
				tone  vui.Tone
			}{
				{"上传", 0.64, vui.ToneNeutral},
				{"检查", 1, vui.ToneSuccess},
				{"同步", 0.32, vui.ToneWarning},
				{"失败", 0.12, vui.ToneError},
			} {
				ui.Column(c).Gap(4).Children(func() {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
						ui.Text(c, bar.name).FontSize(vui.MetaSize).
							FixedLineHeight(vui.MetaLine).TextColor(tk.TextSecondary)
						ui.Box(c).Grow(1)
						ui.Text(c, fmt.Sprintf("%.0f%%", bar.value*100)).
							FontSize(vui.MetaSize).FixedLineHeight(vui.MetaLine).
							TextColor(tk.TextTertiary)
					})
					vui.Progress(c, bar.value, vui.ProgressProps{Tone: bar.tone}).Label(bar.name)
				})
			}
		})
	})

	vui.Section(c, "加载与占位", "循环动画只有 Spinner；骨架是静态填充", func() {
		ui.Row(c).FillWidth().Gap(32).AlignItems(ui.Start).Children(func() {
			ui.Column(c).Gap(8).Children(func() {
				inlineLabel(c, "Spinner")
				ui.Row(c).Gap(16).AlignItems(ui.Center).Children(func() {
					for _, size := range []float32{16, 20, 28} {
						ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
							vui.Spinner(c, size).Label("加载中")
							inlineLabel(c, fmt.Sprintf("%.0f", size))
						})
					}
				})
			})
			ui.Column(c).Width(360).Gap(12).Children(func() {
				inlineLabel(c, "Skeleton")
				vui.Skeleton(c, 240, 16)
				vui.SkeletonText(c, 3)
			})
		})
	})

	vui.Section(c, "空态", "图标、标题、说明与动作都来自调用方", func() {
		ui.Column(c).Height(220).FillWidth().Radius(tk.BorderRadiusLG).
			Background(tk.BgContainer).Children(func() {
			vui.Empty(c, vui.EmptyProps{
				Icon:        "package",
				Title:       "这里还没有内容",
				Description: "创建第一个项目后，它会出现在这里。",
				Action: func() {
					if vui.PrimaryButton(c, "新建项目").Clicked() {
						g.lastAction = "空态动作：新建项目"
					}
				},
			})
		})
		if g.lastAction != "" {
			vui.NoteLine(c, "最近动作："+g.lastAction)
		}
	})
}

func drawLayout(g *gallery, c *ui.Context) {
	tk := theme.Of(c)
	vui.Section(c, "字体阶梯", "每一档都是 ui/tokens.go 里的一对字号与行高", func() {
		ui.Column(c).Gap(12).Children(func() {
			for _, step := range []struct {
				name string
				size float32
				line float32
			}{
				{"指标 Metric", vui.MetricSize, vui.MetricLine},
				{"页面标题 PageTitle", vui.PageTitleSize, vui.PageTitleLine},
				{"区块标题 Title", vui.TitleSize, vui.TitleLine},
				{"正文 Body", vui.BodySize, vui.BodyLine},
				{"说明 Meta", vui.MetaSize, vui.MetaLine},
				{"控件 Control", vui.ControlTextSize, vui.ControlTextLine},
			} {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(12).Children(func() {
					ui.Text(c, "Vleny 组件画廊").FontSize(step.size).
						FixedLineHeight(step.line).TextColor(tk.Text)
					ui.Box(c).Grow(1)
					ui.Text(c, fmt.Sprintf("%s · %.0f/%.0f", step.name, step.size, step.line)).
						FontSize(vui.MetaSize).FixedLineHeight(vui.MetaLine).
						TextColor(tk.TextTertiary)
				})
			}
		})
	})

	vui.Section(c, "调色板", "颜色只来自 theme/tokens.go，深浅阶刻意收敛", func() {
		ui.Row(c).Wrap().Gap(12).Children(func() {
			for _, token := range []struct {
				name string
				col  ui.Color
			}{
				{"BgBase", tk.BgBase},
				{"BgLayout", tk.BgLayout},
				{"BgContainerSecondary", tk.BgContainerSecondary},
				{"BgContainer", tk.BgContainer},
				{"BgElevated", tk.BgElevated},
				{"BgSpotlight", tk.BgSpotlight},
				{"Fill", tk.Fill},
				{"FillSecondary", tk.FillSecondary},
				{"FillTertiary", tk.FillTertiary},
				{"Border", tk.Border},
				{"BorderSecondary", tk.BorderSecondary},
				{"Text", tk.Text},
				{"TextSecondary", tk.TextSecondary},
				{"TextTertiary", tk.TextTertiary},
				{"Primary", tk.Primary},
				{"Success", tk.Success},
				{"Warning", tk.Warning},
				{"Error", tk.Error},
				{"Info", tk.Info},
			} {
				ui.Column(c).Width(150).Gap(2).Children(func() {
					ui.Box(c).Height(28).FillWidth().Radius(tk.BorderRadiusSM).
						Background(token.col).Border(1, tk.Border)
					ui.Text(c, token.name).FontSize(vui.MetaSize).
						FixedLineHeight(vui.MetaLine).TextColor(tk.Text).SingleLine()
					ui.Text(c, hexColor(token.col)).FontSize(vui.MetaSize).
						FixedLineHeight(vui.MetaLine).TextColor(tk.TextTertiary).SingleLine()
				})
			}
		})
	})

	vui.Section(c, "分栏", "分隔线可以拖动，方向与单位由调用方选择", func() {
		vui.SplitPane(c, &g.splitSize, vui.SplitPaneProps{Reset: 240},
			func() { splitPanel(c, "第一栏", "双栏分隔，拖动中间的分隔线。") },
			func() { splitPanel(c, "第二栏", "双击分隔线回到 240 DIP。") },
		)
	})

	vui.Section(c, "分隔与快捷键", "Divider 横贯，ColumnRule 只在动作之间", func() {
		ui.Column(c).Gap(12).Children(func() {
			vui.Divider(c)
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				vui.SecondaryButton(c, "左组")
				vui.ColumnRule(c)
				vui.SecondaryButton(c, "右组")
				ui.Box(c).Grow(1)
				inlineLabel(c, "快捷键")
				vui.Keycap(c, "Ctrl")
				vui.Keycap(c, "Shift")
				vui.Keycap(c, "P")
			})
			vui.Divider(c)
		})
	})

	vui.Section(c, "图标", "内嵌的 Lucide 子集，缺失图标名会 panic", func() {
		ui.Row(c).Wrap().Gap(8).Children(func() {
			for _, name := range iconNames {
				ui.Row(c).Width(190).Height(36).PaddingX(8).Gap(8).AlignItems(ui.Center).
					Radius(tk.BorderRadiusSM).Background(tk.BgContainer).Children(func() {
					vui.Lucide(c, name, 16, tk.TextSecondary)
					ui.Text(c, name).FontSize(vui.MetaSize).
						FixedLineHeight(vui.MetaLine).TextColor(tk.TextSecondary).SingleLine()
				})
			}
		})
	})
}

// splitPanel is one side of the split-pane demonstration.
func splitPanel(c *ui.Context, title, note string) {
	tk := theme.Of(c)
	ui.Column(c).Height(180).FillWidth().Padding(12).Gap(4).
		Background(tk.BgContainerSecondary).Children(func() {
		ui.Text(c, title).FontSize(vui.ControlTextSize).
			FixedLineHeight(vui.ControlTextLine).TextColor(tk.Text)
		vui.NoteLine(c, note)
	})
}

// iconNames mirrors ui/icons. The gallery lists them so a missing or added
// icon is visible without reading the directory.
var iconNames = []string{
	"chart-no-axes-column", "check", "chevron-down", "chevron-right",
	"circle-alert", "circle-check", "image", "images", "info",
	"lasso-select", "list-checks", "package", "panel-left-close",
	"panel-left-open", "rotate-cw", "settings", "square", "tags",
	"triangle-alert", "wrench", "x",
}
