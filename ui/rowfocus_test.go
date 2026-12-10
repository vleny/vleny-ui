package vlenyui

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A list row wears the kit's pair: the secondary stroke in the offset band
// and the primary ring outside it, drawn while the list has the focus and the
// row is the chosen one.
func TestRowFocusVisualHasTwoStrokes(t *testing.T) {
	on := ui.NewSignal(true)
	focused := ui.NewMemo(func() bool { return on.Get() })
	tr := ui.NewTester(func() {
		ui.Row().Style(s.Padding(40), s.Background(s.RGB(20, 120, 60))).Children(func() {
			box := ui.Box().Style(s.Width(200), s.Height(32), s.Background(s.RGB(20, 120, 60)))
			rowFocusVisual(box, focused, func() bool { return true }, 4)
			ui.Effect(func() {
				focused.Get()
				box.Repaint()
			})
		})
	}, 300, 160)
	tr.Frame()
	img := tr.Image()
	at := func(dx int) [3]uint8 {
		r, g, b, _ := img.RGBAAt(40+dx, 56).RGBA()
		return [3]uint8{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8)}
	}
	// The strokes go in from the box's edge: primary at 1 DIP, secondary at 3.
	ring, secondary, fill := at(1), at(3), at(10)
	if secondary == ring {
		t.Errorf("secondary %v does not stand apart from the ring %v", secondary, ring)
	}
	if ring == secondary || ring == fill {
		t.Errorf("ring %v does not stand apart from the secondary %v and the fill %v", ring, secondary, fill)
	}
	on.Set(false)
	tr.Frame()
	img = tr.Image()
	r, g, b, _ := img.RGBAAt(41, 56).RGBA()
	if uint8(r>>8) != 20 || uint8(g>>8) != 120 || uint8(b>>8) != 60 {
		t.Errorf("without the list's focus the row still rings: %d,%d,%d", r>>8, g>>8, b>>8)
	}
}

// A chosen row in a focused list wears the pair: two different strokes just
// inside its edge, which read as one tone before the list takes the focus.
func TestListRowFocusPaintsCue(t *testing.T) {
	selected := ui.NewSignal(0)
	tr := ui.NewTester(func() {
		ListView([]int{0, 1, 2}, func(i int) int { return i }, ListViewProps{Label: "L"}, func(i int, _ ui.ListRow) {
			ui.Textf("row-%d", i)
		}).Select(selected)
	}, 300, 300)
	tr.Frame()
	row, ok := tr.Find("row-0")
	if !ok {
		t.Fatal("no row")
	}
	at := func(dx int) [3]uint8 {
		img := tr.Image()
		r, g, b, _ := img.RGBAAt(int(row.X-SelectItemPadX+float32(dx)), int(row.Y+row.H/2)).RGBA()
		return [3]uint8{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8)}
	}
	if before, mid := at(1), at(3); before != mid {
		t.Errorf("without the focus the row already shows two strokes: %v and %v", before, mid)
	}
	if err := tr.Focus("L"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	primary, secondary := at(1), at(3)
	if primary == secondary {
		t.Errorf("the focused row shows one stroke %v at both bands, want the pair", primary)
	}
}

// The tree's chosen row wears the same pair inside its edge while the tree
// has the keyboard focus.
func TestTreeRowFocusPaintsCue(t *testing.T) {
	roots := []TreeItem{{ID: "0", Label: "branch-0"}, {ID: "1", Label: "branch-1"}}
	selected := ui.NewSignal("0")
	tr := ui.NewTester(func() {
		Tree(roots, func(it TreeItem) string { return it.ID }, func(TreeItem) []TreeItem { return nil }, func(it TreeItem, _ ui.TreeRow) {
			ui.Text(it.Label)
		}).Select(selected).Label("Tree")
	}, 300, 300)
	tr.Frame()
	row, ok := tr.Find("branch-0")
	if !ok {
		t.Fatal("no tree row")
	}
	at := func(dx int) [3]uint8 {
		img := tr.Image()
		r, g, b, _ := img.RGBAAt(int(row.X)+dx, int(row.Y+row.H/2)).RGBA()
		return [3]uint8{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8)}
	}
	if before, mid := at(1), at(3); before != mid {
		t.Errorf("without the focus the tree row already shows two strokes: %v and %v", before, mid)
	}
	if err := tr.Focus("Tree"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if primary, secondary := at(1), at(3); primary == secondary {
		t.Errorf("the focused tree row shows one stroke %v at both bands, want the pair", primary)
	}
}
