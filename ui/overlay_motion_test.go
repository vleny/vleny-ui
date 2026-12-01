package vlenyui

import "testing"

// A floating surface enters over the normal tempo on the enter curve, rising
// the given distance and growing from the given scale, and leaves over the
// fast tempo, fading in place as WinUI's overlays close (L-014).
func TestOverlayEnter(t *testing.T) {
	tr := overlayEnter(8, 0.97)
	if tr.Duration != MotionNormal {
		t.Errorf("duration = %v, want %v", tr.Duration, MotionNormal)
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
	if tr.Exit == nil {
		t.Fatal("no Exit motion: the panel would disappear at once")
	}
	if tr.Exit.Opacity != 0 || tr.Exit.Y != 0 {
		t.Errorf("Exit = Y %v, Opacity %v; want a fade in place", tr.Exit.Y, tr.Exit.Opacity)
	}
	if tr.ExitDuration != MotionFast {
		t.Errorf("exit duration = %v, want %v", tr.ExitDuration, MotionFast)
	}
}
