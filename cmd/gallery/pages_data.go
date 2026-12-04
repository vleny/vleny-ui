package main

import (
	"fmt"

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

func drawBadges(g *gallery, c *ui.Context) {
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
}

func drawTags(g *gallery, c *ui.Context) {
	tk := theme.Of(c)
	ui.Column(c).Gap(10).Children(func() {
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
}

func drawAvatars(g *gallery, c *ui.Context) {
	ui.Row(c).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
		vui.Avatar(c, "Ada Lovelace", nil, vui.AvatarProps{Size: 24})
		vui.Avatar(c, "Grace Hopper", nil, vui.AvatarProps{})
		vui.Avatar(c, "Linus Torvalds", nil, vui.AvatarProps{Size: 48})
		vui.Avatar(c, "林", nil, vui.AvatarProps{Size: 32})
	})
}

func drawMetrics(g *gallery, c *ui.Context) {
	metricCards(c,
		func() {
			demoui.MetricCard(c, "128", "项目", "按状态分组", "项目数", nil)
		},
		func() {
			demoui.MetricCard(c, "92%", "完成率", "较上周 +4", "完成率", nil)
		},
		func() {
			demoui.MetricCard(c, "3", "问题", "需要处理", "问题数", nil)
		},
	)
}

func drawReadonlyTable(g *gallery, c *ui.Context) {
	tk := theme.Of(c)
	ui.Column(c).Gap(8).Children(func() {
		cols := []vui.TableCol{
			{Title: "文件"},
			{Title: "大小", Width: 90, Align: ui.End},
			{Title: "状态", Width: 90, Align: ui.End},
			{Title: "说明", Width: 220},
		}
		if compact(c) {
			// The fixed columns alone are wider than the page, so the
			// phone drops the free-text note and keeps the facts.
			cols = []vui.TableCol{
				{Title: "文件"},
				{Title: "大小", Width: 64, Align: ui.End},
				{Title: "状态", Width: 56, Align: ui.End},
			}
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
					vui.TableCell(c, cols[col], row.name, tk.TextPrimary)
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
}

func drawDataTable(g *gallery, c *ui.Context) {
	ui.Column(c).Gap(8).Children(func() {
		columns := []ui.TableColumn{
			{Title: "名称", ID: "name", Width: 220},
			{Title: "类型", ID: "kind", Width: 110},
			{Title: "大小", ID: "size", Width: 100, Align: ui.End},
			{Title: "修改时间", ID: "modified", Width: 150},
		}
		if compact(c) {
			// The table clips columns past its width, so the phone shows
			// the name (sharing what is left) and the two fixed columns.
			columns = []ui.TableColumn{
				{Title: "名称", ID: "name", Width: 0},
				{Title: "类型", ID: "kind", Width: 80},
				{Title: "大小", ID: "size", Width: 60, Align: ui.End},
			}
		}
		ui.Column(c).Height(320).FillWidth().Children(func() {
			vui.DataTable(c, &g.table, vui.DataTableProps{
				Columns: columns,
				Rows:    len(demoFiles),
				Label:   "文件数据表格",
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
			demoui.NoteLine(c, "已选择："+demoFiles[g.tableRow].name)
		} else {
			vui.Hint(c, "尚未选择行。")
		}
	})
}

func drawListView(g *gallery, c *ui.Context) {
	tk := theme.Of(c)
	ui.Column(c).Gap(8).Children(func() {
		ui.Column(c).Height(320).FillWidth().Children(func() {
			vui.ListView(c, &g.list, vui.ListViewProps{
				Count: len(demoFiles),
				Label: "文件列表",
			}, func(row ui.ListRow) {
				f := demoFiles[row.Index]
				ui.Row(row.Context).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
					vui.Lucide(row.Context, "file", 16, tk.TextTertiary)
					ui.Column(row.Context).Gap(2).Grow(1).Children(func() {
						ui.Text(row.Context, f.name).FontSize(vui.ControlTextSize).
							SingleLine().TextColor(tk.TextPrimary)
						ui.Text(row.Context, f.kind+" · "+f.size).
							FontSize(vui.MetaSize).FixedLineHeight(vui.MetaLine).
							SingleLine().TextColor(tk.TextSecondary)
					})
					if !compact(c) {
						ui.Text(row.Context, f.modified).
							FontSize(vui.MetaSize).FixedLineHeight(vui.MetaLine).
							TextColor(tk.TextTertiary)
					}
				})
			})
		})
		if g.listRow >= 0 && g.listRow < len(demoFiles) {
			demoui.NoteLine(c, "已选择："+demoFiles[g.listRow].name)
		} else {
			vui.Hint(c, "点击一行选择；方向键与 Home/End 移动选择。")
		}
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

// infoBarDemoKey holds the demo info bar's open state on the page root.
type infoBarDemoKey struct{}

func drawMessages(g *gallery, c *ui.Context) {
	open := ui.Local(c.Root(), infoBarDemoKey{}, func() bool { return true })
	ui.Column(c).Gap(12).Children(func() {
		vui.InfoBar(c, vui.InfoBarProps{
			Tone:       vui.ToneWarning,
			Open:       *open,
			CloseLabel: "关闭这条消息",
			OnClose:    func() { *open = false },
		}, func(fg ui.Color) {
			ui.Text(c, "连接较慢，部分内容可能延迟。").
				FontSize(vui.ControlTextSize).FixedLineHeight(vui.ControlTextLine).
				TextColor(fg)
		})
		ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
			if vui.SecondaryButton(c, "重新显示").Clicked() {
				*open = true
			}
			vui.Hint(c, "点消息条尾端的关闭按钮，观察高度伸缩把下方内容推开与合拢。")
		})
		ui.Column(c).Gap(8).Children(func() {
			overviewMessage(c, vui.ToneInfo, "这是一条信息消息。")
			overviewMessage(c, vui.ToneSuccess, "保存成功，所有更改已写入。")
			overviewMessage(c, vui.ToneWarning, "连接较慢，部分内容可能延迟。")
			overviewMessage(c, vui.ToneError, "同步失败，请检查网络连接。")
		})
	})
}

func drawProgress(g *gallery, c *ui.Context) {
	tk := theme.Of(c)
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
}

func drawLoading(g *gallery, c *ui.Context) {
	spinner := func() {
		demoui.InlineLabel(c, "Spinner")
		ui.Row(c).Gap(16).AlignItems(ui.Center).Children(func() {
			for _, size := range []float32{16, 20, 28} {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					vui.Spinner(c, size).Label("加载中")
					demoui.InlineLabel(c, fmt.Sprintf("%.0f", size))
				})
			}
		})
	}
	skeletons := func() {
		demoui.InlineLabel(c, "Skeleton")
		vui.Skeleton(c, 240, 16)
		vui.SkeletonText(c, 3)
	}
	if compact(c) {
		// The 360-wide skeleton column does not fit beside the spinners,
		// so the two families take a row each.
		ui.Column(c).Gap(16).Children(func() {
			ui.Column(c).Gap(8).Children(spinner)
			ui.Column(c).Gap(12).Children(skeletons)
		})
		return
	}
	ui.Row(c).FillWidth().Gap(32).AlignItems(ui.Start).Children(func() {
		ui.Column(c).Gap(8).Children(spinner)
		ui.Column(c).Width(360).Gap(12).Children(skeletons)
	})
}

func drawEmpty(g *gallery, c *ui.Context) {
	tk := theme.Of(c)
	ui.Column(c).Gap(8).Children(func() {
		ui.Column(c).Height(220).FillWidth().Radius(tk.RadiusLG).
			Background(tk.SurfaceRaised).Children(func() {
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
			demoui.NoteLine(c, "最近动作："+g.lastAction)
		}
	})
}

func drawTypeScale(g *gallery, c *ui.Context) {
	tk := theme.Of(c)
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
					FixedLineHeight(step.line).TextColor(tk.TextPrimary)
				ui.Box(c).Grow(1)
				ui.Text(c, fmt.Sprintf("%s · %.0f/%.0f", step.name, step.size, step.line)).
					FontSize(vui.MetaSize).FixedLineHeight(vui.MetaLine).
					TextColor(tk.TextTertiary)
			})
		}
	})
}

