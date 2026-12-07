package vlenyui

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// A dialog that measured no width takes the kit's default tier.
func TestDialogWidthFallsBack(t *testing.T) {
	tk := theme.Dark()
	for _, width := range []float32{0, -1} {
		if got := dialogMetricsOf(&tk, width).width; got != DialogWidthDefault {
			t.Errorf("width %v fell back to %v, want %v", width, got, DialogWidthDefault)
		}
	}
	if got := dialogMetricsOf(&tk, 600).width; got != 600 {
		t.Errorf("width 600 became %v", got)
	}
}

// RoleDialog takes its name from the panel, which takes the title, or the
// description when there is no title.
func TestDialogName(t *testing.T) {
	cases := []struct {
		name, title, description, want string
	}{
		{"title", "Delete note", "This cannot be undone", "Delete note"},
		{"description", "", "This cannot be undone", "This cannot be undone"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(true)
			tr := ui.NewTester(func() {
				Dialog(open, DialogProps{Title: tc.title, Description: tc.description}, nil)
			}, 800, 600)
			tr.Frame()
			info, ok := tr.AccessByRole(ui.RoleDialog, tc.want)
			if !ok {
				t.Fatalf("no dialog named %q", tc.want)
			}
			if info.Name != tc.want {
				t.Errorf("name %q, want %q", info.Name, tc.want)
			}
		})
	}
}

// A dialog wider than the window is capped to it instead of hanging off the
// edges.
func TestDialogFitsNarrowWindow(t *testing.T) {
	const windowWidth = 400
	open := ui.NewSignal(true)
	tr := ui.NewTester(func() {
		Dialog(open, DialogProps{Title: "Wide", Width: DialogWidthWide}, nil)
	}, windowWidth, 300)
	tr.Frame()
	tr.Advance(2 * MotionNormal) // the entry starts larger, and settles
	info, ok := tr.AccessByRole(ui.RoleDialog, "Wide")
	if !ok {
		t.Fatal("no dialog named Wide")
	}
	if info.Bounds.X < 0 || info.Bounds.X+info.Bounds.W > windowWidth+0.5 {
		t.Fatalf("bounds %+v overflow a %v DIP window", info.Bounds, float32(windowWidth))
	}
}

// Only the actions with a label draw a button, and a dialog with none draws no
// action row: an empty row would still add the section gap above it.
func TestDialogActionRowOnlyWithLabels(t *testing.T) {
	cases := []struct {
		name             string
		p                DialogProps
		want             []string
		wantRowDrawnMore bool
	}{
		{"none", DialogProps{}, nil, false},
		{"primary", DialogProps{Primary: DialogButton{Label: "Save"}}, []string{"Save"}, true},
		{"close only", DialogProps{Close: DialogButton{Label: "Dismiss"}}, []string{"Dismiss"}, true},
		{"all three", DialogProps{
			Primary:   DialogButton{Label: "Save"},
			Secondary: DialogButton{Label: "Save as"},
			Close:     DialogButton{Label: "Cancel"},
		}, []string{"Save", "Save as", "Cancel"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(true)
			tr := ui.NewTester(func() {
				Dialog(open, DialogProps{Title: "Frame"}, nil)
			}, 800, 600)
			tr.Frame()
			emptyHeight, ok := tr.AccessByRole(ui.RoleDialog, "Frame")
			if !ok {
				t.Fatal("no dialog named Frame")
			}

			open2 := ui.NewSignal(true)
			tr2 := ui.NewTester(func() {
				p := tc.p
				p.Title = "Frame"
				Dialog(open2, p, nil)
			}, 800, 600)
			tr2.Frame()
			full, ok := tr2.AccessByRole(ui.RoleDialog, "Frame")
			if !ok {
				t.Fatal("no dialog named Frame")
			}
			for _, label := range tc.want {
				if _, ok := tr2.AccessNamed(label); !ok {
					t.Errorf("%s: no button %q", tc.name, label)
				}
			}
			if tc.wantRowDrawnMore && full.Bounds.H <= emptyHeight.Bounds.H {
				t.Errorf("%s: dialog height %v, want more than %v without actions",
					tc.name, full.Bounds.H, emptyHeight.Bounds.H)
			}
		})
	}
}

