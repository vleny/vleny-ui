package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	demoui "github.com/vleny/vleny-ui/cmd/internal/demoui"
	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
)

// roleField is one compiled theme field a reader can see: the token it takes
// and what MyGo paints with it.
type roleField struct {
	field, token, note string
	col                s.Color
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
func drawThemeRoles(g *gallery) {
	c := ui.Current()
	tk := theme.Of()
	th := c.Theme()
	ui.Column().Style(s.Gap(20)).Children(func() {
		demoui.InlineLabel("编译主题的字段")
		roleFieldList(tk)
		sampleRow("控件表面与描边：上为 MyGo 原生，下为本库封装", func() {
			ui.Column().Style(s.Gap(12)).Children(func() {
				ui.Row().Style(s.Wrap(true), s.Gap(8), s.Align(s.Center)).Children(func() {
					demoui.InlineLabel("MyGo")
					ui.Button("按钮")
					// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep g.nativeText in a *ui.Signal and pass it
					ui.TextInput(&g.nativeText).Style(s.Width(160))
					// TODO(mygo 1.0): ui.NumberInput takes a signal in 1.0, not a pointer: keep g.nativeNumber in a *ui.Signal and pass it
					ui.NumberInput(&g.nativeNumber, 0, 100, 1)
					// TODO(mygo 1.0): ui.Stepper takes a signal in 1.0, not a pointer: keep g.nativeStep in a *ui.Signal and pass it
					ui.Stepper(&g.nativeStep, 0, 20, 1)
					// TODO(mygo 1.0): ui.Autocomplete takes a signal in 1.0, not a pointer: keep g.nativeQuery in a *ui.Signal and pass it
					ui.Autocomplete(&g.nativeQuery, roleSuggestions).Style(s.Width(160))
				})
				ui.Row().Style(s.Wrap(true), s.Gap(8), s.Align(s.Center)).Children(func() {
					demoui.InlineLabel("本库")
					vui.Button("按钮", vui.ButtonProps{})
					vui.Input(&g.name, vui.InputProps{}).Width(160)
					vui.NumberField(&g.quantity, 0, 100, 1, vui.NumberFieldProps{Width: 160})
					vui.Stepper(&g.step, 0, 20, 1, vui.StepperProps{})
				})
			})
		})
		roleRingRow(tk)
		roleSurfaceRow(tk, th)
	})
}

// roleFieldList lists the fields a native widget reads, with the token each
// takes in this palette and the color that token has.
func roleFieldList(tk *theme.Tokens) {
	fields := []roleField{
		{"Background", "Canvas", "窗口底色，也是基座自建面板的填充", tk.Canvas},
		{"Surface", "ControlFill", "控件静止面：按钮、输入、步进器", tk.ControlFill},
		{"SurfaceHover", "Fill", "行与步进器箭头的悬停填充；保持不变", tk.Fill},
		{"SurfacePressed", "FillStrong", "无焦点选中行与令牌 chip；保持不变", tk.FillStrong},
		{"Border", "ControlStroke", "控件描边，也是面板边、分隔线与轨道", tk.ControlStroke},
		{"Focus", "TextPrimary", "焦点环：中性文字色，不跟 accent", tk.TextPrimary},
		{"Inverse", "SurfaceRaised", "原生 tooltip 与 toast 的表面", tk.SurfaceRaised},
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for _, f := range fields {
			ui.Column().Style(s.Gap(2)).Children(func() {
				ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
					// TODO(mygo 1.0): .Radius(tk.RadiusXS) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Background(f.col) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Border(tk.Border) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Size(20, 20).Style(s.NoShrink(true), s.Radius(tk.RadiusXS), s.Background(f.col), s.BorderWidth(1), s.BorderColor(tk.Border))
					// TODO(mygo 1.0): .TextColor(tk.TextPrimary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(f.field).Style(s.FontSize(vui.ControlTextSize), s.FixedLineHeight(vui.ControlTextLine), s.TextColor(tk.TextPrimary), s.Width(120), s.SingleLine(true))
					// TODO(mygo 1.0): .TextColor(tk.TextSecondary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(f.token).Style(s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine), s.TextColor(tk.TextSecondary), s.Width(120), s.SingleLine(true))
					// TODO(mygo 1.0): .TextColor(tk.TextTertiary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(demoui.HexColor(f.col)).Style(s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine), s.TextColor(tk.TextTertiary), s.SingleLine(true))
				})
				// TODO(mygo 1.0): .TextColor(tk.TextTertiary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(f.note).Style(s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine), s.TextColor(tk.TextTertiary))
			})
		}
	})
}

// roleRingRow paints the focus ring from the compiled theme, beside the same
// box at rest, so the gap between the control and the ring shows.
func roleRingRow(tk *theme.Tokens) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		demoui.InlineLabel("焦点环")
		ui.Row().Style(s.Wrap(true), s.Gap(12), s.Align(s.Center)).Children(func() {
			roleRingSample(tk, "聚焦", true)
			roleRingSample(tk, "静止", false)
		})
		demoui.NoteLine("基座给按钮、选择控件、标签页、行、步进器与滑块画环，文本输入没有；环是单笔描边，画在控件外侧。")
	})
}

// roleRingSample is a control-fill box, with the theme's ring drawn around it
// when ring is set.
func roleRingSample(tk *theme.Tokens, label string, ring bool) {
	radius := [4]float32{tk.RadiusSM, tk.RadiusSM, tk.RadiusSM, tk.RadiusSM}
	// TODO(mygo 1.0): .Radius(tk.RadiusSM) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(tk.ControlFill) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(tk.ControlStroke) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	box := ui.Row().Style(s.Height(vui.InlineHeight), s.Padding(0, 12, 0, 12), s.Align(s.Center), s.Radius(tk.RadiusSM), s.Background(tk.ControlFill), s.BorderWidth(1), s.BorderColor(tk.ControlStroke))
	box.Children(func() { ui.Text(label) })
	if ring {
		box.DrawOver(func(p *ui.Painter, r ui.Rect) { p.FocusRing(r, radius) })
	}
}

// roleSurfaceRow puts the native tooltip surface, which MyGo reads from
// Inverse, beside the kit's own tooltip surface.
func roleSurfaceRow(tk *theme.Tokens, th *ui.Theme) {
	ui.Column().Style(s.Gap(12)).Children(func() {
		demoui.InlineLabel("提示表面")
		ui.Row().Style(s.Wrap(true), s.Gap(12), s.Align(s.Center)).Children(func() {
			roleTipSample(tk, "MyGo tooltip", th.Inverse, th.InverseText)
			roleTipSample(tk, "本库 Tooltip", tk.SurfaceRaised, tk.TextLabel)
		})
		demoui.NoteLine("原生 tooltip 与 toast 读 Inverse，现在与本库 Tooltip 取同一块表面。")
	})
}

// roleTipSample is a tooltip's box: its surface and the text on it.
func roleTipSample(tk *theme.Tokens, label string, bg, fg s.Color) {
	// TODO(mygo 1.0): .Radius(tk.RadiusSM) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(tk.BorderHairline) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(s.Padding(6, 10), s.Radius(tk.RadiusSM), s.Background(bg), s.BorderWidth(1), s.BorderColor(tk.BorderHairline)).Children(func() {
		// TODO(mygo 1.0): .FontSize(tk.FontSizeSM) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(s.FontSize(tk.FontSizeSM), s.TextColor(fg))
	})
}
