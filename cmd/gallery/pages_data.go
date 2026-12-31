package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	demoui "github.com/vleny/vleny-ui/cmd/internal/demoui"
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

func drawBadges(g *gallery) {
	ui.Column().Style(s.Gap(16)).Children(func() {
		sampleRow("色调", func() {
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
				vui.Badge(badge.name, vui.BadgeProps{Tone: badge.tone})
			}
		})
		sampleRow("行内", func() {
			ui.Text("部署完成").Style(s.TextColor(s.Palette.TextMuted))
			vui.Badge("成功", vui.BadgeProps{Tone: vui.ToneSuccess})
			ui.Text("待处理问题").Style(s.TextColor(s.Palette.TextMuted))
			vui.Badge("3", vui.BadgeProps{Tone: vui.ToneWarning})
		})
		vui.Hint("徽标只说状态与数量，旁边的文字负责讲清它标记的是什么。")
	})
}

func drawTags(g *gallery) {
	tk := theme.Of()
	ui.Column().Style(s.Gap(10)).Children(func() {
		ui.Row().Style(s.Wrap(true), s.Gap(8), s.Align(s.Center)).Children(func() {
			vui.Tag("设计", vui.TagProps{})
			vui.Tag("已发布", vui.TagProps{Variant: vui.TagFilled, Tone: vui.ToneSuccess})
			vui.Tag("信息", vui.TagProps{DotColor: tk.Info})
			vui.Tag("带图标", vui.TagProps{Icon: vui.Icon("check")})
			ui.For(g.tags, func(tag string) string { return tag }, func(tag string) {
				vui.Tag(tag, vui.TagProps{
					Variant:     vui.TagFilled,
					Tone:        vui.ToneInfo,
					OnRemove:    func() { g.removeTag(tag) },
					RemoveLabel: "移除 " + tag,
				})
			})
		})
		vui.Hint("点击标签后面的移除按钮可以删除。")
	})
}

func drawAvatars(g *gallery) {
	ui.Column().Style(s.Gap(16)).Children(func() {
		sampleRow("尺寸", func() {
			vui.Avatar("Ada Lovelace", nil, vui.AvatarProps{Size: 24})
			vui.Avatar("Ada Lovelace", nil, vui.AvatarProps{Size: 32})
			vui.Avatar("Ada Lovelace", nil, vui.AvatarProps{Size: 40})
			vui.Avatar("Ada Lovelace", nil, vui.AvatarProps{Size: 48})
		})
		sampleRow("姓名首字母", func() {
			vui.Avatar("Ada Lovelace", nil, vui.AvatarProps{})
			vui.Avatar("Grace Hopper", nil, vui.AvatarProps{})
			vui.Avatar("Linus Torvalds", nil, vui.AvatarProps{})
			vui.Avatar("林", nil, vui.AvatarProps{Size: 32})
		})
		sampleRow("成员", func() {
			for _, name := range []string{"Ada Lovelace", "Grace Hopper", "Linus Torvalds"} {
				vui.Avatar(name, nil, vui.AvatarProps{Size: 28})
			}
			ui.Text("3 位成员").Style(s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine), s.TextColor(s.Palette.TextMuted))
		})
		vui.Hint("没有图片时取姓名首字母；空白姓名不画。")
	})
}

func drawMetrics(g *gallery) {
	metricCards(
		func() {
			demoui.MetricCard("128", "项目", "按状态分组", "项目数", nil)
		},
		func() {
			demoui.MetricCard("92%", "完成率", "较上周 +4", "完成率", nil)
		},
		func() {
			demoui.MetricCard("3", "问题", "需要处理", "问题数", nil)
		},
	)
}

