package vlenyui

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// The popover panel is the kit's raised surface: the six-DIP inset, a narrow
// width range, the large corner and the overlay shadow tier.
func TestPopoverPanelRecipe(t *testing.T) {
	tk := theme.Dark()
	m := popoverMetrics(&tk)
	if m.padding != PopoverPadding {
		t.Errorf("padding = %v, want %v", m.padding, PopoverPadding)
	}
	if m.minWidth != PopoverMinWidth || m.maxWidth != PopoverMaxWidth {
		t.Errorf("width bounds = %v..%v, want %v..%v", m.minWidth, m.maxWidth, PopoverMinWidth, PopoverMaxWidth)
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
	if m.padding != SelectPopupPadding {
		t.Errorf("padding = %v, want %v", m.padding, SelectPopupPadding)
	}
	if m.minWidth != 0 || m.maxWidth != 0 {
		t.Errorf("width bounds = %v..%v, want the content's", m.minWidth, m.maxWidth)
	}
	if m.maxHeight != SelectPopupMaxHeight {
		t.Errorf("max height = %v, want %v", m.maxHeight, SelectPopupMaxHeight)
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
		Popover(nil, ui.Element{}, nil, PopoverProps{}, nil)
	})
	if !panicked {
		t.Fatal("Popover with a nil open pointer did not panic")
	}
	if !strings.Contains(msg, "Popover") || !strings.Contains(msg, "open") {
		t.Fatalf("panic message = %q, want it to name Popover and the open pointer", msg)
	}
}
