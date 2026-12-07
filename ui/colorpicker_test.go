package vlenyui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A click in the saturation and brightness square moves the color to where
// the click landed.
func TestColorPickerAreaClick(t *testing.T) {
	col := ui.NewSignal(style.RGB(255, 0, 0))
	tr := ui.NewTester(func() {
		ColorPicker(col, ColorPickerProps{
			Width:  240,
			Labels: ColorPickerLabels{Area: "Saturation"},
		})
	}, 400, 500)
	area, ok := tr.AccessByRole(ui.RoleSlider, "Saturation")
	if !ok {
		t.Fatal("the picker did not expose its saturation square")
	}
	tr.ClickAt(ui.Point{X: area.Bounds.X + area.Bounds.W*0.25, Y: area.Bounds.Y + area.Bounds.H*0.25})
	tr.Frame()
	// Saturation 25 percent and brightness 75 percent of red.
	want := hsva{h: 0, s: 0.25, v: 0.75, a: 1}.color()
	if !colorsClose(col.Get(), want, 2) {
		t.Fatalf("color = %v, want %v", col.Get(), want)
	}
}

// The arrows step the square, Shift steps by ten and Home and End jump the
// saturation axis to its ends.
func TestColorPickerAreaKeys(t *testing.T) {
	col := ui.NewSignal(style.RGB(255, 0, 0))
	tr := ui.NewTester(func() {
		ColorPicker(col, ColorPickerProps{
			Width:  240,
			Labels: ColorPickerLabels{Area: "Saturation"},
		})
	}, 400, 500)
	area, ok := tr.AccessByRole(ui.RoleSlider, "Saturation")
	if !ok {
		t.Fatal("the picker did not expose its saturation square")
	}
	tr.ClickAt(ui.Point{X: area.Bounds.X + area.Bounds.W*0.5, Y: area.Bounds.Y + area.Bounds.H*0.5})
	tr.Frame()

	tr.Key(0, ui.KeyHome)
	tr.Frame()
	if got, _ := tr.AccessByRole(ui.RoleSlider, "Saturation"); got.Now != 0 {
		t.Fatalf("Home left saturation at %v, want 0", got.Now)
	}
	tr.Key(0, ui.KeyRight)
	tr.Frame()
	if got, _ := tr.AccessByRole(ui.RoleSlider, "Saturation"); got.Now != 1 {
		t.Fatalf("Right left saturation at %v, want 1", got.Now)
	}
	tr.Key(ui.Shift, ui.KeyRight)
	tr.Frame()
	if got, _ := tr.AccessByRole(ui.RoleSlider, "Saturation"); got.Now != 11 {
		t.Fatalf("Shift+Right left saturation at %v, want 11", got.Now)
	}
	tr.Key(0, ui.KeyEnd)
	tr.Frame()
	if got, _ := tr.AccessByRole(ui.RoleSlider, "Saturation"); got.Now != 100 {
		t.Fatalf("End left saturation at %v, want 100", got.Now)
	}
}

// A pointer gesture reports each change and one commit.
func TestColorPickerChangeAndCommit(t *testing.T) {
	col := ui.NewSignal(style.RGB(255, 0, 0))
	var changes, commits int
	var committed style.Color
	tr := ui.NewTester(func() {
		ColorPicker(col, ColorPickerProps{
			Width:  240,
			Labels: ColorPickerLabels{Area: "Saturation"},
			OnChange: func(style.Color) {
				changes++
			},
			OnCommit: func(c style.Color) {
				commits++
				committed = c
			},
		})
	}, 400, 500)
	area, ok := tr.AccessByRole(ui.RoleSlider, "Saturation")
	if !ok {
		t.Fatal("the picker did not expose its saturation square")
	}
	tr.ClickAt(ui.Point{X: area.Bounds.X + area.Bounds.W*0.25, Y: area.Bounds.Y + area.Bounds.H*0.25})
	tr.Frame()
	if changes == 0 {
		t.Fatal("a click reported no change")
	}
	if commits != 1 {
		t.Fatalf("a click reported %d commits, want 1", commits)
	}
	if committed != col.Get() {
		t.Fatalf("committed %v, want %v", committed, col.Get())
	}
}