func drawReadonlyTable(g *gallery) {
	tk := theme.Of()
	artifacts := func() {
		ui.Column().Style(s.Gap(8)).Children(func() {
			cols := []vui.TableCol{
				{Title: "文件"},
				{Title: "大小", Width: 90, Align: s.End},
				{Title: "状态", Width: 90, Align: s.End},
				{Title: "说明", Width: 220},
			}
			if compact() {
				// The fixed columns alone are wider than the page, so the
				// phone drops the free-text note and keeps the facts.
				cols = []vui.TableCol{
					{Title: "文件"},
					{Title: "大小", Width: 64, Align: s.End},
					{Title: "状态", Width: 56, Align: s.End},
				}
			}
			vui.TableCaption("构建产物")
			vui.TableHeader(cols)
			rows := []struct {
				name, size, status, note string
			}{
				{"gallery.exe", "11.4 MB", "通过", "可执行文件，已签名"},
				{"gallery.pdb", "2.1 MB", "通过", "调试符号"},
				{"checksums.txt", "1 KB", "等待", "换行单元格：这一行说明会占用两行，用来演示 TableCellWrap 的高度。"},
			}
			for i, row := range rows {
				vui.TableRow(fmt.Sprintf("artifact-%d", i), cols, i == len(rows)-1, func(col int) {
					switch col {
					case 0:
						vui.TableCell(cols[col], row.name, tk.TextPrimary)
					case 1:
						vui.TableCell(cols[col], row.size, tk.TextSecondary)
					case 2:
						color := tk.TextSecondary
						if row.status == "通过" {
							color = tk.Success
						}
						vui.TableCell(cols[col], row.status, color)
					default:
						vui.TableCellWrap(cols[col], row.note, tk.TextSecondary)
					}
				})
			}
		})
	}
	// A narrow two-column table beside no data reads as the dialog's key-value
	// form, the second shape TableCell serves.
	environment := func() {
		cols := []vui.TableCol{{Title: "变量", Width: 180}, {Title: "值"}}
		rows := [][2]string{
			{"VLENY_THEME", "dark"},
			{"VLENY_SCALE", "1.0"},
			{"VLENY_LOCALE", "zh-CN"},
		}
		ui.Column().Style(s.Gap(8)).Children(func() {
			vui.TableCaption("环境变量")
			vui.TableHeader(cols)
			for i, row := range rows {
				vui.TableRow(fmt.Sprintf("env-%d", i), cols, i == len(rows)-1, func(col int) {
					vui.TableCell(cols[col], row[col], tk.TextSecondary)
				})
			}
		})
	}
	ui.Column().Style(s.Gap(24)).Children(func() {
		artifacts()
		environment()
	})
}

func drawDataTable(g *gallery) {
	ui.Column().Style(s.Gap(8)).Children(func() {
		columns := []ui.TableColumn{
			{Title: "名称", ID: "name", Width: 220},
			{Title: "类型", ID: "kind", Width: 110},
			{Title: "大小", ID: "size", Width: 100, Align: s.End},
			{Title: "修改时间", ID: "modified", Width: 150},
		}
		if compact() {
			// The table clips columns past its width, so the phone shows
			// the name (sharing what is left) and the two fixed columns.
			columns = []ui.TableColumn{
				{Title: "名称", ID: "name", Width: 0},
				{Title: "类型", ID: "kind", Width: 80},
				{Title: "大小", ID: "size", Width: 60, Align: s.End},
			}
		}
		items := make([]int, len(demoFiles))
		for i := range items {
			items[i] = i
		}
		ui.Column().Style(s.Height(320), s.Width(s.Fill)).Children(func() {
			vui.DataTable(items, func(i int) int { return i }, vui.DataTableProps{
				Columns: columns,
				Label:   "文件数据表格",
			}, func(row, col int) {
				f := demoFiles[row]
				switch col {
				case 0:
					vui.DataText(f.name)
				case 1:
					vui.DataText(f.kind)
				case 2:
					vui.DataText(f.size)
				default:
					vui.DataText(f.modified)
				}
			}).Select(g.tableRow)
		})
		ui.Show(func() bool {
			cur := g.tableRow.Get()
			return cur >= 0 && cur < len(demoFiles)
		}, func() {
			ui.Text(func() string {
				cur := g.tableRow.Get()
				if cur < 0 || cur >= len(demoFiles) {
					return ""
				}
				return "已选择：" + demoFiles[cur].name
			}).Style(s.FontSize(vui.ControlTextSize), s.FixedLineHeight(vui.ControlTextLine),
				s.TextColor(s.Palette.TextMuted), s.Wrap(true))
		}, func() {
			vui.Hint("尚未选择行。")
		})
	})
}

