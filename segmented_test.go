package uikit

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// segmentedControl shows one control for the behavior tests below.
func segmentedControl(selected *int) *ui.Tester {
	return ui.NewTester(func(c *ui.Context) {
		Segmented(c, selected, []string{"List", "Grid", "Board"})
	}, 320, 240)
}

// A click writes the segment's index back into the pointer; assistive
// technology sees a radio group whose segments are radio buttons, the chosen
// one checked.
func TestSegmentedClickChooses(t *testing.T) {
	selected := 0
	tt := segmentedControl(&selected)

	if _, ok := tt.AccessByRole(ui.RoleRadioGroup, ""); !ok {
		t.Fatal("the control has no radio group role")
	}
	if err := tt.Click("Grid"); err != nil {
		t.Fatal(err)
	}
	if selected != 1 {
		t.Errorf("selected = %d after clicking Grid, want 1", selected)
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
	selected := 0
	tt := segmentedControl(&selected)

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	if selected != 1 {
		t.Errorf("Right chose %d, want 1", selected)
	}
	tt.Key(0, ui.KeyLeft)
	if selected != 0 {
		t.Errorf("Left chose %d, want 0", selected)
	}
}

// The track stays within the 32 inline height, and each segment's fill sits
// inside the track's padding at one shared height.
func TestSegmentedHeight(t *testing.T) {
	selected := 0
	tt := segmentedControl(&selected)

	track, ok := tt.AccessByRole(ui.RoleRadioGroup, "")
	if !ok {
		t.Fatal("the control has no radio group role")
	}
	if track.Bounds.H <= 0 || track.Bounds.H > 32 {
		t.Errorf("track height = %v, want a positive height within the 32 inline height", track.Bounds.H)
	}
	var segmentHeight float32
	for _, name := range []string{"List", "Grid", "Board"} {
		seg, ok := tt.AccessByRole(ui.RoleRadio, name)
		if !ok {
			t.Fatalf("no segment named %s", name)
		}
		if seg.Bounds.H <= 0 || seg.Bounds.H >= track.Bounds.H {
			t.Fatalf("segment %s height = %v, want a positive height below the track's %v",
				name, seg.Bounds.H, track.Bounds.H)
		}
		if segmentHeight == 0 {
			segmentHeight = seg.Bounds.H
		} else if seg.Bounds.H != segmentHeight {
			t.Errorf("segment %s height = %v, want the shared %v", name, seg.Bounds.H, segmentHeight)
		}
	}
}

// Segmented needs the pointer it chooses into; a nil one is a programming
// error, caught before the context is read.
func TestSegmentedNilSelectedPanics(t *testing.T) {
	msg, panicked := recoverMessage(func() {
		Segmented(nil, nil, nil)
	})
	if !panicked {
		t.Fatal("Segmented with a nil selected pointer did not panic")
	}
	if !strings.Contains(msg, "Segmented") || !strings.Contains(msg, "selected") {
		t.Fatalf("panic message = %q, want it to name Segmented and the selected pointer", msg)
	}
}
