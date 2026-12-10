package vlenyui

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The focus visual has Fluent 2's two strokes: MyGo's focus-tone ring and a
// one-DIP canvas-tone stroke in its offset band, closest to the element, so
// the visual reads on a surface of either tone and reaches no further than
// the ring alone.
func TestFocusVisualHasTwoStrokes(t *testing.T) {
	tr := ui.NewTester(func() {
		ui.Row().Style(s.Padding(40), s.Background(s.RGB(20, 120, 60))).Children(func() {
			ui.Box().Style(s.Width(40), s.Height(40), s.Background(s.RGB(20, 120, 60))).
				DrawOver(func(p *ui.Painter, r ui.Rect) { focusVisual(p, r, 4) })
		})
	}, 200, 160)
	tr.Frame()
	img := tr.Image()
	// The box's edge is at x=40: its fill inside, the secondary stroke one
	// DIP out, the ring from two DIPs out, and the page beyond.
	at := func(dx int) [3]uint8 {
		r, g, b, _ := img.RGBAAt(40+dx, 60).RGBA()
		return [3]uint8{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8)}
	}
	fill, secondary, ring, beyond := at(4), at(-1), at(-2), at(-5)
	if secondary == fill || secondary == ring {
		t.Errorf("secondary stroke %v does not stand apart from the fill %v and the ring %v", secondary, fill, ring)
	}
	if ring == fill || ring == beyond {
		t.Errorf("ring %v does not stand apart from the fill %v and the page %v", ring, fill, beyond)
	}
}

// A kit button draws the same two strokes itself: with the base's single ring
// turned off, the secondary band sits in the offset and the primary ring
// outside it, both standing apart from the page under the control.
func TestButtonFocusVisualHasTwoStrokes(t *testing.T) {
	tr := ui.NewTester(func() {
		ui.Row().Style(s.Padding(40), s.Background(s.RGB(20, 120, 60))).Children(func() {
			SecondaryButton("Go")
		})
	}, 300, 200)
	tr.Frame()
	info, ok := tr.AccessByRole(ui.RoleButton, "Go")
	if !ok {
		t.Fatal("no button")
	}
	tr.Key(0, ui.KeyTab)
	tr.Frame()
	img := tr.Image()
	y := int(info.Bounds.Y + info.Bounds.H/2)
	at := func(dx int) [3]uint8 {
		r, g, b, _ := img.RGBAAt(int(info.Bounds.X)+dx, y).RGBA()
		return [3]uint8{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8)}
	}
	page, secondary, ring, fill := at(-8), at(-1), at(-2), at(6)
	if secondary == page || secondary == ring {
		t.Errorf("secondary stroke %v does not stand apart from the page %v and the ring %v", secondary, page, ring)
	}
	if ring == secondary || ring == fill {
		t.Errorf("ring %v does not stand apart from the secondary %v and the fill %v", ring, secondary, fill)
	}
}
