package vlenyui

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// A control whose own s.Dynamic follows a signal keeps updating when the
// caller adds a binding after it that sets nothing, as a false s.When: the
// style must not stay at what it was built with. This covers MyGo #4308.
func TestUpgradeDynamicUpdatesBesideFalseWhen(t *testing.T) {
	value := ui.NewSignal(50.0)
	tt := ui.NewTester(func() {
		row := ScrubLabel(value, 0, 100, 1, ScrubLabelProps{Label: "Opacity"})
		row.Style(s.When(func() bool { return false }, s.Opacity(0.5)))
	}, 300, 120)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	info, ok := tt.AccessByRole(ui.RoleSlider, "Opacity")
	if !ok {
		t.Fatal("the scrub label has no slider role")
	}
	cx, cy := info.Bounds.Center().X, info.Bounds.Center().Y
	rest := tt.Image().RGBAAt(int(info.Bounds.X+2), int(cy))
	restyled := tt.Stats().Restyled

	tt.MoveTo(ui.Point{X: cx, Y: cy})
	tt.Advance(200 * time.Millisecond)
	hover := tt.Image().RGBAAt(int(info.Bounds.X+2), int(cy))
	if hover == rest {
		t.Errorf("hovering left the row at %v: the Dynamic beside a false When did not update", rest)
	}
	if tt.Stats().Restyled <= restyled {
		t.Error("the row never restyled as the Dynamic ran again")
	}
}

// The drag copy of a reorderable tab is an opaque raised card styled from the
// theme, not the base's translucent default, and the reorder still completes
// after the window has been idle. This covers MyGo #4268 and the DragLook part
// of the upstream reorder options.
func TestUpgradeTabDragLookOpaqueAndSurvivesIdle(t *testing.T) {
	names := ui.NewSignalFunc([]string{"One", "Two", "Three"}, slices.Equal[[]string])
	selected := ui.NewSignal(0)
	tt := ui.NewTesterWith(func() {
		ui.Dynamic(func() {
			Tabs(selected, names.Get(), TabsProps{
				Reorder: func(from, to int) {
					names.Set(ui.MoveItems(names.Peek(), []int{from}, to))
				},
			})
		})
	}, 480, 220, ui.TesterOptions{Dark: true})
	tt.Frame()
	tt.Advance(3 * time.Second)

	one, ok := tt.AccessByRole(ui.RoleTab, "One")
	if !ok {
		t.Fatal("the strip has no tab named One")
	}
	two, ok := tt.AccessByRole(ui.RoleTab, "Two")
	if !ok {
		t.Fatal("the strip has no tab named Two")
	}
	from := ui.Point{X: one.Bounds.X + tabsPaddingX + 8, Y: one.Bounds.Y + one.Bounds.H/2}
	tt.Press(from, 0)
	tt.MoveTo(ui.Point{X: from.X + 8, Y: from.Y + 8})
	at := ui.Point{X: 360, Y: 150}
	tt.MoveTo(at)
	want := Theme().Resolve(theme.SurfaceRaised)
	// The copy sits at the pointer less the press offset (tabsPaddingX+8);
	// sample inside its leading padding, clear of the label's glyphs.
	got := tt.Image().RGBAAt(int(at.X)-16, int(at.Y))
	if got.R != want.R || got.G != want.G || got.B != want.B || got.A != 255 {
		t.Errorf("drag copy paints %v, want the opaque raised surface %v", got, want)
	}
	to := ui.Point{X: two.Bounds.X + two.Bounds.W*3/4, Y: two.Bounds.Y + two.Bounds.H/2}
	tt.MoveTo(to)
	tt.Release(to)
	tt.Frame()
	tt.Frame()
	if got := names.Peek(); !slices.Equal(got, []string{"Two", "One", "Three"}) {
		t.Fatalf("dragging after idle left %v, want [Two One Three]", got)
	}
}

// A faded element that keeps a layer shows its own icon, not one drawn later
// elsewhere: the layer drawn late after the window rested matches it drawn
// from the start. This covers MyGo #4296.
func TestUpgradeFadedIconDrawnLateMatchesFresh(t *testing.T) {
	down := ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 5v14M5 12l7 7 7-7"/></svg>`))
	up := ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M18 15l-6-6-6 6"/></svg>`))
	draw := func(late bool) []byte {
		other := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			ui.Box().Style(s.Opacity(0.5), s.Width(32), s.Height(32), s.Background(theme.SurfaceRaised)).
				Children(func() { ui.Icon(down).Style(s.Width(32), s.Height(32)).AccessHidden(true) })
			ui.Show(other, func() { ui.Icon(up).Style(s.Width(33), s.Height(33)).AccessHidden(true) })
		}, 100, 100)
		defer tt.Close()
		tt.Frame()
		if late {
			other.Set(true)
			tt.Frame()
		}
		img := tt.Image()
		var box []byte
		for y := range 32 {
			row := img.Pix[y*img.Stride : y*img.Stride+4*32]
			box = append(box, row...)
		}
		return box
	}
	want, got := draw(false), draw(true)
	if !slices.Equal(want, got) {
		t.Error("the faded icon drawn late differs from it drawn from the start")
	}
}

// A dynamically rebuilt list moves the hover to the row under the pointer:
// the old row leaves its hover and the new one enters it. This covers the
// behavior around MyGo #4100.
func TestUpgradeDynamicListRebuildHoverFollowsPointer(t *testing.T) {
	items := ui.NewSignalFunc([]string{"A", "B", "C"}, slices.Equal[[]string])
	var events []string
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			ui.For(items, func(name string) string { return name }, func(name string) {
				ui.Box().Style(s.Height(40), s.Width(s.Fill)).
					OnHover(func(in bool) {
						if in {
							events = append(events, "+"+name)
						} else {
							events = append(events, "-"+name)
						}
					}).
					Children(func() { ui.Text(name) })
			})
		})
	}, 200, 200)
	tt.Frame()
	pos := func(t *testing.T, name string) ui.Rect {
		t.Helper()
		r, ok := tt.Find(name)
		if !ok {
			t.Fatalf("no row named %s", name)
		}
		return r
	}
	a := pos(t, "A")
	tt.MoveTo(ui.Point{X: 100, Y: a.Center().Y})
	tt.Frame()
	if len(events) == 0 || events[len(events)-1] != "+A" {
		t.Fatalf("hovering row A gave events %v", events)
	}

	items.Set([]string{"D", "E", "F"})
	tt.Frame()
	tt.Frame()
	events = events[:0]
	e := pos(t, "E")
	tt.MoveTo(ui.Point{X: 100, Y: e.Center().Y})
	tt.Frame()
	if len(events) == 0 || events[len(events)-1] != "+E" {
		t.Errorf("moving onto rebuilt row E gave events %v, want +E", events)
	}
}
