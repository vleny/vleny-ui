package uikit

import (
	"strings"
	"testing"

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
	return ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			Empty(c, p)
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
			tr := ui.NewTester(func(c *ui.Context) {
				p := EmptyProps{Icon: tc.icon, Title: tc.title, Description: tc.description}
				if tc.actionLabel != "" {
					p.Action = func() { PrimaryButton(c, tc.actionLabel) }
				}
				ui.Column(c).Fill().Children(func() { Empty(c, p) })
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

// The content stops at EmptyMaxWidth and stays centred in a wider window.
func TestEmptyContentWidthIsCapped(t *testing.T) {
	const windowWidth float32 = 800
	long := strings.Repeat("word ", 80)
	tr := emptyTestView(EmptyProps{Title: long})
	tr.Frame()
	box, ok := tr.Find(long)
	if !ok {
		t.Fatal("the long title was not drawn")
	}
	if box.W > EmptyMaxWidth+0.5 {
		t.Errorf("title width = %v, want at most %v", box.W, EmptyMaxWidth)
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

// A missing icon name is a programming error, not a silent blank.
func TestEmptyMissingIconPanics(t *testing.T) {
	_, panicked := recoverMessage(func() {
		emptyTestView(EmptyProps{Icon: "no-such-icon", Title: emptyTestTitle})
	})
	if !panicked {
		t.Fatal("Empty with a missing icon name did not panic")
	}
}