// An action closes the dialog and runs its OnClick; a click on the backdrop
// or Escape closes it without running one.
func TestDialogActionCloses(t *testing.T) {
	cases := []struct {
		name     string
		press    func(tr *ui.Tester) error
		want     string
		wantOpen bool
	}{
		{"primary", func(tr *ui.Tester) error { return tr.Click("Save") }, "primary", false},
		{"secondary", func(tr *ui.Tester) error { return tr.Click("Save as") }, "secondary", false},
		{"close", func(tr *ui.Tester) error { return tr.Click("Cancel") }, "close", false},
		{"escape", func(tr *ui.Tester) error {
			tr.Key(0, ui.KeyEscape)
			return nil
		}, "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(true)
			ran := ""
			tr := ui.NewTester(func() {
				Dialog(open, DialogProps{
					Title:     "Frame",
					Primary:   DialogButton{Label: "Save", OnClick: func() { ran = "primary" }},
					Secondary: DialogButton{Label: "Save as", OnClick: func() { ran = "secondary" }},
					Close:     DialogButton{Label: "Cancel", OnClick: func() { ran = "close" }},
				}, nil)
			}, 800, 600)
			tr.Frame()
			if err := tc.press(tr); err != nil {
				t.Fatal(err)
			}
			tr.Frame()
			if ran != tc.want {
				t.Errorf("%s: OnClick ran %q, want %q", tc.name, ran, tc.want)
			}
			if open.Get() != tc.wantOpen {
				t.Errorf("%s: open = %v, want %v", tc.name, open.Get(), tc.wantOpen)
			}
		})
	}
}

// Return presses whatever button holds the focus, as it does on any button:
// the focus moves into the dialog as it opens, so a dialog with actions
// answers Return without the caller wiring anything.
func TestDialogReturnPressesFocusedAction(t *testing.T) {
	cases := []struct {
		name string
		p    DialogProps
		want string
	}{
		{"commit", DialogProps{
			Primary: DialogButton{Label: "Save"},
			Close:   DialogButton{Label: "Cancel"},
		}, "Save"},
		{"way out", DialogProps{
			Close: DialogButton{Label: "Dismiss"},
		}, "Dismiss"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(true)
			ran := ""
			p := tc.p
			for _, act := range []*DialogButton{&p.Primary, &p.Secondary, &p.Close} {
				label := act.Label
				if label != "" {
					act.OnClick = func() { ran = label }
				}
			}
			tr := ui.NewTester(func() {
				Dialog(open, p, nil)
			}, 800, 600)
			tr.Frame()
			if !tr.Focused(tc.want) {
				t.Fatalf("the focus is not on %q", tc.want)
			}
			tr.Key(0, ui.KeyEnter)
			tr.Frame()
			if ran != tc.want {
				t.Errorf("%q ran, want %q", ran, tc.want)
			}
			if open.Get() {
				t.Error("Return left the dialog open")
			}
		})
	}
}

// A field in the body keeps the focus the action row would otherwise take, so
// typing goes straight into the form the dialog asks for.
func TestDialogBodyKeepsFocus(t *testing.T) {
	open := ui.NewSignal(true)
	tr := ui.NewTester(func() {
		name := ui.NewSignal("")
		Dialog(open, DialogProps{
			Title:   "Frame",
			Primary: DialogButton{Label: "Save"},
			Close:   DialogButton{Label: "Cancel"},
		}, func() {
			ui.TextInput(name).AutoFocus()
		})
	}, 800, 600)
	tr.Frame()
	if tr.Focused("Save") {
		t.Fatal("the action row took the focus from the field in the body")
	}
}

// A disabled action takes no click.
func TestDialogDisabledActionIgnoresClick(t *testing.T) {
	open := ui.NewSignal(true)
	ran := false
	tr := ui.NewTester(func() {
		Dialog(open, DialogProps{
			Title:   "Frame",
			Primary: DialogButton{Label: "Save", Disabled: true, OnClick: func() { ran = true }},
			Close:   DialogButton{Label: "Cancel"},
		}, nil)
	}, 800, 600)
	tr.Frame()
	_ = tr.Click("Save")
	tr.Frame()
	if ran || !open.Get() {
		t.Fatalf("a disabled action ran %v and left the dialog %v", ran, !open.Get())
	}
}

// A body taller than the cap scrolls under a heading that stays, and the
// actions stay inside the window instead of running off the bottom.
func TestDialogTallBodyScrolls(t *testing.T) {
	open := ui.NewSignal(true)
	tr := ui.NewTester(func() {
		Dialog(open, DialogProps{
			Title:   "Tall",
			Primary: DialogButton{Label: "OK"},
		}, func() {
			for i := 0; i < 40; i++ {
				ui.Text("a line of content that takes a row")
			}
		})
	}, 800, 600)
	tr.Frame()
	tr.Advance(2 * MotionNormal) // the entry starts larger, and settles
	info, ok := tr.AccessByRole(ui.RoleDialog, "Tall")
	if !ok {
		t.Fatal("no dialog named Tall")
	}
	if info.Bounds.H > DialogMaxHeight+0.5 {
		t.Errorf("panel height %v, want at most %v", info.Bounds.H, DialogMaxHeight)
	}
	if info.Bounds.Y < 0 || info.Bounds.Y+info.Bounds.H > 600+0.5 {
		t.Errorf("panel bounds %+v leave a 600 DIP window", info.Bounds)
	}
	okRect, ok := tr.Find("OK")
	if !ok {
		t.Fatal("no action button")
	}
	if okRect.Y+okRect.H > 600 {
		t.Errorf("the action at %v is below the window", okRect)
	}
}

