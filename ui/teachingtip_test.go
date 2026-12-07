package vlenyui

import (
	"fmt"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// tipScene draws a fixed 40 DIP target in the middle of an 800 by 600 window
// and the tip for p beside it.
func tipScene(open *ui.Signal[bool], p TeachingTipProps) *ui.Tester {
	return ui.NewTester(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
			target := ui.Box().Style(s.Width(40), s.Height(40))
			TeachingTip(target, open, p, nil)
		})
	}, 800, 600)
}

// tipSceneTop puts the same target against the window's top edge, where a tip
// asked above it has no room.
func tipSceneTop(open *ui.Signal[bool], p TeachingTipProps) *ui.Tester {
	return ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center)).Children(func() {
			target := ui.Box().Style(s.Width(40), s.Height(40))
			TeachingTip(target, open, p, nil)
		})
	}, 800, 600)
}

// tipPanel draws p while open and returns the panel's bounds once settled.
func tipPanel(t *testing.T, tr *ui.Tester, name string) ui.Rect {
	t.Helper()
	tr.Frame()
	tr.Advance(2 * MotionFast)
	info, ok := tr.AccessByRole(ui.RolePopup, name)
	if !ok {
		t.Fatalf("no teaching tip named %q", name)
	}
	return info.Bounds
}

// The tip takes its frame from the tokens, falls back to the default width and
// never grows past the cap.
func TestTeachingTipMetrics(t *testing.T) {
	tk := theme.Dark()
	cases := []struct {
		width, want float32
	}{
		{0, teachingTipWidth},
		{-10, teachingTipWidth},
		{300, 300},
		{teachingTipMaxWidth + 100, teachingTipMaxWidth},
	}
	for _, tc := range cases {
		if got := teachingTipMetricsOf(&tk, tc.width).width; got != tc.want {
			t.Errorf("width %v became %v, want %v", tc.width, got, tc.want)
		}
	}
	m := teachingTipMetricsOf(&tk, 0)
	if m.padding != teachingTipPadding || m.minHeight != teachingTipMinHeight ||
		m.maxHeight != teachingTipMaxHeight || m.maxWidth != teachingTipMaxWidth {
		t.Errorf("frame = padding %v, height %v..%v, max width %v; want the tokens", m.padding, m.minHeight, m.maxHeight, m.maxWidth)
	}
	if m.radius != tk.RadiusLG {
		t.Errorf("radius = %v, want the RadiusLG token %v", m.radius, tk.RadiusLG)
	}
	if want := teachingTipTailShort - teachingTipTailOverlap; m.tailGap() != want {
		t.Errorf("tail gap = %v, want %v", m.tailGap(), want)
	}
}

// An unknown placement folds onto Auto instead of asking for an unknown side.
func TestTeachingTipUnknownPlacementFallsBackToAuto(t *testing.T) {
	for _, p := range []TeachingTipPlacement{TeachingTipPlacement(99), TeachingTipPlacement(-1)} {
		if got := placementKnown(p); got != TeachingTipAuto {
			t.Errorf("placement %v folded to %v, want Auto", p, got)
		}
	}
}

// A tip needs the flag it opens and closes; a nil one is a programming error.
func TestTeachingTipNilOpenPanics(t *testing.T) {
	msg, panicked := recoverMessage(func() {
		TeachingTip(ui.Element{}, nil, TeachingTipProps{}, nil)
	})
	if !panicked {
		t.Fatal("TeachingTip with a nil open signal did not panic")
	}
	if !strings.Contains(msg, "TeachingTip") || !strings.Contains(msg, "open") {
		t.Fatalf("panic message = %q, want it to name TeachingTip and the open signal", msg)
	}
}

