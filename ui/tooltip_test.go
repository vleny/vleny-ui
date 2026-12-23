package vlenyui

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestTooltipPlacement checks that TooltipWith places the tip on the side and
// alignment its props ask for, with the kit's padding around the text.
func TestTooltipPlacement(t *testing.T) {
	tr := ui.NewTester(func() {
		ui.Column().Style(s.Padding(100, 40), s.Align(s.Start), s.Gap(60)).Children(func() {
			right := SecondaryButton("Right")
			TooltipWith(right, "Right tip", TooltipProps{
				Placement: ui.Placement{Side: ui.SideRight, Align: s.Start, Offset: 8},
			})
			below := SecondaryButton("Below")
			TooltipWith(below, "Below tip", TooltipProps{
				Placement: ui.Placement{Side: ui.SideBottom, Align: s.Center, Offset: 10},
			})
		})
	}, 600, 400)
	tr.Frame()

	rightInfo, ok := tr.AccessByRole(ui.RoleButton, "Right")
	if !ok {
		t.Fatal("no Right button")
	}
	right := rightInfo.Bounds
	tr.MoveTo(right.Center())
	tr.Advance(time.Second)
	tr.Frame()
	tip, ok := tr.Find("Right tip")
	if !ok {
		t.Fatal("no right tooltip")
	}
	if wantX := right.X + right.W + 8 + tooltipPaddingX; !near(tip.X, wantX) {
		t.Errorf("right tip x = %v, want %v", tip.X, wantX)
	}
	if wantY := right.Y + tooltipPaddingY; !near(tip.Y, wantY) {
		t.Errorf("right tip y = %v, want %v", tip.Y, wantY)
	}

	belowInfo, ok := tr.AccessByRole(ui.RoleButton, "Below")
	if !ok {
		t.Fatal("no Below button")
	}
	below := belowInfo.Bounds
	tr.MoveTo(below.Center())
	tr.Advance(time.Second)
	tr.Frame()
	tip, ok = tr.Find("Below tip")
	if !ok {
		t.Fatal("no below tooltip")
	}
	if wantY := below.Y + below.H + 10 + tooltipPaddingY; !near(tip.Y, wantY) {
		t.Errorf("below tip y = %v, want %v", tip.Y, wantY)
	}
	if !near(tip.Center().X, below.Center().X) {
		t.Errorf("below tip center x = %v, want %v", tip.Center().X, below.Center().X)
	}
}

// TestTooltipFollowsPointer checks that a tip following the pointer moves with
// it on both axes by default and on one axis when asked, while the default
// Tooltip stays centered above its anchor.
func TestTooltipFollowsPointer(t *testing.T) {
	tr := ui.NewTester(func() {
		ui.Column().Style(s.Padding(80, 0), s.Gap(20)).Children(func() {
			row := ui.Button("A row as wide as the window").Style(s.Width(s.Fill))
			TooltipWith(row, "Follows", TooltipProps{FollowPointer: true})
		})
	}, 400, 300)
	tr.Frame()
	row, ok := tr.Find("A row as wide as the window")
	if !ok {
		t.Fatal("no row")
	}

	var last ui.Rect
	for i, x := range []float32{row.X + 60, row.X + 200} {
		at := ui.Point{X: x, Y: row.Y + row.H/2}
		tr.MoveTo(at)
		if i == 0 {
			tr.Advance(time.Second)
		} else {
			tr.Advance(16 * time.Millisecond)
		}
		tip, ok := tr.Find("Follows")
		if !ok {
			t.Fatal("no following tooltip")
		}
		if !near(tip.Center().X, at.X) {
			t.Errorf("with pointer at x %v, tip center x = %v", at.X, tip.Center().X)
		}
		if wantY := at.Y - 6 - tip.H - tooltipPaddingY; !near(tip.Y, wantY) {
			t.Errorf("with pointer at y %v, tip y = %v, want %v", at.Y, tip.Y, wantY)
		}
		if i > 0 && near(tip.X, last.X) {
			t.Errorf("tip stayed at x %v as the pointer moved", tip.X)
		}
		last = tip
	}

	tr.MoveTo(ui.Point{X: row.X + row.W - 2, Y: row.Y + row.H/2})
	tr.Advance(16 * time.Millisecond)
	if tip, ok := tr.Find("Follows"); !ok || tip.X+tip.W > 400 {
		t.Errorf("by the window's edge, tip is at %+v, past 400", tip)
	}
}