func drawListView(g *gallery) {
	tk := theme.Of()
	items := make([]int, len(demoFiles))
	for i := range items {
		items[i] = i
	}
	ui.Column().Style(s.Gap(8)).Children(func() {
		ui.Column().Style(s.Height(320), s.Width(s.Fill)).Children(func() {
			vui.ListView(items, func(i int) int { return i }, vui.ListViewProps{
				Label: "文件列表",
			}, func(item int, _ ui.ListRow) {
				f := demoFiles[item]
				ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
					vui.Lucide("file", 16, tk.TextTertiary)
					ui.Column().Style(s.Gap(2), s.Grow(1)).Children(func() {
						ui.Text(f.name).Style(
							s.FontSize(vui.ControlTextSize), s.SingleLine(true), s.TextColor(tk.TextPrimary))
						ui.Text(f.kind+" · "+f.size).
							Style(s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine),
								s.SingleLine(true), s.TextColor(tk.TextSecondary))
					})
					ui.Show(func() bool { return !g.narrow.Get() }, func() {
						ui.Text(f.modified).
							Style(s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine), s.TextColor(tk.TextTertiary))
					})
				})
			}).Select(g.listRow)
		})
		ui.Show(func() bool {
			cur := g.listRow.Get()
			return cur >= 0 && cur < len(demoFiles)
		}, func() {
			ui.Text(func() string {
				cur := g.listRow.Get()
				if cur < 0 || cur >= len(demoFiles) {
					return ""
				}
				return "已选择：" + demoFiles[cur].name
			}).Style(s.FontSize(vui.ControlTextSize), s.FixedLineHeight(vui.ControlTextLine),
				s.TextColor(s.Palette.TextMuted), s.Wrap(true))
		}, func() {
			vui.Hint("点击一行选择；方向键与 Home/End 移动选择。")
		})
	})
}

// removeTag takes a tag out of the removable row.
func (g *gallery) removeTag(tag string) {
	g.tags.Update(func(tags []string) []string {
		out := make([]string, 0, len(tags))
		for _, t := range tags {
			if t != tag {
				out = append(out, t)
			}
		}
		return out
	})
}

func drawMessages(g *gallery) {
	open := g.messageOpen
	ui.Column().Style(s.Gap(12)).Children(func() {
		// The bar follows the caller's signal; the close button sets it false
		// and the button below sets it true again.
		vui.InfoBar(vui.InfoBarProps{
			Tone:       vui.ToneWarning,
			Open:       open,
			CloseLabel: "关闭这条消息",
		}, func(fg s.Color) {
			ui.Text("连接较慢，部分内容可能延迟。").
				Style(s.FontSize(vui.ControlTextSize), s.FixedLineHeight(vui.ControlTextLine), s.TextColor(fg))
		})
		ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
			vui.SecondaryButton("重新显示").OnClick(func() {
				open.Set(true)
			})
			vui.Hint("点消息条尾端的关闭按钮，观察高度伸缩把下方内容推开与合拢。")
		})
		ui.Column().Style(s.Gap(8)).Children(func() {
			overviewMessage(vui.ToneInfo, "这是一条信息消息。")
			overviewMessage(vui.ToneSuccess, "保存成功，所有更改已写入。")
			overviewMessage(vui.ToneWarning, "连接较慢，部分内容可能延迟。")
			overviewMessage(vui.ToneError, "同步失败，请检查网络连接。")
		})
	})
}

func drawProgress(g *gallery) {
	tk := theme.Of()
	ui.Column().Style(s.Gap(12)).Children(func() {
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
			ui.Column().Style(s.Gap(4)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
					ui.Text(bar.name).Style(s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine), s.TextColor(tk.TextSecondary))
					ui.Box().Style(s.Grow(1))
					ui.Textf("%.0f%%", bar.value*100).
						Style(s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine), s.TextColor(tk.TextTertiary))
				})
				vui.Progress(bar.value, vui.ProgressProps{Tone: bar.tone}).Label(bar.name)
			})
		}
		demoui.Section("ProgressRing", "顶部起顺时针", func() {
			// Each pair keeps its size and the pairs wrap as a whole on a
			// narrow page, rather than squeezing a name into one character a
			// line.
			ui.Row().Style(s.Wrap(true), s.Gap(24), s.Align(s.Center)).Children(func() {
				for _, ring := range []struct {
					name  string
					value float32
					tone  vui.Tone
				}{
					{"上传", 0.64, vui.ToneNeutral},
					{"检查", 1, vui.ToneSuccess},
					{"同步", 0.32, vui.ToneWarning},
					{"失败", 0.12, vui.ToneError},
				} {
					ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
						vui.ProgressRing(ring.value, vui.ProgressRingProps{Size: 32, Tone: ring.tone}).Label(ring.name)
						ui.Text(ring.name).Style(
							s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine),
							s.TextColor(tk.TextSecondary), s.NoWrap(true), s.NoShrink(true))
					})
				}
			})
		})
	})
}

