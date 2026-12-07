package vlenyui

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The field writes six hex digits for an opaque color and eight for a
// translucent one, in uppercase.
func TestColorHexOf(t *testing.T) {
	cases := []struct {
		name string
		col  s.Color
		want string
	}{
		{"opaque", s.RGB(0x12, 0x34, 0x56), "#123456"},
		{"translucent", s.Hex("#12345678"), "#12345678"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := colorHexOf(tc.col); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// An empty Label leaves the hex as the trigger's name; a given Label names it.
func TestColorFieldName(t *testing.T) {
	const hex = "#123456"
	cases := []struct {
		name, label, want string
	}{
		{"hex", "", hex},
		{"given", "Accent", "Accent"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			col := ui.NewSignal(s.RGB(0x12, 0x34, 0x56))
			tr := ui.NewTester(func() {
				ColorField(col, ColorFieldProps{Label: tc.label})
			}, 320, 120)
			if _, ok := tr.AccessNamed(tc.want); !ok {
				t.Fatalf("no trigger named %q", tc.want)
			}
		})
	}
}

// Clicking the trigger opens the kit's picker under it.
func TestColorFieldOpensPicker(t *testing.T) {
	col := ui.NewSignal(s.RGB(0x12, 0x34, 0x56))
	tr := ui.NewTester(func() {
		ColorField(col, ColorFieldProps{
			Picker: ColorPickerProps{Labels: ColorPickerLabels{Area: "Saturation"}},
		})
	}, 480, 560)
	if err := tr.Click("#123456"); err != nil {
		t.Fatalf("click: %v", err)
	}
	tr.Frame()
	if _, ok := tr.AccessByRole(ui.RoleSlider, "Saturation"); !ok {
		t.Fatal("the click did not open the kit's picker")
	}
}

// The picker in the popover edits the same color.
func TestColorFieldPickerEdits(t *testing.T) {
	col := ui.NewSignal(s.RGB(0x12, 0x34, 0x56))
	tr := ui.NewTester(func() {
		ColorField(col, ColorFieldProps{
			Picker: ColorPickerProps{
				Labels:   ColorPickerLabels{Area: "Saturation"},
				Swatches: []ColorSwatch{{Color: s.RGB(0, 255, 0), Label: "Green"}},
			},
		})
	}, 480, 560)
	if err := tr.Click("#123456"); err != nil {
		t.Fatalf("click: %v", err)
	}
	tr.Frame()
	if err := tr.Click("Green"); err != nil {
		t.Fatalf("swatch click: %v", err)
	}
	tr.Frame()
	if col.Get() != s.RGB(0, 255, 0) {
		t.Fatalf("color = %v, want green", col.Get())
	}
}

// A picker wider than the popover panel keeps its parts inside the panel's own
// width range instead of overflowing it.
func TestColorFieldPickerWidthFitsPopover(t *testing.T) {
	col := ui.NewSignal(s.RGB(0x12, 0x34, 0x56))
	tr := ui.NewTester(func() {
		ColorField(col, ColorFieldProps{
			Picker: ColorPickerProps{
				Width:  400,
				Labels: ColorPickerLabels{Area: "Saturation"},
			},
		})
	}, 480, 560)
	if err := tr.Click("#123456"); err != nil {
		t.Fatalf("click: %v", err)
	}
	tr.Frame()
	area, ok := tr.AccessByRole(ui.RoleSlider, "Saturation")
	if !ok {
		t.Fatal("the click did not open the picker")
	}
	if got, want := area.Bounds.W, popoverMaxWidth-2*popoverPadding; got > want {
		t.Fatalf("picker width = %v, want at most %v", got, want)
	}
}

// Closing the picker's popover replays its Draw callbacks from the pass that
// built it, as the popover leaves with its exit animation: the picker and the
// field ask their elements for focus and hover only while those belong to the
// pass painting (L-030), so the leaving copy draws without them instead of
// panicking on an expired element.
func TestColorFieldPopoverLeaves(t *testing.T) {
	col := ui.NewSignal(s.RGB(0x12, 0x34, 0x56))
	tr := ui.NewTester(func() {
		ColorField(col, ColorFieldProps{
			Label: "Accent",
			Picker: ColorPickerProps{
				Labels:   ColorPickerLabels{Area: "Saturation"},
				Swatches: []ColorSwatch{{Color: s.RGB(1, 2, 3), Label: "One"}},
			},
		})
	}, 480, 560)
	if err := tr.Click("Accent"); err != nil {
		t.Fatalf("open: %v", err)
	}
	tr.Frame()
	tr.Advance(200 * time.Millisecond)
	tr.Key(0, ui.KeyEscape)
	// The exit plays on the copy MyGo keeps, over the enter's tempo.
	tr.Frame()
	tr.Advance(300 * time.Millisecond)
	tr.Frame()
	if _, ok := tr.AccessByRole(ui.RoleSlider, "Saturation"); ok {
		t.Fatal("the picker stayed open")
	}
}

// A color well is the compact form: its swatch opens the picker, and a click
// in the picker edits the color.
func TestColorWellOpensPicker(t *testing.T) {
	col := ui.NewSignal(s.RGB(255, 0, 0))
	tr := ui.NewTester(func() {
		ColorWell(col, ColorWellProps{
			Label: "Accent",
			Picker: ColorPickerProps{
				Labels:   ColorPickerLabels{Area: "Saturation"},
				Swatches: []ColorSwatch{{Color: s.RGB(0, 0, 255), Label: "Blue"}},
			},
		})
	}, 480, 560)
	if err := tr.Click("Accent"); err != nil {
		t.Fatalf("click: %v", err)
	}
	tr.Frame()
	if _, ok := tr.AccessByRole(ui.RoleSlider, "Saturation"); !ok {
		t.Fatal("the well did not open the picker")
	}
	if err := tr.Click("Blue"); err != nil {
		t.Fatalf("swatch click: %v", err)
	}
	tr.Frame()
	if col.Get() != s.RGB(0, 0, 255) {
		t.Fatalf("color = %v, want blue", col.Get())
	}
}

// A nil color pointer is a programming error.
func TestColorFieldNilPanics(t *testing.T) {
	cases := []struct {
		name string
		view func()
	}{
		{"field", func() { ColorField(nil, ColorFieldProps{}) }},
		{"well", func() { ColorWell(nil, ColorWellProps{}) }},
		{"picker", func() { ColorPicker(nil, ColorPickerProps{}) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("a nil color did not panic")
				}
			}()
			tr := ui.NewTester(tc.view, 320, 120)
			tr.Frame()
		})
	}
}

