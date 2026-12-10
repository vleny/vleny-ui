package vlenyui

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// roundedContains follows the painted shape: a point in the square corner
// outside the arc is out, one on the straight edge and in the middle is in,
// and a pill's ends meet without overlapping.
func TestRoundedContains(t *testing.T) {
	r := ui.Rect{X: 10, Y: 10, W: 100, H: 60}
	tests := []struct {
		name   string
		radius float32
		x, y   float32
		want   bool
	}{
		{"centre", 8, 60, 40, true},
		{"edge", 8, 10, 40, true},
		{"corner square", 8, 12, 12, false},
		{"outside", 8, 9, 40, false},
		{"pill end", 30, 12, 12, false},
		{"pill edge", 30, 10, 40, true},
	}
	for _, tt := range tests {
		if got := roundedContains(r, tt.radius, tt.x, tt.y); got != tt.want {
			t.Errorf("%s: roundedContains(%v, %v) = %v, want %v", tt.name, tt.x, tt.y, got, tt.want)
		}
	}
}

// A clickable card takes a click only inside its rounded shape: the corner
// outside the arc reaches the page under it, as it looks.
func TestCardCornerTakesNoClick(t *testing.T) {
	clicks := 0
	tr := ui.NewTester(func() {
		Card(CardProps{Header: "Card", OnClick: func() { clicks++ }}, func() {
			ui.Text("body")
		}).Style(s.Width(200))
	}, 300, 300)
	tr.Frame()
	info, ok := tr.AccessByRole(ui.RoleButton, "Card")
	if !ok {
		t.Fatal("no clickable card")
	}
	r := info.Bounds
	tr.ClickAt(ui.Point{X: r.X + 2, Y: r.Y + 2})
	tr.Frame()
	if clicks != 0 {
		t.Errorf("a click in the card's corner ran OnClick %d times, want 0", clicks)
	}
	tr.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tr.Frame()
	if clicks != 1 {
		t.Errorf("a click in the card's middle ran OnClick %d times, want 1", clicks)
	}
}

// A chip is a pill: its square corner is outside the shape and takes no
// click, while its middle does.
func TestChipCornerTakesNoClick(t *testing.T) {
	clicks := 0
	tr := ui.NewTester(func() {
		ui.Row().Style(s.Padding(20)).Children(func() {
			Chip("Tag", ChipProps{OnClick: func() { clicks++ }})
		})
	}, 300, 200)
	tr.Frame()
	r, ok := tr.Find("Tag")
	if !ok {
		t.Fatal("no chip")
	}
	tr.ClickAt(ui.Point{X: r.X + 2, Y: r.Y + 2})
	tr.Frame()
	if clicks != 0 {
		t.Errorf("a click in the pill's corner ran OnClick %d times, want 0", clicks)
	}
	tr.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tr.Frame()
	if clicks != 1 {
		t.Errorf("a click in the pill's middle ran OnClick %d times, want 1", clicks)
	}
}

// A kit button takes a press only inside its rounded edge: the few DIPs of
// the corner square outside the arc reach the page under it.
func TestButtonCornerTakesNoClick(t *testing.T) {
	clicks := 0
	tr := ui.NewTester(func() {
		ui.Row().Style(s.Padding(40), s.Background(s.RGB(20, 120, 60))).Children(func() {
			SecondaryButton("Go").OnClick(func() { clicks++ })
		})
	}, 300, 200)
	tr.Frame()
	info, ok := tr.AccessByRole(ui.RoleButton, "Go")
	if !ok {
		t.Fatal("no button")
	}
	tr.ClickAt(ui.Point{X: info.Bounds.X + 1, Y: info.Bounds.Y + 1})
	tr.Frame()
	if clicks != 0 {
		t.Errorf("a click in the button's corner ran OnClick %d times, want 0", clicks)
	}
	tr.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
	tr.Frame()
	if clicks != 1 {
		t.Errorf("a click in the button's middle ran OnClick %d times, want 1", clicks)
	}
}
