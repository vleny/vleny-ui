package vlenyui

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// The popover panel is the kit's raised surface: the six-DIP inset, a narrow
// width range, the large corner and the overlay shadow tier.
func TestPopoverPanelRecipe(t *testing.T) {
	tk := theme.Dark()
	m := popoverMetrics(&tk)
	if m.padding != popoverPadding {
		t.Errorf("padding = %v, want %v", m.padding, popoverPadding)
	}
	if m.minWidth != popoverMinWidth || m.maxWidth != popoverMaxWidth {
		t.Errorf("width bounds = %v..%v, want %v..%v", m.minWidth, m.maxWidth, popoverMinWidth, popoverMaxWidth)
	}
	if m.radius != tk.RadiusLG {
		t.Errorf("radius = %v, want the BorderRadiusLG token %v", m.radius, tk.RadiusLG)
	}
	if m.elevation != theme.ElevationOverlay {
		t.Errorf("elevation = %v, want ElevationOverlay", m.elevation)
	}
}

// The select popup shares the raised surface but follows the trigger's width,
// so it sets no width bounds of its own, pads tighter than the popover, and
// caps its height at the dropdown height.
func TestSelectPopupPanelRecipe(t *testing.T) {
	tk := theme.Dark()
	m := dropdownMetrics(&tk)
	if m.padding != selectPopupPadding {
		t.Errorf("padding = %v, want %v", m.padding, selectPopupPadding)
	}
	if m.minWidth != 0 || m.maxWidth != 0 {
		t.Errorf("width bounds = %v..%v, want the content's", m.minWidth, m.maxWidth)
	}
	if m.maxHeight != selectPopupMaxHeight {
		t.Errorf("max height = %v, want %v", m.maxHeight, selectPopupMaxHeight)
	}
	if m.radius != tk.RadiusLG {
		t.Errorf("radius = %v, want the BorderRadiusLG token %v", m.radius, tk.RadiusLG)
	}
	if m.elevation != theme.ElevationOverlay {
		t.Errorf("elevation = %v, want ElevationOverlay", m.elevation)
	}
}

// A popover needs the flag it opens and closes; a nil one is a programming
// error, caught before the context is read.
func TestPopoverNilOpenPanics(t *testing.T) {
	msg, panicked := recoverMessage(func() {
		Popover(ui.Element{}, nil, PopoverProps{}, nil)
	})
	if !panicked {
		t.Fatal("Popover with a nil open signal did not panic")
	}
	if !strings.Contains(msg, "Popover") || !strings.Contains(msg, "open") {
		t.Fatalf("panic message = %q, want it to name Popover and the open signal", msg)
	}
}

// A press outside a popover dismisses it; SwallowOutside keeps that press
// from reaching the control underneath.
func TestPopoverSwallowOutside(t *testing.T) {
	for _, swallow := range []bool{false, true} {
		open := ui.NewSignal(false)
		clicks := 0
		tr := ui.NewTester(func() {
			ui.Row().Style(s.Padding(80), s.Gap(40), s.Align(s.Start)).Children(func() {
				trigger := SecondaryButton("Open")
				trigger.OnClick(func() { open.Set(true) })
				Popover(trigger, open, PopoverProps{SwallowOutside: swallow}, func() {
					ui.Text("Body")
				})
				SecondaryButton("Other").OnClick(func() { clicks++ })
			})
		}, 500, 300)
		tr.Frame()
		if err := tr.Click("Open"); err != nil {
			t.Fatal(err)
		}
		tr.Frame()
		if !open.Peek() {
			t.Fatal("popover did not open")
		}
		if err := tr.Click("Other"); err != nil {
			t.Fatal(err)
		}
		tr.Frame()
		if open.Peek() {
			t.Fatal("the press outside left the popover open")
		}
		want := 1
		if swallow {
			want = 0
		}
		if clicks != want {
			t.Errorf("SwallowOutside %v: the control under the press got %d clicks, want %d", swallow, clicks, want)
		}
	}
}
