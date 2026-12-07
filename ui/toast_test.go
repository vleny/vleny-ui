package vlenyui

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// A toast's Type selects the tone, and so the icon, it shares with the message
// surface. An unknown or empty type falls back to information rather than
// drawing nothing.
func TestToastTypeMapping(t *testing.T) {
	tk := theme.Dark()
	cases := []struct {
		typ      string
		tone     Tone
		iconName string
	}{
		{"success", ToneSuccess, "circle-check"},
		{"error", ToneError, "circle-alert"},
		{"warning", ToneWarning, "triangle-alert"},
		{"info", ToneInfo, "info"},
		{"", ToneInfo, "info"},
		{"nonsense", ToneInfo, "info"},
	}
	for _, tc := range cases {
		if got := toastKind(tc.typ); got != tc.tone {
			t.Errorf("type %q chose tone %v, want %v", tc.typ, got, tc.tone)
			continue
		}
		if got := toastTone(&tk, tc.typ).icon; got != Icon(tc.iconName) {
			t.Errorf("type %q icon is not %q", tc.typ, tc.iconName)
		}
	}
}

// The close button draws the embedded "x". Touching it here catches a missing
// file at test time rather than at the first toast.
func TestToastCloseIcon(t *testing.T) {
	if Icon("x") == nil {
		t.Fatal("the x icon is missing from icons/")
	}
}

// The viewport takes no pointer while no toast shows: the page under it, in
// the corner where a toast would sit, keeps its clicks. A full-window
// viewport would swallow every click of the window, because the column
// holding the toasts follows the pointer over all of it.
func TestToastEmptyViewportLetsClicksThrough(t *testing.T) {
	var clicks int
	tr := ui.NewTester(func() {
		ui.Button("Under").Style(
			s.Position(s.Absolute), s.Bottom(0), s.Right(0),
			s.Width(320), s.Height(200),
		).OnClick(func() { clicks++ })
		ToastViewport(ToastViewportProps{})
	}, 800, 600)
	tr.Frame()
	r, found := tr.Find("Under")
	if !found {
		t.Fatal("the button under the viewport is missing")
	}
	tr.ClickAt(r.Center())
	if clicks != 1 {
		t.Fatalf("the empty viewport took the click: button clicked %d times", clicks)
	}
}

// A toast takes its own pointer: its action runs while it shows. The viewport
// column still wraps the stack, so the pointer resting on a toast still
// reaches MyGo's hover there.
func TestToastButtonsStayClickable(t *testing.T) {
	var actions int
	added := false
	tr := ui.NewTester(func() {
		c := ui.Current()
		if !added {
			added = true
			c.AddToast(ui.Toast{
				ID:       "toast-action",
				Title:    "Deleted",
				Action:   "Undo",
				OnAction: func() { actions++ },
				Timeout:  -1,
			})
		}
		ToastViewport(ToastViewportProps{CloseLabel: "Dismiss"})
	}, 800, 600)
	tr.Frame()
	if err := tr.Click("Undo"); err != nil {
		t.Fatalf("the toast's action is not clickable: %v", err)
	}
	if actions != 1 {
		t.Fatalf("the action ran %d times, want 1", actions)
	}
	if tr.HasText("Deleted") {
		t.Fatal("the toast stays after its action")
	}
}

// A toast leaving returns the pointer to the page under it: while it shows it
// takes the pointer where it sits, and once it is gone the button behind it
// takes clicks again. The count of toasts changes what shows, not what takes
// the pointer.
func TestToastViewportHitAcrossClose(t *testing.T) {
	const label = "Dismiss"
	var clicks int
	added := false
	tr := ui.NewTester(func() {
		c := ui.Current()
		ui.Button("Under").Style(
			s.Position(s.Absolute), s.Bottom(0), s.Right(0),
			s.Width(400), s.Height(300),
		).OnClick(func() { clicks++ })
		if !added {
			added = true
			c.AddToast(ui.Toast{ID: "toast-close", Title: "Saved", Timeout: -1})
		}
		ToastViewport(ToastViewportProps{CloseLabel: label})
	}, 800, 600)
	tr.Frame()
	toast, found := tr.Find("Saved")
	if !found {
		t.Fatal("the toast is missing")
	}
	// The showing toast takes the pointer over the page.
	tr.ClickAt(toast.Center())
	if clicks != 0 {
		t.Fatalf("the toast let its click through: button clicked %d times", clicks)
	}
	// Its close button takes its own click.
	if err := tr.Click(label); err != nil {
		t.Fatalf("the toast's close is not clickable: %v", err)
	}
	tr.Advance(MotionFast + time.Millisecond)
	tr.Frame()
	if tr.HasText("Saved") {
		t.Fatal("the toast stays after its close")
	}
	// Where the toast sat, the page takes the pointer again.
	tr.ClickAt(toast.Center())
	if clicks != 1 {
		t.Fatalf("the emptied viewport took the click: button clicked %d times", clicks)
	}
}

