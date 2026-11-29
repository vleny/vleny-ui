package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// The field writes six hex digits for an opaque color and eight for a
// translucent one, in uppercase.
func TestColorHexOf(t *testing.T) {
	cases := []struct {
		name string
		col  ui.Color
		want string
	}{
		{"opaque", ui.RGB(0x12, 0x34, 0x56), "#123456"},
		{"translucent", ui.Color{R: 0x12, G: 0x34, B: 0x56, A: 0x78}, "#12345678"},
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
			col := ui.RGB(0x12, 0x34, 0x56)
			tr := ui.NewTester(func(c *ui.Context) {
				ColorField(c, &col, ColorFieldProps{Label: tc.label})
			}, 320, 120)
			if _, ok := tr.Access(tc.want); !ok {
				t.Fatalf("no trigger named %q", tc.want)
			}
		})
	}
}

// Clicking the trigger opens MyGo's picker under it.
func TestColorFieldOpensPicker(t *testing.T) {
	col := ui.RGB(0x12, 0x34, 0x56)
	tr := ui.NewTester(func(c *ui.Context) {
		ColorField(c, &col, ColorFieldProps{})
	}, 480, 480)
	if err := tr.Click("#123456"); err != nil {
		t.Fatalf("click: %v", err)
	}
	tr.Frame()
	if _, ok := tr.Access("Saturation and brightness"); !ok {
		t.Fatal("the click did not open the picker")
	}
}

// A nil color pointer is a programming error.
func TestColorFieldNilPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("a nil color did not panic")
		}
	}()
	tr := ui.NewTester(func(c *ui.Context) {
		ColorField(c, nil, ColorFieldProps{})
	}, 320, 120)
	tr.Frame()
}