func drawLoading(g *gallery) {
	spinner := func() {
		demoui.InlineLabel("Spinner")
		ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
			for _, size := range []float32{16, 20, 28} {
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					vui.Spinner(size).Label("加载中")
					demoui.InlineLabel(fmt.Sprintf("%.0f", size))
				})
			}
		})
	}
	skeletons := func() {
		demoui.InlineLabel("Skeleton")
		vui.Skeleton(240, 16)
		vui.SkeletonText(3)
	}
	if compact() {
		// The 360-wide skeleton column does not fit beside the spinners,
		// so the two families take a row each.
		ui.Column().Style(s.Gap(16)).Children(func() {
			ui.Column().Style(s.Gap(8)).Children(spinner)
			ui.Column().Style(s.Gap(12)).Children(skeletons)
		})
		return
	}
	ui.Row().Style(s.Width(s.Fill), s.Gap(32), s.Align(s.Start)).Children(func() {
		ui.Column().Style(s.Gap(8)).Children(spinner)
		ui.Column().Style(s.Width(360), s.Gap(12)).Children(skeletons)
	})
}

func drawEmpty(g *gallery) {
	tk := theme.Of()
	ui.Column().Style(s.Gap(8)).Children(func() {
		ui.Column().Style(s.Height(220), s.Width(s.Fill), s.Radius(tk.RadiusLG), s.Background(tk.SurfaceRaised)).Children(func() {
			vui.Empty(vui.EmptyProps{
				Icon:        "package",
				Title:       "这里还没有内容",
				Description: "创建第一个项目后，它会出现在这里。",
				Action: func() {
					vui.PrimaryButton("新建项目").OnClick(func() {
						g.lastAction.Set("空态动作：新建项目")
					})
				},
			})
		})
		ui.Show(func() bool { return g.lastAction.Get() != "" }, func() {
			ui.Text(func() string { return "最近动作：" + g.lastAction.Get() }).Style(
				s.FontSize(vui.ControlTextSize), s.FixedLineHeight(vui.ControlTextLine),
				s.TextColor(s.Palette.TextMuted), s.Wrap(true))
		})
	})
}

func drawTypeScale(g *gallery) {
	tk := theme.Of()
	ui.Column().Style(s.Gap(12)).Children(func() {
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
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
				ui.Text("Vleny 组件画廊").Style(s.FontSize(step.size), s.FixedLineHeight(step.line), s.TextColor(tk.TextPrimary))
				ui.Box().Style(s.Grow(1))
				ui.Textf("%s · %.0f/%.0f", step.name, step.size, step.line).
					Style(s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine), s.TextColor(tk.TextTertiary))
			})
		}
	})
}

func drawPaletteSheet(g *gallery) {
	tk := theme.Of()
	ui.Row().Style(s.Wrap(true), s.Gap(12)).Children(func() {
		for _, token := range []struct {
			name string
			col  s.Color
		}{
			{"Canvas", tk.Canvas},
			{"Surface", tk.Surface},
			{"SurfaceRaised", tk.SurfaceRaised},
			{"SurfaceOverlay", tk.SurfaceOverlay},
			{"SurfaceInput", tk.SurfaceInput},
			{"FillSubtle", tk.FillSubtle},
			{"Fill", tk.Fill},
			{"FillStrong", tk.FillStrong},
			{"BorderHairline", tk.BorderHairline},
			{"Border", tk.Border},
			{"BorderStrong", tk.BorderStrong},
			{"TextPrimary", tk.TextPrimary},
			{"TextSecondary", tk.TextSecondary},
			{"TextTertiary", tk.TextTertiary},
			{"Accent", tk.Accent},
			{"Primary", tk.Primary},
			{"Success", tk.Success},
			{"Warning", tk.Warning},
			{"Error", tk.Error},
			{"Info", tk.Info},
		} {
			ui.Column().Style(s.Width(150), s.Gap(2)).Children(func() {
				ui.Box().Style(s.Height(28), s.Width(s.Fill), s.Radius(tk.RadiusSM), s.Background(token.col), s.BorderWidth(1), s.BorderColor(tk.Border))
				ui.Text(token.name).Style(s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine), s.TextColor(tk.TextPrimary), s.SingleLine(true))
				ui.Text(demoui.HexColor(token.col)).Style(s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine), s.TextColor(tk.TextTertiary), s.SingleLine(true))
			})
		}
	})
}