func drawPaletteSheet(g *gallery, c *ui.Context) {
	tk := theme.Of(c)
	ui.Row(c).Wrap().Gap(12).Children(func() {
		for _, token := range []struct {
			name string
			col  ui.Color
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
			ui.Column(c).Width(150).Gap(2).Children(func() {
				ui.Box(c).Height(28).FillWidth().Radius(tk.RadiusSM).
					Background(token.col).Border(1, tk.Border)
				ui.Text(c, token.name).FontSize(vui.MetaSize).
					FixedLineHeight(vui.MetaLine).TextColor(tk.TextPrimary).SingleLine()
				ui.Text(c, demoui.HexColor(token.col)).FontSize(vui.MetaSize).
					FixedLineHeight(vui.MetaLine).TextColor(tk.TextTertiary).SingleLine()
			})
		}
	})
}

func drawSplit(g *gallery, c *ui.Context) {
	if compact(c) {
		// A 240-wide first pane leaves the second one a few pixels at
		// phone width; stack the two panes and drop the divider.
		ui.Column(c).Gap(12).Children(func() {
			splitPanel(c, "第一栏", "双栏分隔，拖动中间的分隔线。")
			splitPanel(c, "第二栏", "双击分隔线回到 240 DIP。")
		})
		vui.Hint(c, "窄窗下两栏上下排列；宽窗口才显示可拖动的分隔线。")
		return
	}
	vui.SplitPane(c, &g.splitSize, vui.SplitPaneProps{Reset: 240},
		func() { splitPanel(c, "第一栏", "双栏分隔，拖动中间的分隔线。") },
		func() { splitPanel(c, "第二栏", "双击分隔线回到 240 DIP。") },
	)
}