// A preset swatch chooses its color and commits it.
func TestColorPickerSwatch(t *testing.T) {
	col := ui.NewSignal(style.RGB(255, 0, 0))
	green := style.RGB(0, 255, 0)
	var commits int
	tr := ui.NewTester(func() {
		ColorPicker(col, ColorPickerProps{
			Width:    240,
			Swatches: []ColorSwatch{{Color: green, Label: "Green"}},
			OnCommit: func(style.Color) { commits++ },
		})
	}, 400, 500)
	if err := tr.Click("Green"); err != nil {
		t.Fatalf("click: %v", err)
	}
	tr.Frame()
	if col.Get() != green {
		t.Fatalf("color = %v, want %v", col.Get(), green)
	}
	if commits != 1 {
		t.Fatalf("commits = %d, want 1", commits)
	}
}

// Typing a color in the text field changes it, and Enter commits it.
func TestColorPickerText(t *testing.T) {
	col := ui.NewSignal(style.RGB(255, 0, 0))
	var commits int
	tr := ui.NewTester(func() {
		ColorPicker(col, ColorPickerProps{
			Width:  240,
			Labels: ColorPickerLabels{Value: "Color value"},
			OnCommit: func(style.Color) {
				commits++
			},
		})
	}, 400, 500)
	if err := tr.Click("Color value"); err != nil {
		t.Fatalf("click: %v", err)
	}
	tr.Key(ui.Ctrl, ui.KeyA)
	tr.Type("#00ff00")
	tr.Frame()
	if col.Get() != style.RGB(0, 255, 0) {
		t.Fatalf("typed color = %v, want green", col.Get())
	}
	tr.Key(0, ui.KeyEnter)
	tr.Frame()
	if commits != 1 {
		t.Fatalf("commits = %d, want 1", commits)
	}
}

// Unreadable text leaves the color alone and marks the field invalid.
func TestColorPickerTextInvalid(t *testing.T) {
	col := ui.NewSignal(style.RGB(255, 0, 0))
	tr := ui.NewTester(func() {
		ColorPicker(col, ColorPickerProps{
			Width:  240,
			Labels: ColorPickerLabels{Value: "Color value"},
		})
	}, 400, 500)
	if err := tr.Click("Color value"); err != nil {
		t.Fatalf("click: %v", err)
	}
	tr.Key(ui.Ctrl, ui.KeyA)
	tr.Type("nope")
	tr.Frame()
	if col.Get() != style.RGB(255, 0, 0) {
		t.Fatalf("invalid text changed the color to %v", col.Get())
	}
	field, ok := tr.AccessByRole(ui.RoleTextField, "Color value")
	if !ok {
		t.Fatal("no color text field")
	}
	if !field.Invalid {
		t.Fatal("invalid text did not mark the field invalid")
	}
}

// A click chooses a notation at once, however many are offered: the user never
// steps past the one they want.
func TestColorPickerFormatClickChooses(t *testing.T) {
	col := ui.NewSignal(style.RGB(255, 0, 0))
	tr := ui.NewTester(func() {
		ColorPicker(col, ColorPickerProps{
			Width: 240,
			Formats: []ColorFormatOption{
				{Format: ColorFormatHex, Label: "HEX"},
				{Format: ColorFormatRGB, Label: "RGB"},
				{Format: ColorFormatHSL, Label: "HSL"},
			},
			Labels: ColorPickerLabels{Value: "Color value"},
		})
	}, 400, 500)
	if err := tr.Click("HSL"); err != nil {
		t.Fatalf("click: %v", err)
	}
	tr.Frame()
	field, ok := tr.AccessByRole(ui.RoleTextField, "Color value")
	if !ok {
		t.Fatal("no color text field")
	}
	if !strings.HasPrefix(field.Value, "hsl(") {
		t.Fatalf("chosen field = %q, want an hsl value", field.Value)
	}
	// The notation's own boxes follow the choice, not the one before it.
	if _, ok := tr.AccessByRole(ui.RoleTextField, "H"); !ok {
		t.Fatal("choosing HSL drew no hue box")
	}
}

