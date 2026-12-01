package vlenyui

import (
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
			open := true
			tr := ui.NewTester(func(c *ui.Context) {
				Dialog(c, &open, DialogProps{Title: tc.title, Description: tc.description}, nil)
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
	open := true
	tr := ui.NewTester(func(c *ui.Context) {
		Dialog(c, &open, DialogProps{Title: "Wide", Width: DialogWidthWide}, nil)
	}, windowWidth, 300)
	tr.Frame()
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
			open := true
			tr := ui.NewTester(func(c *ui.Context) {
				Dialog(c, &open, DialogProps{Title: "Frame"}, nil)
			}, 800, 600)
			tr.Frame()
			emptyHeight, ok := tr.AccessByRole(ui.RoleDialog, "Frame")
			if !ok {
				t.Fatal("no dialog named Frame")
			}

			open2 := true
			tr2 := ui.NewTester(func(c *ui.Context) {
				p := tc.p
				p.Title = "Frame"
				Dialog(c, &open2, p, nil)
			}, 800, 600)
			tr2.Frame()
			full, ok := tr2.AccessByRole(ui.RoleDialog, "Frame")
			if !ok {
				t.Fatal("no dialog named Frame")
			}
			for _, label := range tc.want {
				if _, ok := tr2.Access(label); !ok {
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
			open := true
			ran := ""
			tr := ui.NewTester(func(c *ui.Context) {
				Dialog(c, &open, DialogProps{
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
			if open != tc.wantOpen {
				t.Errorf("%s: open = %v, want %v", tc.name, open, tc.wantOpen)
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
			open := true
			ran := ""
			p := tc.p
			for _, act := range []*DialogButton{&p.Primary, &p.Secondary, &p.Close} {
				label := act.Label
				if label != "" {
					act.OnClick = func() { ran = label }
				}
			}
			tr := ui.NewTester(func(c *ui.Context) {
				Dialog(c, &open, p, nil)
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
			if open {
				t.Error("Return left the dialog open")
			}
		})
	}
}

// A field in the body keeps the focus the action row would otherwise take, so
// typing goes straight into the form the dialog asks for.
func TestDialogBodyKeepsFocus(t *testing.T) {
	open := true
	tr := ui.NewTester(func(c *ui.Context) {
		Dialog(c, &open, DialogProps{
			Title:   "Frame",
			Primary: DialogButton{Label: "Save"},
			Close:   DialogButton{Label: "Cancel"},
		}, func() {
			ui.TextInput(c, new(string)).AutoFocus()
		})
	}, 800, 600)
	tr.Frame()
	if tr.Focused("Save") {
		t.Fatal("the action row took the focus from the field in the body")
	}
}

// A disabled action takes no click.
func TestDialogDisabledActionIgnoresClick(t *testing.T) {
	open := true
	ran := false
	tr := ui.NewTester(func(c *ui.Context) {
		Dialog(c, &open, DialogProps{
			Title:   "Frame",
			Primary: DialogButton{Label: "Save", Disabled: true, OnClick: func() { ran = true }},
			Close:   DialogButton{Label: "Cancel"},
		}, nil)
	}, 800, 600)
	tr.Frame()
	_ = tr.Click("Save")
	tr.Frame()
	if ran || !open {
		t.Fatalf("a disabled action ran %v and left the dialog %v", ran, !open)
	}
}

// A body taller than the cap scrolls under a heading that stays, and the
// actions stay inside the window instead of running off the bottom.
func TestDialogTallBodyScrolls(t *testing.T) {
	open := true
	tr := ui.NewTester(func(c *ui.Context) {
		Dialog(c, &open, DialogProps{
			Title:   "Tall",
			Primary: DialogButton{Label: "OK"},
		}, func() {
			for i := 0; i < 40; i++ {
				ui.Text(c, "a line of content that takes a row")
			}
		})
	}, 800, 600)
	tr.Frame()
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
			open := true
			tr := ui.NewTester(func(c *ui.Context) {
				Dialog(c, &open, DialogProps{
					Title:     "Tall",
					MaxHeight: tc.maxH,
				}, func() {
					for i := 0; i < 40; i++ {
						ui.Text(c, "a line of content that takes a row")
					}
				})
			}, 800, tc.windowH)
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