// MaxHeight caps the panel itself, and the window still caps it: a custom cap
// taller than the window cannot push the panel off the screen.
func TestDialogMaxHeightCap(t *testing.T) {
	cases := []struct {
		name       string
		maxH       float32
		windowH    int
		wantAtMost float32
	}{
		{"default cap", 0, 1000, DialogMaxHeight},
		{"custom cap", 300, 1000, 300},
		{"cap over the window", 5000, 600, 600},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(true)
			tr := ui.NewTester(func() {
				Dialog(open, DialogProps{
					Title:     "Tall",
					MaxHeight: tc.maxH,
				}, func() {
					for i := 0; i < 40; i++ {
						ui.Text("a line of content that takes a row")
					}
				})
			}, 800, float32(tc.windowH))
			tr.Frame()
			tr.Advance(2 * MotionNormal) // the entry starts larger, and settles
			// A pose runs in frames that only paint, so the accessibility
			// tree keeps the last build's pose until a build follows.
			tr.Frame()
			info, ok := tr.AccessByRole(ui.RoleDialog, "Tall")
			if !ok {
				t.Fatal("no dialog named Tall")
			}
			if info.Bounds.H > tc.wantAtMost+0.5 {
				t.Errorf("height %v, want at most %v", info.Bounds.H, tc.wantAtMost)
			}
		})
	}
}

// A dialog comes in larger and contracts into place, as WinUI 3's ContentDialog
// does: on its opening frame it is wider and taller than where it settles.
func TestDialogEntersFromLarger(t *testing.T) {
	// A dialog open in the app's first frame shows at once: MyGo plays an
	// Enter only in a parent the frame before showed, so the dialog opens
	// after the window has painted.
	open := ui.NewSignal(false)
	tr := ui.NewTester(func() {
		Dialog(open, DialogProps{Title: "Frame", Width: 400}, func() {
			ui.Text("body")
		})
	}, 800, 600)
	tr.Frame()
	open.Set(true)
	tr.Frame()
	opening, ok := tr.AccessByRole(ui.RoleDialog, "Frame")
	if !ok {
		t.Fatal("no dialog on its opening frame")
	}
	tr.Advance(2 * MotionNormal)
	// A pose runs in frames that only paint, so the accessibility tree keeps
	// the last build's pose until a build follows.
	tr.Frame()
	atRest, ok := tr.AccessByRole(ui.RoleDialog, "Frame")
	if !ok {
		t.Fatal("no dialog at rest")
	}
	if opening.Bounds.W <= atRest.Bounds.W {
		t.Errorf("opening frame is %v wide, want wider than the settled %v: the entry starts larger by scale %v",
			opening.Bounds.W, atRest.Bounds.W, MotionDialogScale)
	}
	// The opening frame is one refresh into the enter curve, so it has already
	// eased part of the way from MotionDialogScale to 1. A 3% window keeps the
	// assertion meaningful without pinning the curve's sample.
	if ratio := opening.Bounds.W / atRest.Bounds.W; math.Abs(float64(ratio-MotionDialogScale)) > 0.03 {
		t.Errorf("opening/settled width = %.3f, want about the entry scale %.2f (±0.03)",
			ratio, MotionDialogScale)
	}
	// The first frame must still read as "larger", not just as the constant
	// the code happened to pass: a scale that drifted down to 1.001 would
	// otherwise agree with itself.
	if ratio := opening.Bounds.W / atRest.Bounds.W; ratio < 1.02 {
		t.Errorf("opening/settled width = %.3f, want the dialog clearly larger than rest", ratio)
	}
	if opening.Bounds.Y >= atRest.Bounds.Y {
		t.Errorf("opening top %v, want above the settled top %v: a scaling panel grows around its centre",
			opening.Bounds.Y, atRest.Bounds.Y)
	}
}

