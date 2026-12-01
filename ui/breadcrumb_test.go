package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// breadcrumbTrail shows one path for the behavior tests below.
func breadcrumbTrail(items []string, picked *int, p BreadcrumbBarProps) *ui.Tester {
	var onPick func(int)
	if picked != nil {
		onPick = func(i int) { *picked = i }
	}
	return ui.NewTester(func(c *ui.Context) {
		BreadcrumbBar(c, items, onPick, p)
	}, 640, 200)
}

var breadcrumbPath = []string{"Home", "Projects", "Vleny"}

// The steps but the last are links in a navigation landmark, and a click
// reports the step's place; the last step is the current page and takes no
// input.
func TestBreadcrumbBarLinksPickAncestor(t *testing.T) {
	picked := -1
	tt := breadcrumbTrail(breadcrumbPath, &picked, BreadcrumbBarProps{Label: "Path"})

	landmark, ok := tt.AccessByRole(ui.RoleNavigation, "Path")
	if !ok {
		t.Fatal("the path has no navigation landmark")
	}
	if landmark.Bounds.H != InlineHeight {
		t.Errorf("bar height = %v, want the InlineHeight token %v", landmark.Bounds.H, InlineHeight)
	}
	for i, name := range breadcrumbPath[:len(breadcrumbPath)-1] {
		link, ok := tt.AccessByRole(ui.RoleLink, name)
		if !ok {
			t.Fatalf("no link named %s", name)
		}
		if !link.Focusable {
			t.Errorf("link %s is not focusable", name)
		}
		if link.Bounds.H != InlineHeight {
			t.Errorf("link %s height = %v, want the InlineHeight token %v", name, link.Bounds.H, InlineHeight)
		}
		if link.PosInSet != i+1 || link.SetSize != len(breadcrumbPath) {
			t.Errorf("link %s place = %d of %d, want %d of %d",
				name, link.PosInSet, link.SetSize, i+1, len(breadcrumbPath))
		}
	}
	last := breadcrumbPath[len(breadcrumbPath)-1]
	cur, ok := tt.AccessByRole(ui.RoleText, last)
	if !ok {
		t.Fatalf("no text named %s for the current page", last)
	}
	if cur.Current != ui.CurrentPage {
		t.Errorf("current step's aria-current = %v, want the current page", cur.Current)
	}
	if cur.Focusable {
		t.Error("the current step takes the focus")
	}
	if _, ok := tt.AccessByRole(ui.RoleLink, last); ok {
		t.Error("the current step is exposed as a link")
	}

	if err := tt.Click("Projects"); err != nil {
		t.Fatal(err)
	}
	if picked != 1 {
		t.Errorf("clicking Projects picked %d, want 1", picked)
	}
}

// A focused link takes Enter, as a link does, and reports its place; Space
// scrolls instead of picking, which a button would not.
func TestBreadcrumbBarKeys(t *testing.T) {
	picked := -1
	tt := breadcrumbTrail(breadcrumbPath, &picked, BreadcrumbBarProps{Label: "Path"})

	tt.Key(0, ui.KeyTab)
	home, ok := tt.AccessByRole(ui.RoleLink, "Home")
	if !ok || !home.Focused {
		t.Fatalf("Tab put the focus on Home = (%v, %v), want it focused", home.Focused, ok)
	}
	tt.Key(0, ui.KeySpace)
	if picked != -1 {
		t.Errorf("Space on the link picked %d, want it left alone", picked)
	}
	tt.Key(0, ui.KeyEnter)
	if picked != 0 {
		t.Errorf("Enter on Home picked %d, want 0", picked)
	}

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if picked != 1 {
		t.Errorf("Enter on the second step picked %d, want 1", picked)
	}
}

// A path longer than its width folds its leading steps behind an ellipsis
// named by the caller; the menu lists exactly those steps and a pick names
// the step's place in the whole path.
func TestBreadcrumbBarFoldsLeadingSteps(t *testing.T) {
	items := []string{"Application", "Documents", "Projects", "Final Report"}
	picked := -1
	p := BreadcrumbBarProps{Label: "Path", Width: 200, Overflow: "More"}
	tt := breadcrumbTrail(items, &picked, p)

	if _, ok := tt.AccessByRole(ui.RoleLink, "Application"); ok {
		t.Fatal("the leading step is still shown instead of folding")
	}
	more, ok := tt.AccessByRole(ui.RoleMenuButton, "More")
	if !ok {
		t.Fatal("no ellipsis button named More")
	}
	if more.HasPopup != ui.PopupMenu {
		t.Errorf("the ellipsis opens %v, want a menu", more.HasPopup)
	}
	cur, ok := tt.AccessByRole(ui.RoleText, "Final Report")
	if !ok || cur.Current != ui.CurrentPage {
		t.Fatalf("the current step = (%v, %v), want it shown as the current page", cur.Current, ok)
	}

	if err := tt.Click("More"); err != nil {
		t.Fatal(err)
	}
	var hidden []string
	for _, node := range tt.AccessAll() {
		if node.Role == ui.RoleMenuItem {
			hidden = append(hidden, node.Name)
		}
	}
	if len(hidden) == 0 {
		t.Fatal("the ellipsis menu lists nothing")
	}
	if len(hidden) >= len(items) {
		t.Fatalf("the menu lists %d steps, want fewer than the whole path", len(hidden))
	}
	for i, label := range hidden {
		if label != items[i] {
			t.Fatalf("menu step %d = %q, want the path's %q", i, label, items[i])
		}
	}
	// A pick from the menu names the step's place in the whole path.
	if err := tt.Click(hidden[len(hidden)-1]); err != nil {
		t.Fatal(err)
	}
	if picked != len(hidden)-1 {
		t.Errorf("choosing %q picked %d, want %d", hidden[len(hidden)-1], picked, len(hidden)-1)
	}
	if more, ok := tt.AccessByRole(ui.RoleMenuButton, "More"); !ok || more.Expanded {
		t.Errorf("the ellipsis after a pick = (%v, %v), want the menu closed", more.Expanded, ok)
	}
}