// A toast sits in the corner Position names, one viewport padding in from
// each edge. An unknown position falls back to the bottom right.
func TestToastPosition(t *testing.T) {
	const w, h = 800, 600
	cases := []struct {
		name string
		pos  ToastPosition
	}{
		{"default", ToastBottomRight},
		{"bottom left", ToastBottomLeft},
		{"top right", ToastTopRight},
		{"top left", ToastTopLeft},
		{"unknown", ToastPosition(99)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			added := false
			tr := ui.NewTester(func() {
				c := ui.Current()
				if !added {
					added = true
					c.AddToast(ui.Toast{ID: "toast-position", Title: "Saved", Timeout: -1})
				}
				ToastViewport(ToastViewportProps{Position: tc.pos})
			}, w, h)
			tr.Frame()
			info, found := tr.AccessByRole(ui.RoleStatus, "")
			if !found {
				t.Fatal("the toast is not a status")
			}
			pos := toastPositionOf(tc.pos)
			b := info.Bounds
			if pos.right() {
				if right := b.X + b.W; !near(right, w-toastViewportPadding) {
					t.Errorf("right edge at %v, want %v", right, w-toastViewportPadding)
				}
			} else if !near(b.X, toastViewportPadding) {
				t.Errorf("left edge at %v, want %v", b.X, toastViewportPadding)
			}
			if pos.top() {
				if !near(b.Y, toastViewportPadding) {
					t.Errorf("top edge at %v, want %v", b.Y, toastViewportPadding)
				}
			} else if bottom := b.Y + b.H; !near(bottom, h-toastViewportPadding) {
				t.Errorf("bottom edge at %v, want %v", bottom, h-toastViewportPadding)
			}
		})
	}
}

// The corners stay physical in a right-to-left window: the default stays at
// the right edge rather than following the end of the line.
func TestToastPositionRightToLeft(t *testing.T) {
	const w = 800
	added := false
	tr := ui.NewTester(func() {
		c := ui.Current()
		if !added {
			added = true
			c.AddToast(ui.Toast{ID: "toast-rtl", Title: "Saved", Timeout: -1})
		}
		ToastViewport(ToastViewportProps{})
	}, w, 600)
	tr.SetDirection(ui.RightToLeft)
	info, found := tr.AccessByRole(ui.RoleStatus, "")
	if !found {
		t.Fatal("the toast is not a status")
	}
	if right := info.Bounds.X + info.Bounds.W; !near(right, w-toastViewportPadding) {
		t.Errorf("right edge at %v, want %v", right, w-toastViewportPadding)
	}
}

// The stack grows away from its corner, so the newest toast is nearest the
// bottom on a bottom stack and nearest the top on a top one.
func TestToastStackOrder(t *testing.T) {
	cases := []struct {
		name        string
		pos         ToastPosition
		newestFirst bool
	}{
		{"bottom", ToastBottomRight, false},
		{"top", ToastTopRight, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			added := false
			tr := ui.NewTester(func() {
				c := ui.Current()
				if !added {
					added = true
					c.AddToast(ui.Toast{ID: "first", Title: "First", Timeout: -1})
					c.AddToast(ui.Toast{ID: "second", Title: "Second", Timeout: -1})
				}
				ToastViewport(ToastViewportProps{Position: tc.pos})
			}, 800, 600)
			tr.Frame()
			first, ok := tr.Find("First")
			if !ok {
				t.Fatal("the first toast is missing")
			}
			second, ok := tr.Find("Second")
			if !ok {
				t.Fatal("the second toast is missing")
			}
			if got := second.Y < first.Y; got != tc.newestFirst {
				t.Errorf("newest above oldest = %v, want %v (first %v, second %v)",
					got, tc.newestFirst, first.Y, second.Y)
			}
		})
	}
}

// The close button appears only when the caller names it, and takes that name.
// An empty label leaves no unnamed button in the toast.
func TestToastCloseButton(t *testing.T) {
	const label = "Dismiss"
	cases := []struct {
		name       string
		closeLabel string
		want       bool
	}{
		{"unnamed", "", false},
		{"named", label, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			added := false
			tr := ui.NewTester(func() {
				c := ui.Current()
				if !added {
					added = true
					c.AddToast(ui.Toast{ID: "toast-test", Title: "Saved", Timeout: -1})
				}
				ToastViewport(ToastViewportProps{CloseLabel: tc.closeLabel})
			}, 800, 600)
			tr.Frame()
			info, found := tr.AccessByRole(ui.RoleButton, tc.closeLabel)
			if found != tc.want {
				t.Fatalf("close button found %v, want %v", found, tc.want)
			}
			if tc.want && info.Name != label {
				t.Errorf("close button name %q, want %q", info.Name, label)
			}
		})
	}
}
