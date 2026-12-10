package vlenyui

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func scrollViewerTester() *ui.Tester {
	return ui.NewTester(func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			ScrollViewer(func() {
				for i := range 50 {
					ui.Textf("line-%d", i).Style(s.Width(s.Fill))
				}
			}).Style(s.Width(200), s.Height(100)).Label("Scroll")
		})
	}, 300, 260)
}

// A wheel notch glides the content: the frames after it show it between the
// rest place and the place it comes to rest at.
func TestScrollViewerGlidesTheWheel(t *testing.T) {
	tr := scrollViewerTester()
	tr.Frame()
	before, ok := tr.Find("line-0")
	if !ok {
		t.Fatal("no content")
	}
	at := ui.Point{X: 120, Y: 60}
	tr.MoveTo(at)
	tr.Wheel(at, 0, 40, false, 0)
	for range 3 {
		tr.Frame()
	}
	mid, _ := tr.Find("line-0")
	if mid.Y >= before.Y {
		t.Fatalf("three frames after the wheel the content is at %v, want it moving from %v", mid.Y, before.Y)
	}
	for range 60 {
		tr.Frame()
	}
	after, _ := tr.Find("line-0")
	if after.Y >= before.Y {
		t.Errorf("the content came to rest at %v, want it scrolled from %v", after.Y, before.Y)
	}
	if mid.Y <= after.Y {
		t.Errorf("the mid frame at %v is already at or past the rest place %v, want between", mid.Y, after.Y)
	}
}

// A touchpad's precise move stays direct, as a finger's: one event moves the
// content to its place without an animation of the kit's.
func TestScrollViewerKeepsPreciseMovesDirect(t *testing.T) {
	tr := scrollViewerTester()
	tr.Frame()
	before, _ := tr.Find("line-0")
	at := ui.Point{X: 120, Y: 60}
	tr.MoveTo(at)
	tr.Wheel(at, 0, 40, true, 0)
	settled, _ := tr.Find("line-0")
	if settled.Y >= before.Y {
		t.Fatalf("a precise move did not move the content: %v -> %v", before.Y, settled.Y)
	}
	for range 3 {
		tr.Frame()
	}
	after, _ := tr.Find("line-0")
	if after.Y != settled.Y {
		t.Errorf("a precise move kept animating: %v then %v", settled.Y, after.Y)
	}
}
