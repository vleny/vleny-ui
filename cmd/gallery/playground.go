package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
)

// playInspectorWidth is the parameter column's width beside the live stage on
// a wide window. The stage takes the rest of the page column.
const playInspectorWidth float32 = 300

// playStagePad is the inset around the live sample inside the stage.
const playStagePad float32 = 24

// stageWidth caps a sample to the room the stage leaves, so a wide control or
// column folds to the phone column instead of spilling out of the stage.
func stageWidth(want float32) float32 {
	if !compact() {
		return want
	}
	if room := contentRoom(playStagePad); want > room {
		return room
	}
	return want
}

// playDef is one component's parameter bench: the inspector controls, the live
// sample they drive, the Go source those parameters write, and the reset that
// restores the defaults. The state lives on gallery.play: the kit keeps no
// demo state.
type playDef struct {
	params func(g *gallery, c *ui.Context)
	sample func(g *gallery, c *ui.Context)
	// code writes the current parameters as the Go source that draws the
	// same control. A nil code hides the copy action.
	code  func(g *gallery) string
	reset func(g *gallery)
	// wide stacks the inspector above the stage on every window width, for a
	// sample that needs the page column's full width such as a split pane.
	wide bool
}

// playground draws the bench under a component's base specimens: a header with
// the copy and reset actions, the parameter column and the live stage. A
// component without a bench draws only its specimens.
func (g *gallery) playground(id string) {
	def, ok := playDefs[id]
	if !ok {
		return
	}
	tk := theme.Of()
	panel := func(fill bool, body func()) ui.Element {
		// TODO(mygo 1.0): .Radius(tk.RadiusMD) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(tk.Surface) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Border(tk.BorderHairline) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		e := ui.Column().Style(s.Padding(12), s.Gap(12), s.Radius(tk.RadiusMD), s.Background(tk.Surface), s.BorderWidth(1), s.BorderColor(tk.BorderHairline))
		if fill {
			// TODO(mygo 1.0): .FillWidth is an attribute now: put s.FillWidth(…) in the element's Style, given a signal or a function of the state
			e.FillWidth()
		} else {
			// TODO(mygo 1.0): .Width is an attribute now: put s.Width(…) in the element's Style, given a signal or a function of the state
			e.Width(playInspectorWidth)
		}
		e.Children(body)
		return e
	}
	stage := func(fill bool) ui.Element {
		// TODO(mygo 1.0): .Radius(tk.RadiusMD) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(tk.SurfaceRaised) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Border(tk.BorderHairline) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		e := ui.Column().Style(s.MinHeight(200), s.Padding(playStagePad), s.Gap(12), s.Radius(tk.RadiusMD), s.Background(tk.SurfaceRaised), s.BorderWidth(1), s.BorderColor(tk.BorderHairline), s.Align(s.Center), s.Justify(s.Center))
		if fill {
			// TODO(mygo 1.0): .FillWidth is an attribute now: put s.FillWidth(…) in the element's Style, given a signal or a function of the state
			e.FillWidth()
		} else {
			// TODO(mygo 1.0): .MinWidth is an attribute now: put s.MinWidth(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
			e.Grow(1).MinWidth(0)
		}
		e.Children(func() { def.sample(g) })
		return e
	}

	actions := func() {
		if def.code != nil {
			if vui.SmallGhostButton("复制代码").Clicked() {
				g.copyPlayCode(def.code(g))
			}
		}
		if vui.SmallGhostButton("重置").Clicked() {
			def.reset(g)
		}
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if compact() {
			// A phone stacks the inspector above the stage, and every control in
			// it would be built on each frame of a scroll. Folding it leaves the
			// live stage on screen, and MyGo builds no panel body while the
			// disclosure is closed.
			vui.Collapsible(nil, vui.CollapsibleProps{
				Label:       "参数调试台",
				Description: "展开调整，改动即时生效",
			}, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
						ui.Box().Style(s.Grow(1))
						actions()
					})
					panel(true, func() { def.params(g) })
				})
			})
			stage(true)
			return
		}
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .TextColor(tk.TextPrimary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("参数调试台").Style(s.FontSize(vui.BodySize), s.FixedLineHeight(vui.BodyLine), s.FontWeight(s.Weight(
				vui.FontWeightSemibold)), s.TextColor(tk.TextPrimary), s.NoShrink(true))
			vui.Hint("改动即时生效")
			ui.Box().Style(s.Grow(1))
			actions()
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if def.wide {
			ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				panel(true, func() { def.params(g) })
				stage(true)
			})
			return
		}
		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Start)).Children(func() {
			panel(false, func() { def.params(g) })
			stage(false)
		})
	})
}