func drawDividers(g *gallery, c *ui.Context) {
	ui.Column(c).Gap(12).Children(func() {
		vui.Divider(c)
		actions := func() {
			vui.SecondaryButton(c, "左组")
			vui.ColumnRule(c)
			vui.SecondaryButton(c, "右组")
		}
		shortcuts := func() {
			demoui.InlineLabel(c, "快捷键")
			vui.Keycap(c, "Ctrl")
			vui.Keycap(c, "Shift")
			vui.Keycap(c, "P")
		}
		if compact(c) {
			// The trailing shortcut row keeps its keycaps on two rows
			// instead of shrinking them to one letter per line.
			ui.Column(c).Gap(8).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(actions)
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(shortcuts)
			})
		} else {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				actions()
				ui.Box(c).Grow(1)
				shortcuts()
			})
		}
		vui.Divider(c)
	})
}

func drawCards(g *gallery, c *ui.Context) {
	tk := theme.Of(c)
	cardWidth := sampleWidth(c, 200)
	ui.Column(c).Gap(8).Children(func() {
		demoui.InlineLabel(c, "填充 · 描边 · 安静")
		ui.Row(c).Wrap().Gap(12).AlignItems(ui.Stretch).Children(func() {
			vui.Card(c, vui.CardProps{
				Header:      "发布",
				Description: "把构建推到集群。",
				Icon:        vui.Icon("rocket"),
				Footer: func() {
					vui.SecondaryButton(c, "查看")
				},
			}, func() {
				vui.Hint(c, "最近一次：12 分钟前")
			}).Width(cardWidth)
			vui.Card(c, vui.CardProps{
				Header:      "审计",
				Description: "检查最近的访问记录。",
				Icon:        vui.Icon("shield-check"),
				Appearance:  vui.CardOutline,
				Footer: func() {
					vui.SecondaryButton(c, "打开")
				},
			}, func() {
				vui.Hint(c, "上周 42 次访问")
			}).Width(cardWidth)
			vui.Card(c, vui.CardProps{
				Header:      "缓存",
				Description: "2.4 GB 缩略图。",
				Icon:        vui.Icon("database"),
				Appearance:  vui.CardSubtle,
			}, func() {
				vui.Hint(c, "上次清理：昨天")
			}).Width(cardWidth)
		})
	})
	ui.Column(c).Gap(8).Children(func() {
		demoui.InlineLabel(c, "可点击 + 预览")
		vui.Card(c, vui.CardProps{
			Header:      "本月报告",
			Description: "打开报表查看趋势。",
			Preview: func() {
				ui.Column(c).FillWidth().Height(88).Background(tk.FillSubtle).
					Justify(ui.Center).AlignItems(ui.Center).Children(func() {
					vui.Lucide(c, "chart-line", 28, tk.Icon)
				})
			},
			OnClick: func() {
				g.lastAction = "卡片：打开本月报告"
			},
		}, nil).Width(sampleWidth(c, 300))
	})
	ui.Column(c).Gap(8).Children(func() {
		demoui.InlineLabel(c, "头部操作 · 元信息 · 分栏页脚")
		ui.Row(c).Wrap().Gap(12).AlignItems(ui.Stretch).Children(func() {
			vui.Card(c, vui.CardProps{
				Header:      "迁移数据表",
				Description: "把旧集群的表复制到新集群。",
				Icon:        vui.Icon("database"),
				HeaderActions: func() {
					if vui.ActionIcon(c, vui.Icon("ellipsis"), vui.ActionIconProps{
						Title: "更多操作",
					}).Clicked() {
						g.lastAction = "卡片：更多操作"
					}
				},
				Meta: func() {
					vui.Badge(c, "进行中", vui.BadgeProps{Tone: vui.ToneInfo})
					vui.Badge(c, "P1", vui.BadgeProps{Tone: vui.ToneWarning})
				},
				Footer: func() {
					vui.Hint(c, "截止 18:00")
				},
				FooterActions: func() {
					vui.SecondaryButton(c, "暂停")
					vui.PrimaryButton(c, "查看")
				},
			}, func() {
				vui.Hint(c, "已复制 12 / 30 张表")
			}).Width(sampleWidth(c, 360))
			vui.Card(c, vui.CardProps{
				Leading: func() {
					vui.Avatar(c, "Ada Lovelace", nil, vui.AvatarProps{Size: 32})
				},
				Header:      "Ada Lovelace",
				Description: "负责这次迁移。",
				FooterActions: func() {
					vui.SecondaryButton(c, "分配")
				},
			}, func() {
				vui.Hint(c, "手上有 3 个任务")
			}).Width(cardWidth)
		})
	})
	if g.lastAction != "" {
		demoui.NoteLine(c, "最近动作："+g.lastAction)
	}
}

