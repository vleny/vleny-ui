package vlenyui

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A list row wears the kit's pair: the secondary stroke in the offset band
// and the primary ring outside it, drawn while the row has the keyboard
// focus.
func TestRowFocusVisualHasTwoStrokes(t *testing.T) {
	on := ui.NewSignal(true)
	tr := ui.NewTester(func() {
		ui.Row().Style(s.Padding(40), s.Background(s.RGB(20, 120, 60))).Children(func() {
			box := ui.Box().Style(s.Width(200), s.Height(32), s.Background(s.RGB(20, 120, 60)))
			rowFocusVisual(box, on.Get, 4)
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

// The tree's chosen row takes WinUI 3's look: a quiet fill with the accent bar
// at its leading edge, and no focus ring inside the edge. The pointer fills a
// row it hovers, and fills it once more as it presses it.
func TestTreeRowStates(t *testing.T) {
	roots := []TreeItem{{ID: "0", Label: "branch-0"}, {ID: "1", Label: "branch-1"}}
	selected := ui.NewSignal("0")
	tr := ui.NewTester(func() {
		Tree(roots, nil, nil, nil).Select(selected).Label("Tree")
	}, 300, 300)
	tr.Frame()

	pixel := func(at ui.Point) [3]uint8 {
		img := tr.Image()
		r, g, b, _ := img.RGBAAt(int(at.X), int(at.Y)).RGBA()
		return [3]uint8{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8)}
	}
	// far is the row's fill clear of the label, edge where the kit's pair used
	// to draw its first stroke, and bar inside the selection indicator.
	spots := func(row ui.Rect) (far, edge, bar ui.Point) {
		mid := row.Y + row.H/2
		return ui.Point{X: row.X + row.W - 12, Y: mid},
			ui.Point{X: row.X + 1, Y: mid},
			ui.Point{X: row.X + treeBarInset + rowIndicatorWidth/2, Y: mid}
	}
	chosen, other := treeItemInfo(t, tr, "branch-0").Bounds, treeItemInfo(t, tr, "branch-1").Bounds
	far, edge, bar := spots(chosen)
	farTone, edgeTone, barTone := pixel(far), pixel(edge), pixel(bar)
	if edgeTone != farTone {
		t.Errorf("the chosen row rings inside its edge: %v against its fill %v", edgeTone, farTone)
	}
	if barTone == farTone {
		t.Errorf("the chosen row's leading bar %v does not stand apart from its fill", barTone)
	}

	otherFar, otherEdge, _ := spots(other)
	otherTone, otherEdgeTone := pixel(otherFar), pixel(otherEdge)
	if otherTone == farTone {
		t.Error("a row left unchosen wears the chosen row's fill")
	}
	if otherEdgeTone != otherTone {
		t.Errorf("a row left unchosen draws a bar or a ring: %v", otherEdgeTone)
	}

	if err := tr.Hover("branch-1"); err != nil {
		t.Fatal(err)
	}
	hotTone := pixel(otherFar)
	if hotTone == otherTone {
		t.Error("hovering a row does not fill it")
	}
	tr.PressButton(otherFar, 0, 1)
	if downTone := pixel(otherFar); downTone == hotTone {
		t.Error("pressing a row does not fill it past its hover")
	}
	tr.ReleaseButton(otherFar, 0)
}

// In a list choosing several rows, the pair follows the row the keys are on:
// the other rows chosen keep their fill with no ring, and the ring moves with
// the keys instead of staying on a chosen row.
func TestListRowFocusFollowsTheRowOfTheKeys(t *testing.T) {
	chosen := ui.NewSet[int]()
	tr := ui.NewTester(func() {
		ListView([]int{0, 1, 2}, func(i int) int { return i }, ListViewProps{Label: "L"}, func(i int, _ ui.ListRow) {
			ui.Textf("row-%d", i)
		}).SelectMany(chosen)
	}, 300, 300)
	tr.Frame()
	rows := make([]ui.Rect, 3)
	for i := range rows {
		row, ok := tr.Find(fmt.Sprintf("row-%d", i))
		if !ok {
			t.Fatalf("no row %d", i)
		}
		rows[i] = row
	}
	at := func(i int, dx int) [3]uint8 {
		img := tr.Image()
		r, g, b, _ := img.RGBAAt(int(rows[i].X-SelectItemPadX+float32(dx)), int(rows[i].Y+rows[i].H/2)).RGBA()
		return [3]uint8{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8)}
	}
	if before, mid := at(0, 1), at(0, 3); before != mid {
		t.Errorf("without the focus the row already shows two strokes: %v and %v", before, mid)
	}
	if err := tr.Focus("L"); err != nil {
		t.Fatal(err)
	}
	tr.Key(0, ui.KeyDown)
	tr.Key(ui.Shift, ui.KeyDown)
	tr.Key(ui.Shift, ui.KeyDown)
	if got := chosen.PeekKeys(); len(got) != 3 {
		t.Fatalf("Down then Shift+Down twice chose %v, want all three rows", got)
	}
	if ring, inner := at(2, 1), at(2, 3); ring == inner {
		t.Errorf("the row the keys are on shows one stroke %v at both bands, want the pair", ring)
	}
	for _, i := range []int{0, 1} {
		if ring, inner := at(i, 1), at(i, 3); ring != inner {
			t.Errorf("chosen row %d rings beside the focus row: %v and %v", i, ring, inner)
		}
	}
}