func drawSplit(g *gallery) {
	if compact() {
		// A 240-wide first pane leaves the second one a few pixels at
		// phone width; stack the two panes and drop the divider.
		ui.Column().Style(s.Gap(12)).Children(func() {
			splitPanel("第一栏", "双栏分隔，拖动中间的分隔线。")
			splitPanel("第二栏", "双击分隔线回到 240 DIP。")
		})
		vui.Hint("窄窗下两栏上下排列；宽窗口才显示可拖动的分隔线。")
		return
	}
	vui.SplitPane(g.splitSize, vui.SplitPaneProps{Reset: 240},
		func() { splitPanel("第一栏", "双栏分隔，拖动中间的分隔线。") },
		func() { splitPanel("第二栏", "双击分隔线回到 240 DIP。") },
	)
}

func drawDividers(g *gallery) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		vui.Divider()
		actions := func() {
			vui.SecondaryButton("左组")
			vui.ColumnRule()
			vui.SecondaryButton("右组")
		}
		shortcuts := func() {
			demoui.InlineLabel("快捷键")
			vui.Keycap("Ctrl")
			vui.Keycap("Shift")
			vui.Keycap("P")
		}
		if compact() {
			// The trailing shortcut row keeps its keycaps on two rows
			// instead of shrinking them to one letter per line.
			ui.Column().Style(s.Gap(8)).Children(func() {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(actions)
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(shortcuts)
			})
		} else {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				actions()
				ui.Box().Style(s.Grow(1))
				shortcuts()
			})
		}
		vui.Divider()
		// A divider separates sibling groups, not levels: the rows below read
		// as one settings list with a rule between its groups.
		group := func(title, note string) {
			ui.Column().Style(s.Gap(2)).Children(func() {
				ui.Text(title).Style(s.FontSize(vui.ControlTextSize), s.FixedLineHeight(vui.ControlTextLine), s.TextColor(s.Palette.Text))
				demoui.NoteLine(note)
			})
		}
		ui.Column().Style(s.Gap(10)).Children(func() {
			group("同步", "在后台保持文件一致。")
			vui.Divider()
			group("通知", "完成后发送一条提醒。")
		})
	})
}

func drawCards(g *gallery) {
	tk := theme.Of()
	cardWidth := sampleWidth(200)
	ui.Column().Style(s.Gap(8)).Children(func() {
		demoui.InlineLabel("填充 · 描边 · 安静")
		ui.Row().Style(s.Wrap(true), s.Gap(12), s.Align(s.Stretch)).Children(func() {
			vui.Card(vui.CardProps{
				Header:      "发布",
				Description: "把构建推到集群。",
				Icon:        vui.Icon("rocket"),
				Footer: func() {
					vui.SecondaryButton("查看")
				},
			}, func() {
				vui.Hint("最近一次：12 分钟前")
			}).Style(s.Width(cardWidth))
			vui.Card(vui.CardProps{
				Header:      "审计",
				Description: "检查最近的访问记录。",
				Icon:        vui.Icon("shield-check"),
				Appearance:  vui.CardOutline,
				Footer: func() {
					vui.SecondaryButton("打开")
				},
			}, func() {
				vui.Hint("上周 42 次访问")
			}).Style(s.Width(cardWidth))
			vui.Card(vui.CardProps{
				Header:      "缓存",
				Description: "2.4 GB 缩略图。",
				Icon:        vui.Icon("database"),
				Appearance:  vui.CardSubtle,
			}, func() {
				vui.Hint("上次清理：昨天")
			}).Style(s.Width(cardWidth))
		})
	})
	ui.Column().Style(s.Gap(8)).Children(func() {
		demoui.InlineLabel("可点击 + 预览")
		vui.Card(vui.CardProps{
			Header:      "本月报告",
			Description: "打开报表查看趋势。",
			Preview: func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(88), s.Background(tk.FillSubtle), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
					vui.Lucide("chart-line", 28, tk.Icon)
				})
			},
			OnClick: func() {
				g.lastAction.Set("卡片：打开本月报告")
			},
		}, nil).Style(s.Width(sampleWidth(300)))
	})
	ui.Column().Style(s.Gap(8)).Children(func() {
		demoui.InlineLabel("头部操作 · 元信息 · 分栏页脚")
		ui.Row().Style(s.Wrap(true), s.Gap(12), s.Align(s.Stretch)).Children(func() {
			vui.Card(vui.CardProps{
				Header:      "迁移数据表",
				Description: "把旧集群的表复制到新集群。",
				Icon:        vui.Icon("database"),
				HeaderActions: func() {
					vui.ActionIcon(vui.Icon("ellipsis"), vui.ActionIconProps{
						Title: "更多操作",
					}).OnClick(func() {
						g.lastAction.Set("卡片：更多操作")
					})
				},
				Meta: func() {
					vui.Badge("进行中", vui.BadgeProps{Tone: vui.ToneInfo})
					vui.Badge("P1", vui.BadgeProps{Tone: vui.ToneWarning})
				},
				Footer: func() {
					vui.Hint("截止 18:00")
				},
				FooterActions: func() {
					vui.SecondaryButton("暂停")
					vui.PrimaryButton("查看")
				},
			}, func() {
				vui.Hint("已复制 12 / 30 张表")
			}).Style(s.Width(sampleWidth(360)))
			vui.Card(vui.CardProps{
				Leading: func() {
					vui.Avatar("Ada Lovelace", nil, vui.AvatarProps{Size: 32})
				},
				Header:      "Ada Lovelace",
				Description: "负责这次迁移。",
				FooterActions: func() {
					vui.SecondaryButton("分配")
				},
			}, func() {
				vui.Hint("手上有 3 个任务")
			}).Style(s.Width(cardWidth))
		})
	})
	ui.Show(func() bool { return g.lastAction.Get() != "" }, func() {
		ui.Text(func() string { return "最近动作：" + g.lastAction.Get() }).Style(
			s.FontSize(vui.ControlTextSize), s.FixedLineHeight(vui.ControlTextLine),
			s.TextColor(s.Palette.TextMuted), s.Wrap(true))
	})
}