func drawSettings(g *gallery, c *ui.Context) {
	ui.Column(c).Gap(8).Children(func() {
		vui.SettingsCard(c, vui.SettingsCardProps{
			Header:      "同步",
			Description: "在后台保持文件一致。",
			Icon:        vui.Icon("refresh-cw"),
		}, func() {
			vui.Switch(c, &g.settingsSync).Label("同步")
		})
		vui.SettingsCard(c, vui.SettingsCardProps{
			Header:      "网络设置",
			Description: "代理、DNS 与证书。",
			Icon:        vui.Icon("wifi"),
			OnClick: func() {
				g.lastAction = "设置卡：打开网络设置"
			},
		}, nil)
		vui.SettingsExpander(c, &g.settingsOpen, vui.SettingsExpanderProps{
			Header:       "高级",
			Description:  "较少改动的选项。",
			Icon:         vui.Icon("settings"),
			ChevronLabel: "展开高级设置",
		}, func() {
			if vui.SecondaryButton(c, "管理").Clicked() {
				g.lastAction = "展开器头部：管理"
			}
		}, func() {
			vui.SettingsItem(c, vui.SettingsCardProps{
				Header:      "Wi-Fi",
				Description: "连接到已知网络。",
			}, func() {
				vui.Switch(c, &g.settingsWifi).Label("Wi-Fi")
			})
			vui.SettingsItem(c, vui.SettingsCardProps{
				Header:      "自动备份",
				Description: "关闭后只保留本地副本。",
			}, func() {
				vui.Switch(c, &g.settingsBackup).Label("自动备份")
			})
			vui.SettingsItem(c, vui.SettingsCardProps{
				Header:      "清除缓存",
				Description: "删除下载的缩略图。",
				OnClick: func() {
					g.lastAction = "设置项：清除缓存"
				},
			}, nil)
		})
		if g.lastAction != "" {
			demoui.NoteLine(c, "最近动作："+g.lastAction)
		}
	})
}

// splitPanel is one side of the split-pane demonstration.
func splitPanel(c *ui.Context, title, note string) {
	tk := theme.Of(c)
	ui.Column(c).Height(180).FillWidth().Padding(12).Gap(4).
		Background(tk.Surface).Children(func() {
		ui.Text(c, title).FontSize(vui.ControlTextSize).
			FixedLineHeight(vui.ControlTextLine).TextColor(tk.TextPrimary)
		demoui.NoteLine(c, note)
	})
}
