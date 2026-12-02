package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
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
func stageWidth(c *ui.Context, want float32) float32 {
	if !compact(c) {
		return want
	}
	if room := contentRoom(c, playStagePad); want > room {
		return room
	}
	return want
}

// playDef is one component's parameter bench: the inspector controls, the live
// sample they drive, the Go source those parameters write, and the reset that
// restores the defaults. The state lives on gallery.play: the kit keeps no
// demo state (L-004).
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
func (g *gallery) playground(c *ui.Context, id string) {
	def, ok := playDefs[id]
	if !ok {
		return
	}
	tk := theme.Of(c)
	panel := func(fill bool, body func()) ui.Element {
		e := ui.Column(c).Padding(12).Gap(12).
			Radius(tk.RadiusMD).Background(tk.Surface).Border(1, tk.BorderHairline)
		if fill {
			e.FillWidth()
		} else {
			e.Width(playInspectorWidth)
		}
		e.Children(body)
		return e
	}
	stage := func(fill bool) ui.Element {
		e := ui.Column(c).MinHeight(200).Padding(playStagePad).Gap(12).
			Radius(tk.RadiusMD).Background(tk.SurfaceRaised).
			Border(1, tk.BorderHairline).AlignItems(ui.Center).Justify(ui.Center)
		if fill {
			e.FillWidth()
		} else {
			e.Grow(1).MinWidth(0)
		}
		e.Children(func() { def.sample(g, c) })
		return e
	}

	actions := func() {
		if def.code != nil {
			if vui.SmallGhostButton(c, "复制代码").Clicked() {
				g.copyPlayCode(c, def.code(g))
			}
		}
		if vui.SmallGhostButton(c, "重置").Clicked() {
			def.reset(g)
		}
	}
	ui.Column(c).FillWidth().Gap(12).Children(func() {
		if compact(c) {
			// A phone stacks the inspector above the stage, and every control in
			// it would be built on each frame of a scroll. Folding it leaves the
			// live stage on screen, and MyGo builds no panel body while the
			// disclosure is closed.
			vui.Collapsible(c, nil, vui.CollapsibleProps{
				Label:       "参数调试台",
				Description: "展开调整，改动即时生效",
			}, func() {
				ui.Column(c).FillWidth().Gap(12).Children(func() {
					ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
						ui.Box(c).Grow(1)
						actions()
					})
					panel(true, func() { def.params(g, c) })
				})
			})
			stage(true)
			return
		}
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "参数调试台").FontSize(vui.BodySize).
				FixedLineHeight(vui.BodyLine).FontWeight(vui.FontWeightSemibold).
				TextColor(tk.TextPrimary).Shrink(0)
			vui.Hint(c, "改动即时生效")
			ui.Box(c).Grow(1)
			actions()
		})
		if def.wide {
			ui.Column(c).FillWidth().Gap(12).Children(func() {
				panel(true, func() { def.params(g, c) })
				stage(true)
			})
			return
		}
		ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Start).Children(func() {
			panel(false, func() { def.params(g, c) })
			stage(false)
		})
	})
}

// copyPlayCode puts the generated snippet on the clipboard and reports it, so
// the bench doubles as a way to take a working call out of the gallery.
func (g *gallery) copyPlayCode(c *ui.Context, code string) {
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
func tuneRow(c *ui.Context, label string, control func()) {
	caption := func(takeFree bool) {
		text := ui.Text(c, label).FontSize(vui.MetaSize).FixedLineHeight(vui.MetaLine).
			TextColor(theme.Of(c).TextSecondary).SingleLine()
		if takeFree {
			text.Grow(1)
		}
	}
	if compact(c) {
		ui.Column(c).FillWidth().Gap(4).Children(func() {
			caption(false)
			ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
				ui.Box(c).Grow(1)
				control()
			})
		})
		return
	}
	ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
		caption(true)
		control()
	})
}

// tuneSwitchRow is a boolean parameter.
func tuneSwitchRow(c *ui.Context, label string, v *bool) {
	tuneRow(c, label, func() {
		vui.Switch(c, v).Label(label)
	})
}

// tuneSegmentedRow is a short enum, drawn as a segmented switch of two or
// three short names.
func tuneSegmentedRow(c *ui.Context, label string, sel *int, names []string) {
	tuneRow(c, label, func() {
		// The key keeps the track apart from the select on the same bench:
		// two pointers as the same kind of state would otherwise be one. MyGo
		// takes the key from the context before the base is built.
		c.Key("tune-seg:" + label)
		vui.Segmented(c, sel, names).Label(label)
	})
}

// tuneSelectRow is a longer enum, drawn as a select so the inspector column
// keeps its width.
func tuneSelectRow(c *ui.Context, label string, sel *int, names []string) {
	tuneRow(c, label, func() {
		options := make([]vui.SelectOption[int], len(names))
		for i, name := range names {
			options[i] = vui.SelectOption[int]{Value: i, Label: name}
		}
		c.Key("tune-select:" + label)
		vui.Select(c, sel, options, vui.SelectProps{Width: 150})
	})
}

// tuneTextRow is a free-text parameter.
func tuneTextRow(c *ui.Context, label string, v *string) {
	tuneRow(c, label, func() {
		vui.Input(c, v, vui.InputProps{}).Width(150)
	})
}

// tuneSliderRow is a number parameter with its value beside the caption and
// the slider under them, where the track has the column's full width.
func tuneSliderRow(c *ui.Context, label string, v *float64, lo, hi, step float64, format func(float64) string) {
	ui.Column(c).FillWidth().Gap(4).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			ui.Text(c, label).FontSize(vui.MetaSize).
				FixedLineHeight(vui.MetaLine).TextColor(theme.Of(c).TextSecondary).
				Grow(1).SingleLine()
			ui.Text(c, format(*v)).FontSize(vui.MetaSize).
				FixedLineHeight(vui.MetaLine).TextColor(theme.Of(c).TextTertiary).
				FontFeatures("tnum").SingleLine()
		})
		vui.Slider(c, v, lo, hi, vui.SliderProps{Step: step}).Label(label)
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
func playDot(on bool, col ui.Color) ui.Color {
	if !on {
		return ui.Color{}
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
