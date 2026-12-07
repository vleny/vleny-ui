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
	params func(g *gallery)
	sample func(g *gallery)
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
	panel := func(fill bool, body func()) ui.Element {
		attrs := []s.Attr{s.Padding(12), s.Gap(12), s.Dynamic(func() s.Attr {
			tk := theme.Of()
			return s.Of(s.Radius(tk.RadiusMD), s.Background(tk.Surface), s.BorderColor(tk.BorderHairline))
		}), s.BorderWidth(1)}
		if fill {
			attrs = append(attrs, s.Width(s.Fill))
		} else {
			attrs = append(attrs, s.Width(playInspectorWidth))
		}
		e := ui.Column().Style(attrs...)
		e.Children(body)
		return e
	}
	stage := func(fill bool) ui.Element {
		attrs := []s.Attr{
			s.MinHeight(200), s.Padding(playStagePad), s.Gap(12),
			s.Dynamic(func() s.Attr {
				tk := theme.Of()
				return s.Of(s.Radius(tk.RadiusMD), s.Background(tk.SurfaceRaised), s.BorderColor(tk.BorderHairline))
			}),
			s.BorderWidth(1), s.Align(s.Center), s.Justify(s.Center),
		}
		if fill {
			attrs = append(attrs, s.Width(s.Fill))
		} else {
			attrs = append(attrs, s.Grow(1), s.MinWidth(0))
		}
		e := ui.Column().Style(attrs...)
		// The sample is rebuilt when a construction-time parameter changes:
		// the bench's sample reads those signals to subscribe.
		e.Children(func() { ui.Dynamic(func() { def.sample(g) }) })
		return e
	}

	actions := func() {
		if def.code != nil {
			vui.SmallGhostButton("复制代码").OnClick(func() {
				g.copyPlayCode(def.code(g))
			})
		}
		vui.SmallGhostButton("重置").OnClick(func() {
			def.reset(g)
		})
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
		if compact() {
			// A phone stacks the inspector above the stage, and every control
			// in it would be built on each rebuild of the page. Folding it
			// leaves the live stage on screen.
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
			ui.Text("参数调试台").Style(s.FontSize(vui.BodySize), s.FixedLineHeight(vui.BodyLine), s.FontWeight(s.Weight(vui.FontWeightSemibold)), s.TextColor(s.Palette.Text), s.NoShrink(true))
			vui.Hint("改动即时生效")
			ui.Box().Style(s.Grow(1))
			actions()
		})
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
	mygo.Clipboard.WriteText(code)
	ui.Current().AddToast(ui.Toast{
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
		attrs := []s.Attr{s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine), s.TextColor(s.Palette.TextMuted), s.SingleLine(true)}
		if takeFree {
			attrs = append(attrs, s.Grow(1))
		}
		ui.Text(label).Style(attrs...)
	}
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
func tuneSwitchRow(label string, v *ui.Signal[bool]) {
	tuneRow(label, func() {
		vui.Switch(v).Label(label)
	})
}

// tuneSegmentedRow is a short enum, drawn as a segmented switch of two or
// three short names.
func tuneSegmentedRow(label string, sel *ui.Signal[int], names []string) {
	tuneRow(label, func() {
		vui.Segmented(sel, names).Label(label).Key("tune-seg:" + label)
	})
}

// tuneSelectRow is a longer enum, drawn as a select so the inspector column
// keeps its width.
func tuneSelectRow(label string, sel *ui.Signal[int], names []string) {
	tuneRow(label, func() {
		options := make([]vui.SelectOption[int], len(names))
		for i, name := range names {
			options[i] = vui.SelectOption[int]{Value: i, Label: name}
		}
		vui.Select(sel, options, vui.SelectProps{Width: 150}).Key("tune-select:" + label)
	})
}

// tuneTextRow is a free-text parameter.
func tuneTextRow(label string, v *ui.Signal[string]) {
	tuneRow(label, func() {
		vui.Input(v, vui.InputProps{}).Style(s.Width(150))
	})
}

// tuneSliderRow is a number parameter with its value beside the caption and
// the slider under them, where the track has the column's full width.
func tuneSliderRow(label string, v *ui.Signal[float64], lo, hi, step float64, format func(float64) string) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Text(label).Style(s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine), s.TextColor(s.Palette.TextMuted), s.Grow(1), s.SingleLine(true))
			ui.Text(func() string { return format(v.Get()) }).Style(s.FontSize(vui.MetaSize), s.FixedLineHeight(vui.MetaLine), s.TextColor(func() s.Color { return theme.Of().TextTertiary }), s.FontFeatures("tnum"), s.SingleLine(true))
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