// Each side hangs the panel its tail's depth from the target edge and centres
// it on the target, which the test places in the middle of the window.
func TestTeachingTipPlacementGeometry(t *testing.T) {
	const (
		wantW = float32(teachingTipWidth)
		gap   = float32(teachingTipTailShort - teachingTipTailOverlap)
	)
	cases := []struct {
		name      string
		placement TeachingTipPlacement
		check     func(b ui.Rect) error
	}{
		{"top", TeachingTipTop, func(b ui.Rect) error {
			if !near(b.Y+b.H, 280-gap) || !near(b.X, 240) || !near(b.W, wantW) {
				return placementError(b)
			}
			return nil
		}},
		{"bottom", TeachingTipBottom, func(b ui.Rect) error {
			if !near(b.Y, 320+gap) || !near(b.X, 240) || !near(b.W, wantW) {
				return placementError(b)
			}
			return nil
		}},
		{"left", TeachingTipLeft, func(b ui.Rect) error {
			if !near(b.X+b.W, 380-gap) || !near(b.Y+b.H/2, 300) {
				return placementError(b)
			}
			return nil
		}},
		{"right", TeachingTipRight, func(b ui.Rect) error {
			if !near(b.X, 420+gap) || !near(b.Y+b.H/2, 300) {
				return placementError(b)
			}
			return nil
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(true)
			tr := tipScene(open, TeachingTipProps{Title: "Tip", Placement: tc.placement})
			if err := tc.check(tipPanel(t, tr, "Tip")); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// A corner placement lines the tip up with a target edge, so its body reaches
// past the target and the tail stays near its middle.
func TestTeachingTipCornerGeometry(t *testing.T) {
	const gap = float32(teachingTipTailShort - teachingTipTailOverlap)
	cases := []struct {
		name      string
		placement TeachingTipPlacement
		check     func(b ui.Rect) error
	}{
		{"top right", TeachingTipTopRight, func(b ui.Rect) error {
			if !near(b.X, 380) || !near(b.Y+b.H, 280-gap) {
				return placementError(b)
			}
			return nil
		}},
		{"top left", TeachingTipTopLeft, func(b ui.Rect) error {
			if !near(b.X+b.W, 420) || !near(b.Y+b.H, 280-gap) {
				return placementError(b)
			}
			return nil
		}},
		{"left top", TeachingTipLeftTop, func(b ui.Rect) error {
			if !near(b.X+b.W, 380-gap) || !near(b.Y, 280) {
				return placementError(b)
			}
			return nil
		}},
		{"right top", TeachingTipRightTop, func(b ui.Rect) error {
			if !near(b.X, 420+gap) || !near(b.Y, 280) {
				return placementError(b)
			}
			return nil
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(true)
			tr := tipScene(open, TeachingTipProps{Title: "Tip", Placement: tc.placement})
			if err := tc.check(tipPanel(t, tr, "Tip")); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// Auto starts above the target and the layout flips it below when the window
// leaves no room there, tail included.
func TestTeachingTipFlipsWithoutRoom(t *testing.T) {
	open := ui.NewSignal(true)
	tr := tipSceneTop(open, TeachingTipProps{Title: "Tip", Placement: TeachingTipAuto})
	b := tipPanel(t, tr, "Tip")
	if want := float32(40 + teachingTipTailShort - teachingTipTailOverlap); !near(b.Y, want) {
		t.Fatalf("flipped tip top = %v, want %v below the target", b.Y, want)
	}
}

// Hiding the tail keeps the placement and the gap, only the triangle goes.
func TestTeachingTipHideTailKeepsPlacement(t *testing.T) {
	open := ui.NewSignal(true)
	tr := tipScene(open, TeachingTipProps{Title: "Tip", Placement: TeachingTipTop, HideTail: true})
	if b := tipPanel(t, tr, "Tip"); !near(b.Y+b.H, 280-(teachingTipTailShort-teachingTipTailOverlap)) {
		t.Fatalf("tip bottom = %v, want the same gap with no tail", b.Y+b.H)
	}
}

// WinUI 3's button matrix: a footer close takes the X away, an action alone
// keeps the X, light dismiss leaves no button at all, and neither label leaves
// the X alone to close the tip.
func TestTeachingTipButtonMatrix(t *testing.T) {
	cases := []struct {
		name        string
		props       TeachingTipProps
		headerX     bool
		action      bool
		footerClose bool
	}{
		{"none", TeachingTipProps{CloseTitle: "Dismiss"}, true, false, false},
		{"action", TeachingTipProps{ActionLabel: "Got it", CloseTitle: "Dismiss"}, true, true, false},
		{"action and close", TeachingTipProps{ActionLabel: "Got it", CloseLabel: "Close", CloseTitle: "Dismiss"}, false, true, true},
		{"close", TeachingTipProps{CloseLabel: "Close", CloseTitle: "Dismiss"}, false, false, true},
		{"light dismiss", TeachingTipProps{LightDismiss: true, CloseTitle: "Dismiss"}, false, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(true)
			p := tc.props
			p.Title = "Tip"
			tr := tipScene(open, p)
			tr.Frame()
			tr.Advance(2 * MotionFast)
			_, hasX := tr.AccessByRole(ui.RoleButton, "Dismiss")
			if hasX != tc.headerX {
				t.Errorf("header X present = %v, want %v", hasX, tc.headerX)
			}
			_, hasAction := tr.AccessByRole(ui.RoleButton, "Got it")
			if hasAction != tc.action {
				t.Errorf("action button present = %v, want %v", hasAction, tc.action)
			}
			_, hasClose := tr.AccessByRole(ui.RoleButton, "Close")
			if hasClose != tc.footerClose {
				t.Errorf("footer close present = %v, want %v", hasClose, tc.footerClose)
			}
			if !tc.headerX && !tc.action && !tc.footerClose && tc.props.LightDismiss {
				for _, a := range tr.AccessAll() {
					if a.Role == ui.RoleButton {
						t.Errorf("light dismiss tip drew a button %q", a.Name)
					}
				}
			}
		})
	}
}

// The action runs and leaves the tip open; both close buttons close it.
func TestTeachingTipActions(t *testing.T) {
	t.Run("action runs and stays", func(t *testing.T) {
		open := ui.NewSignal(true)
		runs := 0
		tr := tipScene(open, TeachingTipProps{
			Title: "Tip", ActionLabel: "Got it", CloseTitle: "Dismiss",
			OnAction: func() { runs++ },
		})
		tr.Frame()
		tr.Advance(2 * MotionFast)
		if err := tr.Click("Got it"); err != nil {
			t.Fatal(err)
		}
		tr.Frame()
		if runs != 1 {
			t.Fatalf("OnAction ran %d times, want 1", runs)
		}
		if !open.Get() {
			t.Fatal("the action closed the tip")
		}
	})
	t.Run("header X closes", func(t *testing.T) {
		open := ui.NewSignal(true)
		tr := tipScene(open, TeachingTipProps{Title: "Tip", CloseTitle: "Dismiss"})
		tr.Frame()
		tr.Advance(2 * MotionFast)
		clickButton(t, tr, "Dismiss")
		tr.Frame()
		if open.Get() {
			t.Fatal("the header X left the tip open")
		}
	})
	t.Run("footer close closes", func(t *testing.T) {
		open := ui.NewSignal(true)
		tr := tipScene(open, TeachingTipProps{Title: "Tip", CloseLabel: "Close"})
		tr.Frame()
		tr.Advance(2 * MotionFast)
		if err := tr.Click("Close"); err != nil {
			t.Fatal(err)
		}
		tr.Frame()
		if open.Get() {
			t.Fatal("the footer close left the tip open")
		}
	})
}

// Escape and a press outside close the tip, as MyGo's anchored overlays do.
func TestTeachingTipDismiss(t *testing.T) {
	t.Run("escape", func(t *testing.T) {
		open := ui.NewSignal(true)
		tr := tipScene(open, TeachingTipProps{Title: "Tip", CloseTitle: "Dismiss"})
		tr.Frame()
		tr.Advance(2 * MotionFast)
		tr.Key(0, ui.KeyEscape)
		tr.Frame()
		if open.Get() {
			t.Fatal("Escape left the tip open")
		}
	})
	t.Run("press outside", func(t *testing.T) {
		open := ui.NewSignal(true)
		tr := tipScene(open, TeachingTipProps{Title: "Tip", CloseTitle: "Dismiss"})
		tr.Frame()
		tr.Advance(2 * MotionFast)
		// The press stays down for a frame: the press outside reads the
		// frame's press, which a click's release has already cleared.
		tr.Press(ui.Point{X: 5, Y: 5}, 0)
		tr.Frame()
		tr.Release(ui.Point{X: 5, Y: 5})
		tr.Frame()
		if open.Get() {
			t.Fatal("a press outside left the tip open")
		}
	})
}

// Without a target the tip sits centered above the window's bottom edge, 24
// DIPs clear of it, and draws no tail.
func TestTeachingTipUntargeted(t *testing.T) {
	open := ui.NewSignal(true)
	tr := ui.NewTester(func() {
		TeachingTip(ui.Element{}, open, TeachingTipProps{Title: "Tip"}, nil)
	}, 800, 600)
	b := tipPanel(t, tr, "Tip")
	if !near(b.Y+b.H, 600-teachingTipUntargetedMargin) {
		t.Fatalf("untargeted tip bottom = %v, want %v", b.Y+b.H, float32(600-teachingTipUntargetedMargin))
	}
	if !near(b.X+b.W/2, 400) {
		t.Fatalf("untargeted tip centre x = %v, want 400", b.X+b.W/2)
	}
}

// A closed tip draws nothing.
func TestTeachingTipClosedDrawsNothing(t *testing.T) {
	open := ui.NewSignal(false)
	tr := tipScene(open, TeachingTipProps{Title: "Tip"})
	tr.Frame()
	if _, ok := tr.AccessByRole(ui.RolePopup, "Tip"); ok {
		t.Fatal("a closed teaching tip drew a panel")
	}
}

// The panel's name falls back from Label to Title to Subtitle.
func TestTeachingTipNameFallsBack(t *testing.T) {
	cases := []struct {
		props TeachingTipProps
		want  string
	}{
		{TeachingTipProps{Label: "Named", Title: "Title", Subtitle: "Subtitle"}, "Named"},
		{TeachingTipProps{Title: "Title", Subtitle: "Subtitle"}, "Title"},
		{TeachingTipProps{Subtitle: "Subtitle"}, "Subtitle"},
	}
	for _, tc := range cases {
		open := ui.NewSignal(true)
		tr := tipScene(open, tc.props)
		if got := tipPanel(t, tr, tc.want); got.W <= 0 {
			t.Errorf("no tip named %q", tc.want)
		}
	}
}

// The tail centres on the target and stays a token's margin clear of each end.
func TestTeachingTipTailAlong(t *testing.T) {
	tk := theme.Dark()
	m := teachingTipMetricsOf(&tk, 0)
	const (
		origin = 100
		length = 320
	)
	low := float32(origin + teachingTipTailEdge + teachingTipTailLong/2)
	high := float32(origin + length - teachingTipTailEdge - teachingTipTailLong/2)
	if got := tailAlong(origin, length, 250, m); got != 250 {
		t.Errorf("tail centre = %v, want the target's 250", got)
	}
	if got := tailAlong(origin, length, 0, m); got != low {
		t.Errorf("tail centre = %v, want the near clamp %v", got, low)
	}
	if got := tailAlong(origin, length, 1000, m); got != high {
		t.Errorf("tail centre = %v, want the far clamp %v", got, high)
	}
}

// The tail leaves from the panel's edge against the target, and from the side
// the layout flipped it to.
func TestTeachingTipTailSideOf(t *testing.T) {
	cases := []struct {
		side ui.Side
		want tailSide
	}{
		{ui.SideTop, tailBottom},
		{ui.SideBottom, tailTop},
		{ui.SideRight, tailLeft},
		{ui.SideLeft, tailRight},
	}
	for _, tc := range cases {
		if got := tailSideOfPlacement(tc.side); got != tc.want {
			t.Errorf("side %v tails from %v, want %v", tc.side, got, tc.want)
		}
	}
}

// clickButton presses the center of the button named name.
func clickButton(t *testing.T, tr *ui.Tester, name string) {
	t.Helper()
	info, ok := tr.AccessByRole(ui.RoleButton, name)
	if !ok {
		t.Fatalf("no button named %q", name)
	}
	tr.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
}

// placementError reports the bounds a placement check rejected.
func placementError(b ui.Rect) error {
	return fmt.Errorf("tip bounds x %.1f..%.1f, y %.1f..%.1f do not match the placement",
		b.X, b.X+b.W, b.Y, b.Y+b.H)
}

// A ghost replaying a closed panel reports no placement; the tail keeps the
// last side it knew instead of vanishing before the panel finishes exiting.
func TestTeachingTipTailKeepsSideAcrossGhost(t *testing.T) {
	if got := tailSideFrom(0, tailBottom); got != tailBottom {
		t.Errorf("a panel with no placement tailed from %v, want the last side", got)
	}
	if got := tailSideFrom(ui.SideTop, tailRight); got != tailBottom {
		t.Errorf("a new placement tailed from %v, want the placement's side", got)
	}
	if got := tailSideFrom(0, tailNone); got != tailNone {
		t.Errorf("no placement and no history tailed from %v, want none", got)
	}
}