// copyPlayCode puts the generated snippet on the clipboard and reports it, so
// the bench doubles as a way to take a working call out of the gallery.
func (g *gallery) copyPlayCode(code string) {
	c := ui.Current()
	mygo.Clipboard.WriteText(code)
	c.AddToast(ui.Toast{
		Title:       "已复制示例代码",
		Description: code,
		Type:        "success",
		Timeout:     3 * time.Second,
	})
}

// tuneRow is one inspector line: a quiet caption and its control. The caption
// takes the free width so every control keeps the inspector's trailing edge.
// At phone width a fixed-width control leaves the caption too little room, so
// the caption takes a line of its own above the control.
func tuneRow(label string, control func()) {
	caption := func(takeFree bool) {
		// TODO(mygo 1.0): .TextColor(theme.Of().TextSecondary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		text := ui.Text(label).Style(s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine), s.TextColor(theme.Of().TextSecondary), s.SingleLine(true))
		if takeFree {
			// TODO(mygo 1.0): .Grow is an attribute now: put s.Grow(…) in the element's Style, given a signal or a function of the state
			text.Grow(1)
		}
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if compact() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
			caption(false)
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Grow(1))
				control()
			})
		})
		return
	}
	ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
		caption(true)
		control()
	})
}

// tuneSwitchRow is a boolean parameter.
func tuneSwitchRow(label string, v *bool) {
	tuneRow(label, func() {
		vui.Switch(v).Label(label)
	})
}

// tuneSegmentedRow is a short enum, drawn as a segmented switch of two or
// three short names.
func tuneSegmentedRow(label string, sel *int, names []string) {
	c := ui.Current()
	tuneRow(label, func() {
		// The key keeps the track apart from the select on the same bench:
		// two pointers as the same kind of state would otherwise be one. MyGo
		// takes the key from the context before the base is built.
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("tune-seg:" + label)
		vui.Segmented(sel, names).Label(label)
	})
}

// tuneSelectRow is a longer enum, drawn as a select so the inspector column
// keeps its width.
func tuneSelectRow(label string, sel *int, names []string) {
	c := ui.Current()
	tuneRow(label, func() {
		options := make([]vui.SelectOption[int], len(names))
		for i, name := range names {
			options[i] = vui.SelectOption[int]{Value: i, Label: name}
		}
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("tune-select:" + label)
		vui.Select(sel, options, vui.SelectProps{Width: 150})
	})
}

// tuneTextRow is a free-text parameter.
func tuneTextRow(label string, v *string) {
	tuneRow(label, func() {
		vui.Input(v, vui.InputProps{}).Width(150)
	})
}

// tuneSliderRow is a number parameter with its value beside the caption and
// the slider under them, where the track has the column's full width.
func tuneSliderRow(label string, v *float64, lo, hi, step float64, format func(float64) string) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .TextColor(theme.Of().TextSecondary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(label).Style(s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine), s.TextColor(theme.Of().TextSecondary), s.Grow(1), s.SingleLine(true))
			// TODO(mygo 1.0): .TextColor(theme.Of().TextTertiary) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(format(*v)).Style(s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine), s.TextColor(theme.Of().TextTertiary), s.FontFeatures("tnum"), s.SingleLine(true))
		})
		vui.Slider(v, lo, hi, vui.SliderProps{Step: step}).Label(label)
	})
}

// disabledCode appends the disabled call when the bench has it on, so copied
// code stays as short as the parameters allow.
func disabledCode(disabled bool) string {
	if disabled {
		return ".Disabled(true)"
	}
	return ""
}

// playGlyph returns the icon a boolean parameter enables, or nil for none.
func playGlyph(on bool, name string) *ui.SVG {
	if !on {
		return nil
	}
	return vui.Icon(name)
}

// playDot returns the dot color a boolean parameter enables, or a zero color
// for none.
func playDot(on bool, col s.Color) s.Color {
	if !on {
		return s.Color{}
	}
	return col
}

// intFormat labels a count or a DIP measure beside its slider, without a
// fractional part.
func intFormat(v float64) string { return fmt.Sprintf("%.0f", v) }

// numCode writes a number for Go source: whole values keep no decimal point,
// so a copied call reads as 1 rather than 1.000000.
func numCode(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

// quotedList writes names as a Go string literal list for the copied code.
func quotedList(names []string) string {
	quoted := make([]string, len(names))
	for i, name := range names {
		quoted[i] = strconv.Quote(name)
	}
	return strings.Join(quoted, ", ")
}

// clampInt keeps i inside [lo, hi], so a slider draft never indexes past the
// list it selects from.
func clampInt(i, lo, hi int) int {
	if i < lo {
		return lo
	}
	if i > hi {
		return hi
	}
	return i
}
