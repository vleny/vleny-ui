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
	// TODO(mygo 1.0): style.Color{…} literals are ignored by style attributes in 1.0 (unexported set flag): use s.RGB, s.RGBA or s.Hex
	cases := []struct {
		name string
		col  s.Color
		want string
	}{
		{"opaque", s.RGB(0x12, 0x34, 0x56), "#123456"},
		{"translucent", s.Color{R: 0x12, G: 0x34, B: 0x56, A: 0x78}, "#12345678"},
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
			col := s.RGB(0x12, 0x34, 0x56)
			tr := ui.NewTester(func() {
				ColorField(&col, ColorFieldProps{Label: tc.label})
			}, 320, 120)
			if _, ok := tr.Access(tc.want); !ok {
				t.Fatalf("no trigger named %q", tc.want)
			}
		})
	}
}

// Clicking the trigger opens the kit's picker under it.
func TestColorFieldOpensPicker(t *testing.T) {
	col := s.RGB(0x12, 0x34, 0x56)
	tr := ui.NewTester(func() {
		ColorField(&col, ColorFieldProps{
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
	col := s.RGB(0x12, 0x34, 0x56)
	tr := ui.NewTester(func() {
		ColorField(&col, ColorFieldProps{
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
	if col != s.RGB(0, 255, 0) {
		t.Fatalf("color = %v, want green", col)
	}
}

// A picker wider than the popover panel keeps its parts inside the panel's own
// width range instead of overflowing it.
func TestColorFieldPickerWidthFitsPopover(t *testing.T) {
	col := s.RGB(0x12, 0x34, 0x56)
	tr := ui.NewTester(func() {
		ColorField(&col, ColorFieldProps{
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
	col := s.RGB(0x12, 0x34, 0x56)
	tr := ui.NewTester(func() {
		ColorField(&col, ColorFieldProps{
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
	col := s.RGB(255, 0, 0)
	tr := ui.NewTester(func() {
		ColorWell(&col, ColorWellProps{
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
	if col != s.RGB(0, 0, 255) {
		t.Fatalf("color = %v, want blue", col)
	}
}

// A nil color pointer is a programming error.
func TestColorFieldNilPanics(t *testing.T) {
	cases := []struct {
		name string
		view func(c *ui.Context)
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
