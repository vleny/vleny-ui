package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// A floating surface enters small and set towards its trigger, then settles,
// and leaves over the fast tempo instead of vanishing. The panel is the one
// Popover, Menu and the other overlays share through applyPanel, so one probe
// covers the shared overlayEnter recipe.
func TestPopoverOverlayMotion(t *testing.T) {
	open := ui.NewSignal(false)
	tr := ui.NewTester(func() {
		Popover(ui.Text("anchor"), open, PopoverProps{Label: "Tip"}, func() {
			ui.Text("body")
		})
	}, 800, 600)
	tr.Frame()

	open.Set(true)
	tr.Frame()
	opening, ok := tr.AccessByRole(ui.RolePopup, "Tip")
	if !ok {
		t.Fatal("no popover on its opening frame")
	}

	tr.Advance(2 * MotionNormal)
	tr.Frame()
	atRest, ok := tr.AccessByRole(ui.RolePopup, "Tip")
	if !ok {
		t.Fatal("no popover at rest")
	}
	if opening.Bounds.W >= atRest.Bounds.W*0.99 {
		t.Errorf("opening frame is %v wide, want smaller than the settled %v scaled from %v",
			opening.Bounds.W, atRest.Bounds.W, MotionOverlayScale)
	}
	if opening.Bounds.Y >= atRest.Bounds.Y {
		t.Errorf("opening top %v, want above the settled top %v: the panel slides towards its trigger",
			opening.Bounds.Y, atRest.Bounds.Y)
	}

	open.Set(false)
	tr.Frame()
	if !tr.FrameRequested() {
		t.Error("a closing popover asks for no frames")
	}
	tr.Advance(MotionFast / 2)
	if !tr.FrameRequested() {
		t.Error("the popover left before half its exit")
	}
	tr.Advance(MotionFast / 2)
	if tr.FrameRequested() {
		t.Error("a popover still asks for frames after the fast exit tempo")
	}
	if _, ok := tr.AccessByRole(ui.RolePopup, "Tip"); ok {
		t.Error("the popover stayed after its exit")
	}
}