// With the room for the whole path, every step shows as a link and no
// ellipsis is drawn.
func TestBreadcrumbBarWidePathDoesNotFold(t *testing.T) {
	picked := -1
	p := BreadcrumbBarProps{Label: "Path", Width: 800, Overflow: "More"}
	tt := breadcrumbTrail(breadcrumbPath, &picked, p)

	for _, name := range breadcrumbPath[:len(breadcrumbPath)-1] {
		if _, ok := tt.AccessByRole(ui.RoleLink, name); !ok {
			t.Fatalf("no link named %s in a wide path", name)
		}
	}
	if _, ok := tt.AccessByRole(ui.RoleMenuButton, "More"); ok {
		t.Error("a wide path drew the ellipsis")
	}
}

// Right to left, the root sits at the right edge and the current page at the
// left, and a click still reports the step's place.
func TestBreadcrumbBarRightToLeft(t *testing.T) {
	picked := -1
	tt := breadcrumbTrail(breadcrumbPath, &picked, BreadcrumbBarProps{Label: "Path"})
	tt.SetDirection(ui.RightToLeft)

	home, _ := tt.AccessByRole(ui.RoleLink, "Home")
	projects, _ := tt.AccessByRole(ui.RoleLink, "Projects")
	cur, _ := tt.AccessByRole(ui.RoleText, "Vleny")
	if !(home.Bounds.X > projects.Bounds.X && projects.Bounds.X > cur.Bounds.X) {
		t.Errorf("steps run Home %v, Projects %v, Vleny %v, want them right to left",
			home.Bounds.X, projects.Bounds.X, cur.Bounds.X)
	}
	if err := tt.Click("Projects"); err != nil {
		t.Fatal(err)
	}
	if picked != 1 {
		t.Errorf("clicking Projects picked %d, want 1", picked)
	}
}

// An empty path and a nil pick draw without a panic, and the landmark keeps
// the caller's name.
func TestBreadcrumbBarEmpty(t *testing.T) {
	tt := breadcrumbTrail(nil, nil, BreadcrumbBarProps{Label: "Path"})
	if _, ok := tt.AccessByRole(ui.RoleNavigation, "Path"); !ok {
		t.Fatal("an empty path lost its navigation landmark")
	}

	tt = breadcrumbTrail(breadcrumbPath, nil, BreadcrumbBarProps{Label: "Path"})
	if err := tt.Click("Projects"); err != nil {
		t.Fatal(err)
	}
}

// The fit keeps the current step and the longest suffix of ancestors that
// fits beside the ellipsis, and leaves a path at or under the width whole.
func TestBreadcrumbFit(t *testing.T) {
	const sep, ellipsis = float32(10), float32(30)
	steps := []struct {
		name   string
		widths []float32
		width  float32
		start  int
		more   bool
	}{
		{"no width", []float32{20, 20, 20}, 0, 0, false},
		{"one step", []float32{20}, 10, 0, false},
		{"fits", []float32{20, 20, 20, 20}, 200, 0, false},
		{"exact", []float32{20, 20}, 50, 0, false},
		{"drops the first", []float32{60, 20, 20}, 90, 1, true},
		{"drops more than the first", []float32{60, 20, 20}, 80, 2, true},
		{"drops a prefix", []float32{20, 20, 20, 20}, 100, 2, true},
		// The ellipsis is wider than the step it would hide, so showing
		// both steps costs less; the current label shortens instead.
		{"fold would not save", []float32{20, 20}, 40, 0, false},
		{"narrow fold would not save", []float32{20, 20}, 10, 0, false},
		{"fold saves a wide prefix", []float32{40, 100}, 100, 1, true},
		{"empty", nil, 100, 0, false},
	}
	for _, s := range steps {
		start, more := breadcrumbFit(s.widths, s.width, sep, ellipsis)
		if start != s.start || more != s.more {
			t.Errorf("%s: fit = (%d, %v), want (%d, %v)", s.name, start, more, s.start, s.more)
		}
	}
}

// The room left for the current step is what the cap leaves after the other
// visible steps, their chevrons, the ellipsis and the step's insets.
func TestBreadcrumbCurrentRoom(t *testing.T) {
	widths := []float32{60, 40, 30}
	// 120 less the ellipsis (32), its chevron (12), the step at 1 and its
	// chevron (40 + 12), and the current step's inset (16).
	if got, want := breadcrumbCurrentRoom(widths, 1, true, 120, 12), float32(120-32-12-40-12-16); got != want {
		t.Errorf("room with the ellipsis = %v, want %v", got, want)
	}
	// With only the current step visible, only its inset is taken.
	if got, want := breadcrumbCurrentRoom(widths, 2, false, 120, 12), float32(120-16); got != want {
		t.Errorf("room without the ellipsis = %v, want %v", got, want)
	}
	if got := breadcrumbCurrentRoom(widths, 0, false, 0, 12); got != 0 {
		t.Errorf("room without a cap = %v, want 0", got)
	}
}
