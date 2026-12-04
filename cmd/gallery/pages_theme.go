package main

import (
	"github.com/egoist/mygo/ui"

	demoui "github.com/vleny/vleny-ui/cmd/internal/demoui"
	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
)

// roleField is one compiled theme field a reader can see: the token it takes
// and what MyGo paints with it.
type roleField struct {
	field, token, note string
	col                ui.Color
}

// roleSuggestions are the native Autocomplete's choices on the theme roles
// page. Its panel only shows while the field filters, so a screenshot sees
// the input's resting surface alone.
var roleSuggestions = []string{"上海", "北京", "深圳"}

// drawThemeRoles shows what the compiled theme paints: each field's token and
// color, a native MyGo control beside the kit wrapper that reads the same
// ramp, and the focus ring and the tooltip surface drawn from the theme's own
// values. The PNG renderer sends no input, so a ring that waits for a focus
// would never appear in a screenshot; the live gallery shows the real one.
func drawThemeRoles(g *gallery, c *ui.Context) {
	tk := theme.Of(c)
	th := c.Theme()
	ui.Column(c).Gap(20).Children(func() {
		demoui.InlineLabel(c, "编译主题的字段")
		roleFieldList(c, tk)
		sampleRow(c, "控件表面与描边：上为 MyGo 原生，下为本库封装", func() {
			ui.Column(c).Gap(12).Children(func() {
				ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
					demoui.InlineLabel(c, "MyGo")
					ui.Button(c, "按钮")
					ui.TextInput(c, &g.nativeText).Width(160)
					ui.NumberInput(c, &g.nativeNumber, 0, 100, 1)
					ui.Stepper(c, &g.nativeStep, 0, 20, 1)
					ui.Autocomplete(c, &g.nativeQuery, roleSuggestions).Width(160)
				})
				ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
					demoui.InlineLabel(c, "本库")
					vui.Button(c, "按钮", vui.ButtonProps{})
					vui.Input(c, &g.name, vui.InputProps{}).Width(160)
					vui.NumberField(c, &g.quantity, 0, 100, 1, vui.NumberFieldProps{Width: 160})
					vui.Stepper(c, &g.step, 0, 20, 1, vui.StepperProps{})
				})
			})
		})
		roleRingRow(c, tk)
		roleSurfaceRow(c, tk, th)
	})
}

// roleFieldList lists the fields a native widget reads, with the token each
// takes in this palette and the color that token has.
func roleFieldList(c *ui.Context, tk *theme.Tokens) {
	fields := []roleField{
		{"Background", "Canvas", "窗口底色，也是基座自建面板的填充", tk.Canvas},
		{"Surface", "ControlFill", "控件静止面：按钮、输入、步进器", tk.ControlFill},
		{"SurfaceHover", "Fill", "行与步进器箭头的悬停填充；保持不变", tk.Fill},
		{"SurfacePressed", "FillStrong", "无焦点选中行与令牌 chip；保持不变", tk.FillStrong},
		{"Border", "ControlStroke", "控件描边，也是面板边、分隔线与轨道", tk.ControlStroke},
		{"Focus", "TextPrimary", "焦点环：中性文字色，不跟 accent", tk.TextPrimary},
		{"Inverse", "SurfaceRaised", "原生 tooltip 与 toast 的表面", tk.SurfaceRaised},
	}
	ui.Column(c).FillWidth().Gap(10).Children(func() {
		for _, f := range fields {
			ui.Column(c).Gap(2).Children(func() {
				ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
					ui.Box(c).Size(20, 20).Shrink(0).Radius(tk.RadiusXS).
						Background(f.col).Border(1, tk.Border)
					ui.Text(c, f.field).FontSize(vui.ControlTextSize).
						FixedLineHeight(vui.ControlTextLine).
						TextColor(tk.TextPrimary).Width(120).SingleLine()
					ui.Text(c, f.token).FontSize(vui.MetaSize).
						FixedLineHeight(vui.MetaLine).
						TextColor(tk.TextSecondary).Width(120).SingleLine()
					ui.Text(c, demoui.HexColor(f.col)).FontSize(vui.MetaSize).
						FixedLineHeight(vui.MetaLine).
						TextColor(tk.TextTertiary).SingleLine()
				})
				ui.Text(c, f.note).FontSize(vui.MetaSize).
					FixedLineHeight(vui.MetaLine).TextColor(tk.TextTertiary).Wrap()
			})
		}
	})
}

// roleRingRow paints the focus ring from the compiled theme, beside the same
// box at rest, so the gap between the control and the ring shows.
func roleRingRow(c *ui.Context, tk *theme.Tokens) {
	ui.Column(c).Gap(12).Children(func() {
		demoui.InlineLabel(c, "焦点环")
		ui.Row(c).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
			roleRingSample(c, tk, "聚焦", true)
			roleRingSample(c, tk, "静止", false)
		})
		demoui.NoteLine(c, "基座给按钮、选择控件、标签页、行、步进器与滑块画环，文本输入没有；环是单笔描边，画在控件外侧。")
	})
}

// roleRingSample is a control-fill box, with the theme's ring drawn around it
// when ring is set.
func roleRingSample(c *ui.Context, tk *theme.Tokens, label string, ring bool) {
	radius := [4]float32{tk.RadiusSM, tk.RadiusSM, tk.RadiusSM, tk.RadiusSM}
	box := ui.Row(c).Height(vui.InlineHeight).PaddingX(12).AlignItems(ui.Center).
		Radius(tk.RadiusSM).Background(tk.ControlFill).Border(1, tk.ControlStroke)
	box.Children(func() { ui.Text(c, label) })
	if ring {
		box.DrawOver(func(p *ui.Painter, r ui.Rect) { p.FocusRing(r, radius) })
	}
}

// roleSurfaceRow puts the native tooltip surface, which MyGo reads from
// Inverse, beside the kit's own tooltip surface.
func roleSurfaceRow(c *ui.Context, tk *theme.Tokens, th *ui.Theme) {
	ui.Column(c).Gap(12).Children(func() {
		demoui.InlineLabel(c, "提示表面")
		ui.Row(c).Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
			roleTipSample(c, tk, "MyGo tooltip", th.Inverse, th.InverseText)
			roleTipSample(c, tk, "本库 Tooltip", tk.SurfaceRaised, tk.TextLabel)
		})
		demoui.NoteLine(c, "原生 tooltip 与 toast 读 Inverse，现在与本库 Tooltip 取同一块表面。")
	})
}

// roleTipSample is a tooltip's box: its surface and the text on it.
func roleTipSample(c *ui.Context, tk *theme.Tokens, label string, bg, fg ui.Color) {
	ui.Row(c).Padding(6, 10).Radius(tk.RadiusSM).
		Background(bg).Border(1, tk.BorderHairline).Children(func() {
		ui.Text(c, label).FontSize(tk.FontSizeSM).TextColor(fg)
	})
}