// Each notation draws its own channel boxes, and typing in one writes that
// channel alone.
func TestColorPickerChannelWrites(t *testing.T) {
	col := ui.NewSignal(style.RGB(255, 0, 0))
	tr := ui.NewTester(func() {
		ColorPicker(col, ColorPickerProps{
			Width: 240,
			Formats: []ColorFormatOption{
				{Format: ColorFormatRGB, Label: "RGB"},
			},
		})
	}, 400, 500)
	if err := tr.Click("G"); err != nil {
		t.Fatalf("click: %v", err)
	}
	tr.Key(ui.Ctrl, ui.KeyA)
	tr.Type("128")
	tr.Frame()
	if col.Peek().G != 128 || col.Peek().R != 255 || col.Peek().B != 0 {
		t.Fatalf("color = %v, want red with green 128", col.Get())
	}
}

// Choosing another notation starts that notation's boxes on the color, never
// on the numbers the last one held.
func TestColorPickerChannelFollowsFormat(t *testing.T) {
	col := ui.NewSignal(style.RGB(255, 128, 0))
	var picked int
	tr := ui.NewTester(func() {
		ColorPicker(col, ColorPickerProps{
			Width: 240,
			Formats: []ColorFormatOption{
				{Format: ColorFormatRGB, Label: "RGB"},
				{Format: ColorFormatHSL, Label: "HSL"},
			},
			OnChange: func(style.Color) { picked++ },
		})
	}, 400, 500)
	if err := tr.Click("HSL"); err != nil {
		t.Fatalf("click: %v", err)
	}
	tr.Frame()
	if picked != 0 {
		t.Fatalf("choosing a notation reported %d color changes", picked)
	}
	box, ok := tr.AccessByRole(ui.RoleTextField, "H")
	if !ok {
		t.Fatal("choosing HSL drew no hue box")
	}
	h, _, _ := colorToHSLA(col.Get())
	if box.Value != fmt.Sprint(roundInt(h)) {
		t.Fatalf("hue box = %q, want the color's hue %d", box.Value, roundInt(h))
	}
}

// A channel's letter is decorative: the box carries the name, so it reads once
// and a click on the letter focuses the number.
func TestColorPickerChannelNameIsTheBox(t *testing.T) {
	col := ui.NewSignal(style.RGB(255, 0, 0))
	tr := ui.NewTester(func() {
		ColorPicker(col, ColorPickerProps{
			Width:   240,
			Formats: []ColorFormatOption{{Format: ColorFormatRGB, Label: "RGB"}},
			Labels: ColorPickerLabels{Channel: func(f ColorFormat, i int) string {
				if f == ColorFormatRGB && i == 1 {
					return "Green channel"
				}
				return ""
			}},
		})
	}, 400, 500)
	if _, ok := tr.AccessByRole(ui.RoleTextField, "Green channel"); !ok {
		t.Fatal("the named green box is missing")
	}
	if _, ok := tr.AccessByRole(ui.RoleText, "G"); ok {
		t.Fatal("the channel letter is still read out")
	}
}

// A channel number outside its bounds leaves the color alone and marks the box.
func TestColorPickerChannelRejectsOutOfRange(t *testing.T) {
	col := ui.NewSignal(style.RGB(255, 0, 0))
	tr := ui.NewTester(func() {
		ColorPicker(col, ColorPickerProps{
			Width: 240,
			Formats: []ColorFormatOption{
				{Format: ColorFormatRGB, Label: "RGB"},
			},
		})
	}, 400, 500)
	if err := tr.Click("R"); err != nil {
		t.Fatalf("click: %v", err)
	}
	tr.Key(ui.Ctrl, ui.KeyA)
	tr.Type("300")
	tr.Frame()
	if col.Get() != style.RGB(255, 0, 0) {
		t.Fatalf("out-of-range text changed the color to %v", col.Get())
	}
	box, ok := tr.AccessByRole(ui.RoleTextField, "R")
	if !ok {
		t.Fatal("no red channel box")
	}
	if !box.Invalid {
		t.Fatal("out-of-range text did not mark the box invalid")
	}
}