func drawSettings(g *gallery) {
	ui.Column().Style(s.Gap(8)).Children(func() {
		vui.SettingsCard(vui.SettingsCardProps{
			Header:      "同步",
			Description: "在后台保持文件一致。",
			Icon:        vui.Icon("refresh-cw"),
		}, func() {
			vui.Switch(g.settingsSync).Label("同步")
		})
		vui.SettingsCard(vui.SettingsCardProps{
			Header:      "网络设置",
			Description: "代理、DNS 与证书。",
			Icon:        vui.Icon("wifi"),
			OnClick: func() {
				g.lastAction.Set("设置卡：打开网络设置")
			},
		}, nil)
		vui.SettingsExpander(g.settingsOpen, vui.SettingsExpanderProps{
			Header:       "高级",
			Description:  "较少改动的选项。",
			Icon:         vui.Icon("settings"),
			ChevronLabel: "展开高级设置",
		}, func() {
			vui.SecondaryButton("管理").OnClick(func() {
				g.lastAction.Set("展开器头部：管理")
			})
		}, func() {
			vui.SettingsItem(vui.SettingsCardProps{
				Header:      "Wi-Fi",
				Description: "连接到已知网络。",
			}, func() {
				vui.Switch(g.settingsWifi).Label("Wi-Fi")
			})
			vui.SettingsItem(vui.SettingsCardProps{
				Header:      "自动备份",
				Description: "关闭后只保留本地副本。",
			}, func() {
				vui.Switch(g.settingsBackup).Label("自动备份")
			})
			vui.SettingsItem(vui.SettingsCardProps{
				Header:      "清除缓存",
				Description: "删除下载的缩略图。",
				OnClick: func() {
					g.lastAction.Set("设置项：清除缓存")
				},
			}, nil)
		})
		ui.Show(func() bool { return g.lastAction.Get() != "" }, func() {
			ui.Text(func() string { return "最近动作：" + g.lastAction.Get() }).Style(
				s.FontSize(vui.ControlTextSize), s.FixedLineHeight(vui.ControlTextLine),
				s.TextColor(s.Palette.TextMuted), s.Wrap(true))
		})
	})
}

// splitPanel is one side of the split-pane demonstration.
func splitPanel(title, note string) {
	tk := theme.Of()
	ui.Column().Style(s.Height(180), s.Width(s.Fill), s.Padding(12), s.Gap(4), s.Background(tk.Surface)).Children(func() {
		ui.Text(title).Style(s.FontSize(vui.ControlTextSize), s.FixedLineHeight(vui.ControlTextLine), s.TextColor(tk.TextPrimary))
		demoui.NoteLine(note)
	})
}

// gridIcons is the icon set the grid sample cycles through.
var gridIcons = []string{"image", "file-text", "film", "folder", "layout-grid", "archive"}

