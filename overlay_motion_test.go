package vlenyui

import "testing"

// A floating surface enters over the fast tempo on the enter curve, rising
// the given distance and growing from the given scale, and it has no exit:
// MyGo removes the overlay in the closing frame, so there is nowhere to play
// one (L-014).
func TestOverlayEnter(t *testing.T) {
	tr := overlayEnter(8, 0.97)
	if tr.Duration != MotionFast {
		t.Errorf("duration = %v, want %v", tr.Duration, MotionFast)
	}
	if tr.Ease == nil {
		t.Error("ease is nil, want the enter curve")
	}
	if tr.Enter == nil {
		t.Fatal("no Enter motion: the panel would appear at once")
	}
	if tr.Enter.Y != 8 || tr.Enter.Scale != 0.97 {
		t.Errorf("Enter = Y %v, Scale %v; want 8, 0.97", tr.Enter.Y, tr.Enter.Scale)
	}
	if tr.Enter.Opacity != 0 {
		t.Errorf("Enter opacity = %v, want 0 so the panel fades in", tr.Enter.Opacity)
	}
	if tr.Size {
		t.Error("Size is on: the panel would animate its bounds")
	}
	if !tr.Position || !tr.Colors || !tr.Shadows {
		t.Errorf("Position %v, Colors %v, Shadows %v; want all on", tr.Position, tr.Colors, tr.Shadows)
	}
	if tr.Exit != nil {
		t.Error("Exit is set: the closing frame removes the overlay, so it would never play")
	}
}