// One signal drives more than one control: a write made outside both wakes the
// field and the well, their values and names included.
func TestColorControlsShareSignal(t *testing.T) {
	col := ui.NewSignal(s.RGB(0x12, 0x34, 0x56))
	tr := ui.NewTester(func() {
		ColorField(col, ColorFieldProps{Label: "Field"})
		ColorWell(col, ColorWellProps{Label: "Well"})
		// The button stands for a caller's handler writing the shared signal
		// from outside either control.
		ui.ButtonBase().Label("Set green").
			Style(s.Width(120), s.Height(32)).
			OnClick(func() { col.Set(s.RGB(0, 255, 0)) })
	}, 480, 240)
	values := func(want string) {
		t.Helper()
		for _, name := range []string{"Field", "Well"} {
			info, ok := tr.AccessNamed(name)
			if !ok {
				t.Fatalf("no control named %q", name)
			}
			if info.Value != want {
				t.Fatalf("%s value = %q, want %q", name, info.Value, want)
			}
		}
	}
	values("#123456")
	if err := tr.Click("Set green"); err != nil {
		t.Fatalf("click: %v", err)
	}
	tr.Frame()
	values("#00FF00")
	if !tr.HasExactText("#00FF00") {
		t.Fatal("the visible hex did not follow the write")
	}
}

// A change made inside one control reaches another sharing its signal.
func TestColorEditFollowsSharedSignal(t *testing.T) {
	col := ui.NewSignal(s.RGB(255, 0, 0))
	tr := ui.NewTester(func() {
		ColorField(col, ColorFieldProps{
			Label: "Field",
			Picker: ColorPickerProps{
				Labels:   ColorPickerLabels{Area: "Saturation"},
				Swatches: []ColorSwatch{{Color: s.RGB(0, 0, 255), Label: "Blue"}},
			},
		})
		ColorWell(col, ColorWellProps{Label: "Well"})
	}, 480, 560)
	if err := tr.Click("Field"); err != nil {
		t.Fatalf("open: %v", err)
	}
	tr.Frame()
	if err := tr.Click("Blue"); err != nil {
		t.Fatalf("swatch click: %v", err)
	}
	tr.Frame()
	if got := col.Get(); got != s.RGB(0, 0, 255) {
		t.Fatalf("color = %v, want blue", got)
	}
	well, ok := tr.AccessNamed("Well")
	if !ok {
		t.Fatal("no well")
	}
	if well.Value != "#0000FF" {
		t.Fatalf("well value = %q, want #0000FF", well.Value)
	}
}
