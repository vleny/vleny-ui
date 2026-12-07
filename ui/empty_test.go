package vlenyui

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	emptyTestTitle       = "Nothing here"
	emptyTestDescription = "Create the first item"
	emptyTestAction      = "Create"
)

// emptyTestView draws an empty state alone in a window, in a host that fills
// it, so the state has the room it expects.
func emptyTestView(p EmptyProps) *ui.Tester {
	return ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			Empty(p)
		})
	}, 800, 600)
}

// Each slot is drawn only when the caller fills it: a missing title,
// description or action leaves no line behind.
func TestEmptyDrawsFilledSlotsOnly(t *testing.T) {
	cases := []struct {
		name                                   string
		icon, title, description, actionLabel  string
		wantTitle, wantDescription, wantAction bool
	}{
		{"all", "package", emptyTestTitle, emptyTestDescription, emptyTestAction, true, true, true},
		{"no title", "package", "", emptyTestDescription, emptyTestAction, false, true, true},
		{"no description", "package", emptyTestTitle, "", emptyTestAction, true, false, true},
		{"no action", "package", emptyTestTitle, emptyTestDescription, "", true, true, false},
		{"bare", "", "", "", "", false, false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tr := ui.NewTester(func() {
				p := EmptyProps{Icon: tc.icon, Title: tc.title, Description: tc.description}
				if tc.actionLabel != "" {
					p.Action = func() { PrimaryButton(tc.actionLabel) }
				}
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() { Empty(p) })
			}, 800, 600)
			tr.Frame()

			if got := tr.HasText(emptyTestTitle); got != tc.wantTitle {
				t.Errorf("title drawn = %v, want %v", got, tc.wantTitle)
			}
			if got := tr.HasText(emptyTestDescription); got != tc.wantDescription {
				t.Errorf("description drawn = %v, want %v", got, tc.wantDescription)
			}
			_, action := tr.AccessByRole(ui.RoleButton, emptyTestAction)
			if action != tc.wantAction {
				t.Errorf("action drawn = %v, want %v", action, tc.wantAction)
			}
		})
	}
}

// The icon takes the box above the title only when named: the title moves down
// by half the icon and its gap, because the centred stack grows both ways.
func TestEmptyIconDraws(t *testing.T) {
	titleY := func(icon string) (float32, bool) {
		tr := emptyTestView(EmptyProps{
			Icon:        icon,
			Title:       emptyTestTitle,
			Description: emptyTestDescription,
		})
		tr.Frame()
		box, ok := tr.Find(emptyTestTitle)
		return box.Y, ok
	}
	withIcon, ok := titleY("package")
	if !ok {
		t.Fatal("the title was not drawn")
	}
	withoutIcon, ok := titleY("")
	if !ok {
		t.Fatal("the title was not drawn without an icon")
	}
	if withIcon <= withoutIcon {
		t.Errorf("title y with icon %v, without %v: the icon took no room", withIcon, withoutIcon)
	}
}

// The content stops at the frozen 320 and stays centred in a wider window.
func TestEmptyContentWidthIsCapped(t *testing.T) {
	const (
		windowWidth float32 = 800
		maxWidth    float32 = 320
	)
	long := strings.Repeat("word ", 80)
	tr := emptyTestView(EmptyProps{Title: long})
	tr.Frame()
	box, ok := tr.Find(long)
	if !ok {
		t.Fatal("the long title was not drawn")
	}
	if box.W > maxWidth+0.5 {
		t.Errorf("title width = %v, want at most %v", box.W, maxWidth)
	}
	if center := box.X + box.W/2; center < windowWidth/2-1 || center > windowWidth/2+1 {
		t.Errorf("title center = %v, want the window's %v", center, windowWidth/2)
	}
}

// The stack sits in the middle of the region it fills.
func TestEmptyCentersVertically(t *testing.T) {
	const windowHeight float32 = 600
	tr := emptyTestView(EmptyProps{Title: emptyTestTitle})
	tr.Frame()
	box, ok := tr.Find(emptyTestTitle)
	if !ok {
		t.Fatal("the title was not drawn")
	}
	if center := box.Y + box.H/2; center < windowHeight/2-1 || center > windowHeight/2+1 {
		t.Errorf("title center = %v, want the window's %v", center, windowHeight/2)
	}
}

// A fixed-height host centres the stack in that height.
func TestEmptyCentersInFixedHeight(t *testing.T) {
	const (
		hostHeight float32 = 300
		wantCenter float32 = 150
	)
	tr := ui.NewTester(func() {
		ui.Column().Style(s.Width(400), s.Height(hostHeight)).Children(func() {
			Empty(EmptyProps{Title: emptyTestTitle})
		})
	}, 800, 600)
	tr.Frame()
	box, ok := tr.Find(emptyTestTitle)
	if !ok {
		t.Fatal("the title was not drawn")
	}
	if center := box.Y + box.H/2; center < wantCenter-1 || center > wantCenter+1 {
		t.Errorf("title center = %v, want %v", center, wantCenter)
	}
}

// An all-empty Empty draws nothing: a following sibling stays where it sat
// without it, in a row and in a column.
func TestEmptyZeroValueLeavesSiblingsAlone(t *testing.T) {
	markerX := func(withEmpty bool) float32 {
		tr := ui.NewTester(func() {
			ui.Row().Children(func() {
				if withEmpty {
					Empty(EmptyProps{})
				}
				ui.Text("after")
			})
		}, 200, 100)
		tr.Frame()
		box, ok := tr.Find("after")
		if !ok {
			t.Fatal("the marker was not drawn")
		}
		return box.X
	}
	if got, base := markerX(true), markerX(false); got != base {
		t.Errorf("row marker moved to %v from %v: the empty state took room", got, base)
	}

	markerY := func(withEmpty bool) float32 {
		tr := ui.NewTester(func() {
			ui.Column().Children(func() {
				if withEmpty {
					Empty(EmptyProps{})
				}
				ui.Text("after")
			})
		}, 200, 100)
		tr.Frame()
		box, ok := tr.Find("after")
		if !ok {
			t.Fatal("the marker was not drawn")
		}
		return box.Y
	}
	if got, base := markerY(true), markerY(false); got != base {
		t.Errorf("column marker moved to %v from %v: the empty state took room", got, base)
	}
}

// The icon name may come from saved data, so a name the set does not have
// draws no icon and leaves the rest of the state alone.
func TestEmptyUnknownIconDrawsNothing(t *testing.T) {
	tr := emptyTestView(EmptyProps{Icon: "no-such-icon", Title: emptyTestTitle})
	tr.Frame()
	if !tr.HasText(emptyTestTitle) {
		t.Fatal("the title disappeared with its unknown icon")
	}
}