// drawGridView shows the grid view sample: 24 items in a bounded box the grid
// scrolls in, and the chosen item below it.
func drawGridView(g *gallery) {
	tk := theme.Of()
	items := make([]int, 24)
	for i := range items {
		items[i] = i
	}
	ui.Column().Style(s.Gap(10)).Children(func() {
		ui.Box().Style(s.Height(260), s.Width(s.Fill)).Children(func() {
			vui.GridView(items, func(i int) int { return i }, vui.GridViewProps{
				MinWidth: 120,
				Height:   96,
				Label:    "项目网格",
			}, func(i int, _ ui.ListRow) {
				ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(6)).Children(func() {
					ui.Icon(vui.Icon(gridIcons[i%len(gridIcons)])).Style(
						s.FontSize(28), s.TextColor(tk.TextSecondary))
					ui.Textf("项目 %d", i+1).Style(s.FontSize(vui.MetaSize))
				})
			}).Select(g.gridSel)
		})
		ui.Show(func() bool { return g.gridSel.Get() >= 0 }, func() {
			ui.Text(func() string { return fmt.Sprintf("已选项目 %d", g.gridSel.Get()+1) }).Style(
				s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine), s.TextColor(s.Palette.TextMuted))
		}, func() {
			vui.Hint("未选择项目")
		})
	})
}