// A closed dialog leaves the way it came instead of vanishing: MyGo keeps the
// overlay's nodes built through the exit, out of assistive technology's tree
// and taking no input, and lets them go once the fast tempo has run.
func TestDialogLeavesAfterClosing(t *testing.T) {
	open := ui.NewSignal(true)
	ran := 0
	var content ui.Element
	tr := ui.NewTester(func() {
		Dialog(open, DialogProps{
			Title: "Frame",
			Close: DialogButton{Label: "Cancel", OnClick: func() { ran++ }},
		}, func() { content = ui.Text("body") })
	}, 800, 600)
	tr.Frame()
	tr.Advance(2 * MotionNormal)
	// A pose runs in frames that only paint, so the accessibility tree keeps
	// the last build's pose until a build follows.
	tr.Frame()
	if _, ok := tr.AccessByRole(ui.RoleDialog, "Frame"); !ok {
		t.Fatal("no dialog at rest")
	}
	atRest := content.Bounds()

	open.Set(false)
	tr.Frame()
	if !tr.FrameRequested() {
		t.Error("a closing dialog asks for no frames")
	}

	tr.Advance(MotionFast / 2)
	if !tr.FrameRequested() {
		t.Error("the dialog left before its exit ended")
	}
	if !content.Valid() {
		t.Fatal("the dialog vanished instead of leaving")
	}
	// The panel grows back towards its entry size, carrying its content.
	if mid := content.Bounds(); mid.W <= atRest.W {
		t.Errorf("midway content is %v wide, want wider than the settled %v", mid.W, atRest.W)
	}
	if err := tr.Click("Cancel"); err == nil || ran != 0 {
		t.Errorf("a leaving dialog took a click: ran %d, err %v", ran, err)
	}

	tr.Advance(2 * MotionFast)
	if _, ok := tr.AccessByRole(ui.RoleDialog, "Frame"); ok {
		t.Error("the dialog stayed after its exit")
	}
	if tr.FrameRequested() {
		t.Error("a closed dialog still asks for frames")
	}
}

// Under reduced motion the panel's pose goes at once but it still leaves with
// a fade, and the overlay is let go once that fade has run.
func TestDialogExitUnderReducedMotion(t *testing.T) {
	open := ui.NewSignal(true)
	var content ui.Element
	tr := ui.NewTester(func() {
		Dialog(open, DialogProps{Title: "Frame"}, func() { content = ui.Text("body") })
	}, 800, 600)
	tr.SetPreferences(ui.Preferences{ReduceMotion: true})
	tr.Frame()
	tr.Advance(2 * MotionNormal)
	tr.Frame()
	atRest := content.Bounds()

	open.Set(false)
	tr.Frame()
	// The pose goes at once, but opacity still animates, so frames are still
	// asked for and the layer stays unread until the fade ends.
	if !tr.FrameRequested() {
		t.Error("a closing dialog under reduced motion asks for no frames")
	}
	tr.Advance(MotionFast / 2)
	if !tr.FrameRequested() {
		t.Error("the dialog left before its fade ended")
	}
	if !content.Valid() {
		t.Fatal("the dialog vanished instead of fading under reduced motion")
	}
	// With reduced motion the panel holds its settled pose while it fades; a
	// Width that moved here would mean the scale was still animating.
	if mid := content.Bounds(); math.Abs(float64(mid.W-atRest.W)) > 0.5 {
		t.Errorf("midway content is %v wide, want the settled %v under reduced motion", mid.W, atRest.W)
	}
	tr.Advance(2 * MotionFast)
	if _, ok := tr.AccessByRole(ui.RoleDialog, "Frame"); ok {
		t.Error("the dialog never left")
	}
	if content.Valid() {
		t.Error("the dialog's content is still valid after its fade")
	}
	if tr.FrameRequested() {
		t.Error("a closed dialog still asks for frames")
	}
}

// A dialog opened again while it is leaving comes back to its place, and can
// leave a second time instead of staying.
func TestDialogReopensWhileLeaving(t *testing.T) {
	open := ui.NewSignal(true)
	tr := ui.NewTester(func() {
		Dialog(open, DialogProps{Title: "Frame"}, nil)
	}, 800, 600)
	tr.Frame()
	tr.Advance(2 * MotionNormal)
	// A pose runs in frames that only paint, so the accessibility tree keeps
	// the last build's pose until a build follows.
	tr.Frame()
	atRest, ok := tr.AccessByRole(ui.RoleDialog, "Frame")
	if !ok {
		t.Fatal("no dialog at rest")
	}

	open.Set(false)
	tr.Frame()
	tr.Advance(MotionFast / 3)
	open.Set(true)
	tr.Frame()
	tr.Advance(2 * MotionFast)
	tr.Frame()
	back, ok := tr.AccessByRole(ui.RoleDialog, "Frame")
	if !ok {
		t.Fatal("the reopened dialog is gone")
	}
	if !nearRect(back.Bounds, atRest.Bounds) {
		t.Errorf("reopened bounds %+v, want %+v", back.Bounds, atRest.Bounds)
	}

	open.Set(false)
	tr.Frame()
	tr.Advance(2 * MotionFast)
	if _, ok := tr.AccessByRole(ui.RoleDialog, "Frame"); ok {
		t.Error("the dialog stayed after its second exit")
	}
}
