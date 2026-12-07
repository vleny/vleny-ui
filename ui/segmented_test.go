package vlenyui

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// segmentedControl shows one control for the behavior tests below.
func segmentedControl(selected *ui.Signal[int]) *ui.Tester {
	return ui.NewTester(func() {
		Segmented(selected, []string{"List", "Grid", "Board"})
	}, 320, 240)
}

// A click writes the segment's index back into the pointer; assistive
// technology sees a radio group whose segments are radio buttons, the chosen
// one checked.
func TestSegmentedClickChooses(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := segmentedControl(selected)

	if _, ok := tt.AccessByRole(ui.RoleRadioGroup, ""); !ok {
		t.Fatal("the control has no radio group role")
	}
	if err := tt.Click("Grid"); err != nil {
		t.Fatal(err)
	}
	if selected.Get() != 1 {
		t.Errorf("selected = %d after clicking Grid, want 1", selected.Get())
	}
	grid, ok := tt.AccessByRole(ui.RoleRadio, "Grid")
	if !ok {
		t.Fatal("the control has no segment named Grid")
	}
	if !grid.Checked || !grid.Segment {
		t.Errorf("the clicked segment = (checked %v, segment %v), want both set", grid.Checked, grid.Segment)
	}
	if list, ok := tt.AccessByRole(ui.RoleRadio, "List"); !ok || list.Checked {
		t.Errorf("the segment left behind = (%v, %v), want it unchecked", list.Checked, ok)
	}
}

// The control is one stop of Tab; the arrows choose and write the choice back
// into the pointer.
func TestSegmentedKeysChoose(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := segmentedControl(selected)

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if selected.Get() != 1 {
		t.Errorf("Right chose %d, want 1", selected.Get())
	}
	tt.Key(0, ui.KeyLeft)
	if selected.Get() != 0 {
		t.Errorf("Left chose %d, want 0", selected.Get())
	}
}

// The track takes the inline height, and each segment's fill sits inside the
// track's padding.
func TestSegmentedHeight(t *testing.T) {
	selected := ui.NewSignal(0)
	tt := segmentedControl(selected)

	track, ok := tt.AccessByRole(ui.RoleRadioGroup, "")
	if !ok {
		t.Fatal("the control has no radio group role")
	}
	if track.Bounds.H != InlineHeight {
		t.Errorf("track height = %v, want the InlineHeight token %v", track.Bounds.H, InlineHeight)
	}
	want := InlineHeight - 2*segmentedPadding
	for _, name := range []string{"List", "Grid", "Board"} {
		seg, ok := tt.AccessByRole(ui.RoleRadio, name)
		if !ok {
			t.Fatalf("no segment named %s", name)
		}
		if seg.Bounds.H != want {
			t.Errorf("segment %s height = %v, want the track less its padding %v", name, seg.Bounds.H, want)
		}
	}
}

// The track is as wide as its segments even where the parent would stretch it,
// as a column does by default: the wash ends at the track's padding past the
// last segment instead of running to the parent's edge. FillEqually still
// takes the parent's width and shares it, which the caller asks for.
func TestSegmentedTrackFitsContent(t *testing.T) {
	selected := ui.NewSignal(0)
	build := func(fill bool) *ui.Tester {
		return ui.NewTester(func() {
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				track := Segmented(selected, []string{"List", "Grid", "Board"})
				if fill {
					track.Style(s.Width(s.Fill))
				}
			})
		}, 320, 240)
	}

	tt := build(false)
	track, ok := tt.AccessByRole(ui.RoleRadioGroup, "")
	if !ok {
		t.Fatal("the control has no radio group role")
	}
	last, ok := tt.AccessByRole(ui.RoleRadio, "Board")
	if !ok {
		t.Fatal("the control has no segment named Board")
	}
	wantRight := last.Bounds.X + last.Bounds.W + segmentedPadding
	gotRight := track.Bounds.X + track.Bounds.W
	if diff := gotRight - wantRight; diff > 0.5 || diff < -0.5 {
		t.Errorf("track right edge = %v, want the last segment's plus the padding %v", gotRight, wantRight)
	}
	if track.Bounds.W >= 320 {
		t.Errorf("track width = %v, want it narrower than the 320-wide column", track.Bounds.W)
	}

	tt = build(true)
	track, ok = tt.AccessByRole(ui.RoleRadioGroup, "")
	if !ok {
		t.Fatal("the control has no radio group role")
	}
	if track.Bounds.W != 320 {
		t.Errorf("FillEqually track width = %v, want the parent's 320", track.Bounds.W)
	}
}

// Segmented needs the pointer it chooses into; a nil one is a programming
// error, caught before the context is read.
func TestSegmentedNilSelectedPanics(t *testing.T) {
	msg, panicked := recoverMessage(func() {
		Segmented(nil, nil)
	})
	if !panicked {
		t.Fatal("Segmented with a nil selected pointer did not panic")
	}
	if !strings.Contains(msg, "Segmented") || !strings.Contains(msg, "selected") {
		t.Fatalf("panic message = %q, want it to name Segmented and the selected pointer", msg)
	}
}