func drawCharts(g *gallery) {
	months := []string{"1月", "2月", "3月", "4月", "5月", "6月", "7月", "8月", "9月", "10月", "11月", "12月"}
	enterprise := []float64{32, 45, 41, 58, 66, 74, 70, 86, 94, 102, 118, 130}
	team := []float64{20, 26, 31, 29, 38, 45, 52, 49, 61, 68, 74, 82}
	personal := []float64{12, 18, 15, 24, 28, 25, 33, 39, 36, 44, 50, 58}
	seriesDefs := []struct {
		name   string
		values []float64
		area   bool
	}{
		{"企业版", enterprise, true},
		{"团队版", team, false},
		{"个人版", personal, false},
	}

	show := []*ui.Signal[bool]{ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal(true)}
	curveMode := ui.NewSignal(1)
	curves := []vui.ChartCurve{vui.ChartCurveLinear, vui.ChartCurveMonotone, vui.ChartCurveStepAfter}
	stackedMode := ui.NewSignal(0)

	ui.Column().Style(s.Gap(16)).Children(func() {
		ui.Row().Style(s.Gap(16), s.Wrap(false)).Children(func() {
			vui.Card(vui.CardProps{
				Header:      "饼图与环形图",
				Description: "悬停联动图例与扇区，点击固定选中；环形图在中心显示合计与当前项。",
			}, func() {
				ui.Column().Style(s.Gap(20)).Children(func() {
					vui.PieChart(vui.PieChartProps{
						Donut: true, Size: 172, CenterTitle: "总量", Label: "存储空间占比",
						Slices: []vui.PieSlice{
							{Name: "文档", Value: 42}, {Name: "图片", Value: 28}, {Name: "视频", Value: 18},
							{Name: "归档", Value: 12},
						},
						FormatValue: func(v float64) string { return fmt.Sprintf("%.0f GB", v) },
					})
					vui.PieChart(vui.PieChartProps{
						Size: 160, Label: "终端渠道占比",
						Slices: []vui.PieSlice{
							{Name: "桌面", Value: 56}, {Name: "移动", Value: 34}, {Name: "平板", Value: 10},
						},
					})
				})
			}).Style(s.Grow(1), s.Basis(0), s.MinWidth(0))

			vui.Card(vui.CardProps{
				Header:      "横向条形",
				Description: "类目自上而下排列，长标签不占横向空间；支持并列与堆叠。",
			}, func() {
				ui.Column().Style(s.Gap(12)).Children(func() {
					vui.BarChart(vui.BarChartProps{
						ChartProps: vui.ChartProps{
							Labels: []string{"企业客户支持", "数据同步服务", "移动端后台", "报表导出", "权限中心"},
							Height: 230, Tooltip: true, Label: "工单类型排行", TotalLabel: "合计",
							FormatValue: func(v float64) string { return fmt.Sprintf("%.0f 件", v) },
						},
						Series: []vui.ChartSeries{
							{Name: "处理中", Values: []float64{46, 38, 30, 24, 18}},
							{Name: "已解决", Values: []float64{32, 28, 22, 30, 26}},
						},
						Horizontal: true, Stacked: true,
					})
				})
			}).Style(s.Grow(1), s.Basis(0), s.MinWidth(0))
		})

		ui.Row().Style(s.Gap(16), s.Wrap(false)).Children(func() {
			vui.Card(vui.CardProps{Header: "分组、堆叠与百分比柱状", Description: "同一分类带上的并列、累加与份额构成"}, func() {
				ui.Column().Style(s.Gap(12)).Children(func() {
					seg := vui.Segmented(stackedMode, []string{"分组", "堆叠", "百分比"})
					seg.Label("柱状堆叠方式")
					ui.Dynamic(func() {
						mode := stackedMode.Get()
						p := vui.BarChartProps{
							ChartProps: vui.ChartProps{
								Labels: []string{"Q1", "Q2", "Q3", "Q4"}, Height: 200, Tooltip: true, Label: "季度订单", TotalLabel: "合计",
							},
							Series: []vui.ChartSeries{
								{Name: "直销", Values: []float64{42, 58, 51, 70}},
								{Name: "伙伴", Values: []float64{26, 31, 40, 45}},
								{Name: "线上", Values: []float64{18, 24, 29, 34}},
							},
							Stacked: mode == 1, Normalized: mode == 2,
						}
						if mode != 2 {
							p.FormatValue = func(v float64) string { return fmt.Sprintf("%.0f 单", v) }
						}
						vui.BarChart(p)
					})
				})
			}).Style(s.Grow(1), s.Basis(0), s.MinWidth(0))

			vui.Card(vui.CardProps{Header: "堆叠面积", Description: "系列按累计总量分层填充，不互相遮盖"}, func() {
				vui.LineChart(vui.LineChartProps{
					ChartProps: vui.ChartProps{
						Labels: []string{"1月", "2月", "3月", "4月", "5月", "6月"}, Height: 240, Tooltip: true, Label: "活跃用户构成", TotalLabel: "合计",
						FormatValue: func(v float64) string { return fmt.Sprintf("%.0f 千人", v) },
					},
					Series: []vui.ChartSeries{
						{Name: "免费版", Values: []float64{120, 135, 128, 150, 162, 178}, Curve: vui.ChartCurveMonotone},
						{Name: "团队版", Values: []float64{40, 48, 52, 60, 66, 74}, Curve: vui.ChartCurveMonotone},
						{Name: "企业版", Values: []float64{18, 22, 26, 30, 36, 42}, Curve: vui.ChartCurveMonotone},
					},
					Stacked: true,
				})
			}).Style(s.Grow(1), s.Basis(0), s.MinWidth(0))
		})

		vui.Card(vui.CardProps{
			Header:      "折线与曲线",
			Description: "图例点选可隐藏系列；悬停或键盘方向键选择分类查看共享 X 详情。",
		}, func() {
			ui.Column().Style(s.Gap(12)).Children(func() {
				ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12)).Children(func() {
					ui.Row().Style(s.Wrap(true), s.Align(s.Center), s.Gap(8)).Children(func() {
						for i, def := range seriesDefs {
							vui.Chip(def.name, vui.ChipProps{
								Selected: show[i], DotColor: theme.ChartSeries(i),
								OnClick: func() { show[i].Set(!show[i].Peek()) },
							})
						}
					})
					seg := vui.Segmented(curveMode, []string{"直线", "平滑", "阶梯"})
					seg.Label("曲线样式")
				})
				ui.Dynamic(func() {
					visible := make([]vui.ChartSeries, 0, len(seriesDefs))
					for i, def := range seriesDefs {
						if !show[i].Get() {
							continue
						}
						visible = append(visible, vui.ChartSeries{
							Name: def.name, Values: def.values, Area: def.area && curveMode.Get() != 2,
							Curve: curves[curveMode.Get()], Color: theme.ChartSeries(i),
						})
					}
					vui.LineChart(vui.LineChartProps{
						ChartProps: vui.ChartProps{
							Labels: months, Height: 200, Tooltip: true, Label: "月度收入趋势",
							FormatValue: func(v float64) string { return fmt.Sprintf("%.1f 万元", v) },
							Describe:    func(i int) string { return fmt.Sprintf("%s，查看该月各系列收入", months[i]) },
						},
						Series: visible,
					})
				})
			})
		})

		vui.Card(vui.CardProps{Header: "色阶循环", Description: "第 0 档跟随当前 accent，其余 7 档分类色，超过 8 系列循环"}, func() {
			ui.Row().Style(s.Gap(16), s.Align(s.Center), s.Wrap(true)).Children(func() {
				ui.Row().Style(s.Gap(6), s.Wrap(true)).Children(func() {
					for i := range 10 {
						ui.Box().Style(
							s.Width(24), s.Height(24), s.Radius(theme.RadiusSM),
							s.Background(theme.ChartSeries(i)),
						)
					}
				})
				vui.Hint("色阶不占用状态绿与状态红，反馈色仍只表达状态。")
			})
		})
	})
}
