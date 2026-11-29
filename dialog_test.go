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

// A nil Footer draws no bottom bar at all, not even an empty row: an empty
// footer function still adds the row and its section gap, so the panel grows.
func TestDialogNilFooterDrawsNoBar(t *testing.T) {
	height := func(emptyFooter bool) float32 {
		open := true
		tr := ui.NewTester(func(c *ui.Context) {
			var footer func()
			if emptyFooter {
				footer = func() {}
			}
			Dialog(c, &open, DialogProps{Title: "Frame", Footer: footer}, nil)
		}, 800, 600)
		tr.Frame()
		info, ok := tr.AccessByRole(ui.RoleDialog, "Frame")
		if !ok {
			t.Fatal("no dialog named Frame")
		}
		return info.Bounds.H
	}
	if empty, none := height(true), height(false); empty <= none {
		t.Fatalf("empty footer height %v, nil footer height %v: the nil footer still drew a bar", empty, none)
	}
}

// A given Footer draws its content.
func TestDialogFooterContent(t *testing.T) {
	open := true
	tr := ui.NewTester(func(c *ui.Context) {
		Dialog(c, &open, DialogProps{
			Title:  "Frame",
			Footer: func() { PrimaryButton(c, "Confirm") },
		}, nil)
	}, 800, 600)
	tr.Frame()
	if _, ok := tr.Access("Confirm"); !ok {
		t.Fatal("the footer content was not built")
	}
}