// The free-text field still reads what is pasted, whatever the chosen
// notation.
func TestColorPickerFreeTextAnyNotation(t *testing.T) {
	col := ui.NewSignal(style.RGB(255, 0, 0))
	tr := ui.NewTester(func() {
		ColorPicker(col, ColorPickerProps{
			Width: 240,
			Formats: []ColorFormatOption{
				{Format: ColorFormatHex, Label: "HEX"},
				{Format: ColorFormatRGB, Label: "RGB"},
			},
			Labels: ColorPickerLabels{Value: "Color value"},
		})
	}, 400, 500)
	if err := tr.Click("Color value"); err != nil {
		t.Fatalf("click: %v", err)
	}
	tr.Key(ui.Ctrl, ui.KeyA)
	tr.Type("hsl(120, 100%, 50%)")
	tr.Frame()
	if col.Get() != style.RGB(0, 255, 0) {
		t.Fatalf("pasted color = %v, want green", col.Get())
	}
}

// Hiding the opacity bar leaves only the hue bar.
func TestColorPickerHidesAlpha(t *testing.T) {
	col := ui.NewSignal(style.RGB(255, 0, 0))
	tr := ui.NewTester(func() {
		ColorPicker(col, ColorPickerProps{
			Width:     240,
			HideAlpha: true,
			Labels:    ColorPickerLabels{Area: "Saturation", Hue: "Hue", Alpha: "Opacity"},
		})
	}, 400, 500)
	if _, ok := tr.AccessByRole(ui.RoleSlider, "Hue"); !ok {
		t.Fatal("the hue bar is missing")
	}
	if _, ok := tr.AccessByRole(ui.RoleSlider, "Opacity"); ok {
		t.Fatal("the hidden opacity bar is still exposed")
	}
}

// Adjust maps a pointer choice before it is written.
func TestColorPickerAdjust(t *testing.T) {
	col := ui.NewSignal(style.RGB(255, 0, 0))
	tr := ui.NewTester(func() {
		ColorPicker(col, ColorPickerProps{
			Width:  240,
			Labels: ColorPickerLabels{Area: "Saturation"},
			Adjust: func(style.Color) style.Color { return style.RGB(0, 0, 255) },
		})
	}, 400, 500)
	area, ok := tr.AccessByRole(ui.RoleSlider, "Saturation")
	if !ok {
		t.Fatal("the picker did not expose its saturation square")
	}
	tr.ClickAt(ui.Point{X: area.Bounds.X + area.Bounds.W*0.25, Y: area.Bounds.Y + area.Bounds.H*0.25})
	tr.Frame()
	if col.Get() != style.RGB(0, 0, 255) {
		t.Fatalf("adjusted color = %v, want blue", col.Get())
	}
}

// A narrow panel wraps its swatches instead of letting a row run past its
// edge.
func TestColorPickerSwatchesFitNarrowPanel(t *testing.T) {
	col := ui.NewSignal(style.RGB(255, 0, 0))
	var swatches []ColorSwatch
	for i := 0; i < colorPickerSwatchCols; i++ {
		swatches = append(swatches, ColorSwatch{Color: style.RGB(byte(i*16+16), 0, 0)})
	}
	tr := ui.NewTester(func() {
		ColorPicker(col, ColorPickerProps{Width: 100, Swatches: swatches, Label: "Picker"})
	}, 400, 500)
	panel, ok := tr.AccessNamed("Picker")
	if !ok {
		t.Fatal("the picker panel has no accessible name")
	}
	for _, sw := range tr.AccessAll() {
		if sw.Bounds.W == 0 {
			continue
		}
		if sw.Bounds.X+sw.Bounds.W > panel.Bounds.X+panel.Bounds.W+0.5 {
			t.Fatalf("an element at %v runs past the panel edge %v",
				sw.Bounds, panel.Bounds.X+panel.Bounds.W)
		}
	}
}

// A right-to-left bar shows the color its pointer picks: the hue at a point is
// the hue a click there chooses.
func TestColorPickerHueBarMirrors(t *testing.T) {
	col := ui.NewSignal(style.RGB(255, 0, 0))
	tr := ui.NewTester(func() {
		ColorPicker(col, ColorPickerProps{
			Width:  240,
			Labels: ColorPickerLabels{Area: "Saturation", Hue: "Hue"},
		})
	}, 400, 500)
	tr.SetDirection(ui.RightToLeft)
	tr.Frame()
	bar, ok := tr.AccessByRole(ui.RoleSlider, "Hue")
	if !ok {
		t.Fatal("the picker did not expose its hue bar")
	}
	// At the far right of a mirrored bar the pointer is at hue zero, so the
	// thumb, the ramp and the value agree at the edge.
	tr.ClickAt(ui.Point{X: bar.Bounds.X + bar.Bounds.W - 1, Y: bar.Bounds.Y + bar.Bounds.H/2})
	tr.Frame()
	if got, _ := tr.AccessByRole(ui.RoleSlider, "Hue"); got.Now > 1 && got.Now < 359 {
		t.Fatalf("the mirrored bar's right edge chose hue %v, want 0", got.Now)
	}
}