// TestTooltipFollowAxes checks that FollowAxes narrows the pointer follow to
// the listed axis.
func TestTooltipFollowAxes(t *testing.T) {
	tr := ui.NewTester(func() {
		ui.Column().Style(s.Padding(80, 0)).Children(func() {
			row := ui.Button("Along x").Style(s.Width(s.Fill), s.Height(60))
			TooltipWith(row, "Across", TooltipProps{
				Placement:     ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 4},
				FollowPointer: true,
				FollowAxes:    []s.Axis{s.Horizontal},
			})
		})
	}, 400, 300)
	tr.Frame()
	row, ok := tr.Find("Along x")
	if !ok {
		t.Fatal("no row")
	}
	at := ui.Point{X: row.X + 120, Y: row.Y + 10}
	tr.MoveTo(at)
	tr.Advance(time.Second)
	tip, ok := tr.Find("Across")
	if !ok {
		t.Fatal("no tooltip")
	}
	if wantX := at.X + tooltipPaddingX; !near(tip.X, wantX) {
		t.Errorf("tip x = %v, want %v", tip.X, wantX)
	}
	if wantY := row.Y + row.H + 4 + tooltipPaddingY; !near(tip.Y, wantY) {
		t.Errorf("tip y = %v, want %v", tip.Y, wantY)
	}
	tr.MoveTo(ui.Point{X: at.X, Y: at.Y + 30})
	tr.Advance(16 * time.Millisecond)
	if moved, ok := tr.Find("Across"); !ok || moved != tip {
		t.Errorf("tip moved from %+v to %+v as the pointer moved down, following x alone", tip, moved)
	}
}

// TestTooltipDefaultStaysCentered checks that the original Tooltip keeps its
// default placement above the anchor, centered, and does not follow the
// pointer.
func TestTooltipDefaultStaysCentered(t *testing.T) {
	tr := ui.NewTester(func() {
		ui.Column().Style(s.Padding(80, 0)).Children(func() {
			row := ui.Button("Default row").Style(s.Width(s.Fill), s.Height(60))
			Tooltip(row, "Default tip")
		})
	}, 400, 300)
	tr.Frame()
	row, ok := tr.Find("Default row")
	if !ok {
		t.Fatal("no row")
	}
	var last ui.Rect
	for i, x := range []float32{row.X + 60, row.X + 200} {
		tr.MoveTo(ui.Point{X: x, Y: row.Y + row.H/2})
		if i == 0 {
			tr.Advance(time.Second)
		} else {
			tr.Advance(16 * time.Millisecond)
		}
		tip, ok := tr.Find("Default tip")
		if !ok {
			t.Fatal("no default tooltip")
		}
		if !near(tip.Center().X, row.Center().X) {
			t.Errorf("tip center x = %v, want row center %v", tip.Center().X, row.Center().X)
		}
		if wantY := row.Y - 6 - tip.H - tooltipPaddingY; !near(tip.Y, wantY) {
			t.Errorf("tip y = %v, want %v above the row", tip.Y, wantY)
		}
		if i > 0 && !near(tip.X, last.X) {
			t.Errorf("default tip moved from x %v to %v as the pointer moved", last.X, tip.X)
		}
		last = tip
	}
}

// A tip at the pointer shows above the pointer where it was when the tip
// appeared and stays there while the pointer moves on the anchor.
func TestTooltipAtPointerStaysWhereItShowed(t *testing.T) {
	tr := ui.NewTester(func() {
		ui.Column().Style(s.Padding(80, 0)).Children(func() {
			row := ui.Button("Wide row").Style(s.Width(s.Fill), s.Height(60))
			TooltipWith(row, "At pointer", TooltipProps{AtPointer: true})
		})
	}, 400, 300)
	tr.Frame()
	row, ok := tr.Find("Wide row")
	if !ok {
		t.Fatal("no row")
	}
	at := ui.Point{X: row.X + 120, Y: row.Y + 20}
	tr.MoveTo(at)
	tr.Advance(time.Second)
	tip, ok := tr.Find("At pointer")
	if !ok {
		t.Fatal("no tooltip")
	}
	if !near(tip.Center().X, at.X) {
		t.Errorf("tip center x = %v, want the pointer at %v", tip.Center().X, at.X)
	}
	if wantY := at.Y - 6 - tip.H - tooltipPaddingY; !near(tip.Y, wantY) {
		t.Errorf("tip y = %v, want %v above the pointer", tip.Y, wantY)
	}
	tr.MoveTo(ui.Point{X: at.X + 80, Y: at.Y + 10})
	tr.Advance(16 * time.Millisecond)
	if moved, ok := tr.Find("At pointer"); !ok || moved != tip {
		t.Errorf("tip moved from %+v to %+v as the pointer moved on the anchor", tip, moved)
	}
}
