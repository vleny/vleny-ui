package industrial

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/ui/bind"
)

// A nil or read-only binding draws a disabled slider instead of panicking.
func TestKnobReadOnly(t *testing.T) {
	cases := []struct {
		name string
		prop KnobProps
	}{
		{name: "nil binding", prop: KnobProps{Title: "Setpoint"}},
		{
			name: "read-only tag",
			prop: KnobProps{Title: "Setpoint", Bind: &bind.Tag[float64]{}},
		},
		{
			name: "disabled",
			prop: KnobProps{Title: "Setpoint", Bind: bind.Local(1.0), Disabled: true},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tr := ui.NewTester(func(c *ui.Context) {
				Knob(c, tc.prop)
			}, 200, 200)
			tr.Frame()
			info, ok := tr.AccessByRole(ui.RoleSlider, "Setpoint")
			if !ok {
				t.Fatal("no slider")
			}
			if !info.Disabled {
				t.Error("knob should be disabled")
			}
		})
	}
}

// A writable binding gives the slider the caller's range, value and step.
func TestKnobAccessibleRange(t *testing.T) {
	tag := bind.Local(20.0)
	tr := ui.NewTester(func(c *ui.Context) {
		Knob(c, KnobProps{
			Bind: tag, Min: 0, Max: 100, Step: 5,
			Title: "Setpoint", Unit: "bar",
		})
	}, 200, 200)
	tr.Frame()
	info, ok := tr.AccessByRole(ui.RoleSlider, "Setpoint")
	if !ok {
		t.Fatal("no slider")
	}
	if info.Disabled {
		t.Error("knob should be enabled")
	}
	if info.Min != 0 || info.Max != 100 || info.Now != 20 || info.Step != 5 {
		t.Errorf("range = %v..%v now %v step %v, want 0..100 now 20 step 5",
			info.Min, info.Max, info.Now, info.Step)
	}
}

// Arrow keys step the draft and write it once, so the tag sees the new value.
func TestKnobKeyboardWrites(t *testing.T) {
	tag := bind.Local(20.0)
	tr := ui.NewTester(func(c *ui.Context) {
		Knob(c, KnobProps{Bind: tag, Min: 0, Max: 100, Step: 5, Title: "Setpoint"})
	}, 200, 200)
	tr.Frame()
	info, ok := tr.AccessByRole(ui.RoleSlider, "Setpoint")
	if !ok {
		t.Fatal("no slider")
	}
	tr.ClickAt(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
	tr.Key(0, ui.KeyRight)
	tr.Frame()
	if got := tag.Snapshot().Value; got != 25 {
		t.Errorf("after Right: tag = %v, want 25", got)
	}
	tr.Key(0, ui.KeyHome)
	tr.Frame()
	if got := tag.Snapshot().Value; got != 0 {
		t.Errorf("after Home: tag = %v, want 0", got)
	}
	tr.Key(0, ui.KeyEnd)
	tr.Frame()
	if got := tag.Snapshot().Value; got != 100 {
		t.Errorf("after End: tag = %v, want 100", got)
	}
}

// Dragging up raises the draft and releases one write, quantized to Step.
func TestKnobDragWrites(t *testing.T) {
	tag := bind.Local(20.0)
	tr := ui.NewTester(func(c *ui.Context) {
		Knob(c, KnobProps{Bind: tag, Min: 0, Max: 100, Step: 5, Title: "Setpoint", Size: 72})
	}, 200, 200)
	tr.Frame()
	info, ok := tr.AccessByRole(ui.RoleSlider, "Setpoint")
	if !ok {
		t.Fatal("no slider")
	}
	cx := info.Bounds.X + info.Bounds.W/2
	cy := info.Bounds.Y + info.Bounds.H/2
	tr.Press(cx, cy)
	tr.Move(cx, cy-30)
	tr.Frame()
	tr.Release(cx, cy-30)
	tr.Frame()
	if got := tag.Snapshot().Value; got <= 20 || got > 100 {
		t.Errorf("after drag: tag = %v, want a value above 20 and within range", got)
	}
	if got := tag.Snapshot().Value; got != 60 {
		t.Errorf("after drag: tag = %v, want quantized 60", got)
	}
}

// The first frame places the needle at the reading instead of animating in
// from the low end, so the accessible value is right before any Advance.
func TestKnobDraftHoldsUntilReadback(t *testing.T) {
	// A tag whose Send records the write without publishing a readback.
	var sent []float64
	tag := &bind.Tag[float64]{Send: func(v float64) error {
		sent = append(sent, v)
		return nil
	}}
	tag.PublishValue(10)
	tr := ui.NewTester(func(c *ui.Context) {
		Knob(c, KnobProps{Bind: tag, Min: 0, Max: 100, Step: 10, Title: "Setpoint"})
	}, 200, 200)
	tr.Frame()
	info, _ := tr.AccessByRole(ui.RoleSlider, "Setpoint")
	tr.ClickAt(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
	tr.Key(0, ui.KeyUp)
	tr.Frame()
	if len(sent) != 1 || sent[0] != 20 {
		t.Fatalf("writes = %v, want [20]", sent)
	}
	info, _ = tr.AccessByRole(ui.RoleSlider, "Setpoint")
	if info.Now != 20 {
		t.Errorf("Now = %v, want the draft 20 while the readback is pending", info.Now)
	}
	tag.PublishValue(20)
	tr.Frame()
	info, _ = tr.AccessByRole(ui.RoleSlider, "Setpoint")
	if info.Now != 20 {
		t.Errorf("Now = %v, want 20 after readback", info.Now)
	}
}