// End stops the hue bar at its right edge instead of wrapping the thumb to the
// left one.
func TestColorPickerHueEnd(t *testing.T) {
	col := ui.NewSignal(style.RGB(255, 0, 0))
	tr := ui.NewTester(func() {
		ColorPicker(col, ColorPickerProps{
			Width:  240,
			Labels: ColorPickerLabels{Area: "Saturation", Hue: "Hue"},
		})
	}, 400, 500)
	bar, ok := tr.AccessByRole(ui.RoleSlider, "Hue")
	if !ok {
		t.Fatal("the picker did not expose its hue bar")
	}
	tr.ClickAt(ui.Point{X: bar.Bounds.X + bar.Bounds.W/2, Y: bar.Bounds.Y + bar.Bounds.H/2})
	tr.Frame()
	tr.Key(0, ui.KeyEnd)
	tr.Frame()
	if got, _ := tr.AccessByRole(ui.RoleSlider, "Hue"); got.Now < 359 {
		t.Fatalf("End left the hue at %v, want the right edge", got.Now)
	}
}

// The panel takes the width it is given.
func TestColorPickerWidth(t *testing.T) {
	col := ui.NewSignal(style.RGB(255, 0, 0))
	tr := ui.NewTester(func() {
		ColorPicker(col, ColorPickerProps{Width: 300, Label: "Picker"})
	}, 400, 500)
	panel, ok := tr.AccessNamed("Picker")
	if !ok {
		t.Fatal("the picker panel has no accessible name")
	}
	if got := panel.Bounds.W; got < 299 || got > 301 {
		t.Fatalf("panel width = %v, want 300", got)
	}
}

// A write made outside the picker moves its square, its bars and its channels.
func TestColorPickerFollowsExternalSet(t *testing.T) {
	col := ui.NewSignal(style.RGB(255, 0, 0))
	tr := ui.NewTester(func() {
		ColorPicker(col, ColorPickerProps{
			Width:  240,
			Labels: ColorPickerLabels{Hue: "Hue"},
		})
		ui.ButtonBase().Label("Set green").
			Style(style.Width(120), style.Height(32)).
			OnClick(func() { col.Set(style.RGB(0, 255, 0)) })
	}, 400, 560)
	hue, ok := tr.AccessByRole(ui.RoleSlider, "Hue")
	if !ok {
		t.Fatal("the picker did not expose its hue bar")
	}
	if got := roundInt(hue.Now); got != 0 {
		t.Fatalf("hue before the write = %d, want 0", got)
	}
	if err := tr.Click("Set green"); err != nil {
		t.Fatalf("click: %v", err)
	}
	tr.Frame()
	hue, ok = tr.AccessByRole(ui.RoleSlider, "Hue")
	if !ok {
		t.Fatal("the picker did not expose its hue bar")
	}
	if got := roundInt(hue.Now); got != 120 {
		t.Fatalf("hue after the write = %d, want 120", got)
	}
}

// The contrast readout composites a translucent color over the resolved
// surface. The surface is a LightDark pair, and reading its channels before a
// theme resolves them made every translucent color read as black, 21.00:1.
func TestColorPickerContrastResolvesTranslucentColor(t *testing.T) {
	col := ui.NewSignal(style.RGBA(128, 128, 128, 0.5))
	tr := ui.NewTester(func() {
		ColorPicker(col, ColorPickerProps{Width: 240, ShowContrast: true})
	}, 400, 700)
	tr.Frame()
	readout := ""
	for _, text := range tr.Texts() {
		if strings.HasSuffix(text, ":1") {
			readout = text
		}
	}
	if readout == "" {
		t.Fatal("the picker drew no contrast readout")
	}
	if readout == "21.00:1" {
		t.Errorf("contrast readout = %q for a translucent color, want it composited over the resolved surface", readout)
	}
}
