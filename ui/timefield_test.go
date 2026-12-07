package vlenyui

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

// timeFieldTester shows one labeled time field wide enough for its segments.
func timeFieldTester(tm *ui.Signal[time.Time], p TimeFieldProps) *ui.Tester {
	return ui.NewTester(func() {
		TimeField(tm, p)
	}, 320, 120)
}

// Tab focuses the hours, and Up and Down step them round the clock, keeping
// the date and the minutes.
func TestTimeFieldStepsFocusedHours(t *testing.T) {
	tm := ui.NewSignal(time.Date(2026, 10, 4, 7, 30, 0, 0, time.UTC))
	tt := timeFieldTester(tm, TimeFieldProps{Label: "Alarm"})
	tt.SetRegion(i18n.Region{Locale: "en-GB", FirstWeekday: time.Monday, HourCycle: 24})
	tt.Frame()

	if _, ok := tt.AccessNamed("Alarm"); !ok {
		t.Fatal("the time field is not named Alarm")
	}
	tt.Key(0, ui.KeyTab)
	hours, ok := tt.AccessByRole(ui.RoleStepper, "")
	if !ok || !hours.Focused {
		t.Fatal("Tab did not focus the hours")
	}
	if hours.Now != 7 || hours.Max != 23 {
		t.Errorf("hours = %+v, want 7 of 0..23", hours)
	}
	tt.Key(0, ui.KeyUp)
	if got := tm.Get(); got.Hour() != 8 {
		t.Errorf("Up = %d, want 8", got.Hour())
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown)
	if got := tm.Get(); got.Hour() != 6 {
		t.Errorf("Down twice = %d, want 6", got.Hour())
	}
	if got := tm.Get(); got.Minute() != 30 {
		t.Errorf("the minutes changed to %d, want 30", got.Minute())
	}
	if y, m, d := tm.Get().Date(); y != 2026 || m != 10 || d != 4 {
		t.Errorf("the date changed to %d-%d-%d", y, m, d)
	}
}

// A click anywhere in the field's box focuses its first segment, even on the
// padding where no segment sits; a click on a later segment still focuses that
// one.
func TestTimeFieldClickAnywhereFocusesFirstSegment(t *testing.T) {
	tm := ui.NewSignal(time.Date(2026, 10, 4, 7, 30, 0, 0, time.UTC))
	var box ui.Rect
	tt := ui.NewTester(func() {
		box = TimeField(tm, TimeFieldProps{Label: "Alarm"}).Bounds()
	}, 320, 120)
	tt.SetRegion(i18n.Region{Locale: "en-GB", FirstWeekday: time.Monday, HourCycle: 24})
	tt.Frame()

	// The field's left padding: inside its box, left of the hours segment.
	tt.ClickAt(ui.Point{X: box.X + 2, Y: box.Y + box.H/2})
	tt.Frame()
	hours, ok := tt.AccessByRole(ui.RoleStepper, "")
	if !ok || !hours.Focused {
		t.Fatal("a click on the field's padding did not focus the hours")
	}
	if hours.Now != 7 {
		t.Errorf("focused hours = %+v, want 7", hours)
	}
	tt.Key(0, ui.KeyUp)
	if got := tm.Get(); got.Hour() != 8 {
		t.Errorf("Up on the focused hours = %d, want 8", got.Hour())
	}

	minutes, ok := tt.AccessNamed("Alarm minutes")
	if !ok {
		t.Fatal("the minutes segment is not named Alarm minutes")
	}
	tt.ClickAt(ui.Point{X: minutes.Bounds.X + minutes.Bounds.W/2, Y: minutes.Bounds.Y + minutes.Bounds.H/2})
	tt.Frame()
	if minutes, ok = tt.AccessNamed("Alarm minutes"); !ok || !minutes.Focused {
		t.Error("a click on the minutes segment did not focus the minutes")
	}
	if got := tm.Get(); got.Hour() != 8 || got.Minute() != 30 {
		t.Errorf("a plain click changed the time to %d:%02d", got.Hour(), got.Minute())
	}

	// The gutter between the hours and the minutes, where the separator sits.
	gapX := (minutes.Bounds.X + hours.Bounds.X + hours.Bounds.W) / 2
	tt.ClickAt(ui.Point{X: gapX, Y: minutes.Bounds.Y + minutes.Bounds.H/2})
	tt.Frame()
	if hours, ok = tt.AccessByRole(ui.RoleStepper, ""); !ok || !hours.Focused {
		t.Error("a click between the segments did not focus the first segment")
	}
}

// A disabled time field is reported disabled, takes no focus, ignores a click
// on its box and the stepping keys.
func TestTimeFieldDisabled(t *testing.T) {
	tm := ui.NewSignal(time.Date(2026, 10, 4, 7, 30, 0, 0, time.UTC))
	var box ui.Rect
	tt := ui.NewTester(func() {
		box = TimeField(tm, TimeFieldProps{Label: "Alarm", Disabled: true}).Bounds()
	}, 320, 120)
	tt.SetRegion(i18n.Region{Locale: "en-GB", FirstWeekday: time.Monday, HourCycle: 24})
	tt.Frame()

	info, ok := tt.AccessNamed("Alarm")
	if !ok {
		t.Fatal("the time field is not named Alarm")
	}
	if !info.Disabled {
		t.Fatal("the time field of a disabled props is not disabled")
	}
	tt.ClickAt(ui.Point{X: box.X + 2, Y: box.Y + box.H/2})
	tt.Frame()
	if hours, ok := tt.AccessByRole(ui.RoleStepper, ""); ok && hours.Focused {
		t.Error("a click on a disabled time field took the focus")
	}
	tt.Key(0, ui.KeyTab)
	if hours, ok := tt.AccessByRole(ui.RoleStepper, ""); ok && hours.Focused {
		t.Error("a disabled time field took the focus")
	}
	tt.Key(0, ui.KeyUp)
	if got := tm.Get(); got.Hour() != 7 {
		t.Errorf("a disabled time field stepped the hours to %d", got.Hour())
	}
}

// A touch-first screen gets a trigger showing the time instead of the
// segments, because the base's segments take no text and so raise no on-screen
// keyboard; the trigger opens MyGo's wheel picker, whose spin writes the time.
func TestTimeFieldTouchOpensWheelPicker(t *testing.T) {
	tm := ui.NewSignal(time.Date(2026, 10, 4, 7, 30, 0, 0, time.UTC))
	tt := ui.NewTester(func() {
		TimeField(tm, TimeFieldProps{Label: "Alarm"})
	}, 320, 280)
	tt.SetRegion(i18n.Region{Locale: "en-GB", FirstWeekday: time.Monday, HourCycle: 24})
	tt.SetPreferences(ui.Preferences{Pointer: ui.PointerCoarse, AnyPointer: ui.PointerCoarse, NoHover: true, NoAnyHover: true, TextScale: 1})
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleStepper, ""); ok {
		t.Fatal("the touch field drew the segmented base")
	}
	trig, ok := tt.AccessByRole(ui.RoleButton, "Alarm")
	if !ok {
		t.Fatal("the touch field has no trigger named Alarm")
	}
	if trig.Value != "07:30" {
		t.Errorf("the trigger shows %q, want 07:30", trig.Value)
	}
	tt.ClickAt(ui.Point{X: trig.Bounds.X + trig.Bounds.W/2, Y: trig.Bounds.Y + trig.Bounds.H/2})
	tt.Frame()
	if trig, ok = tt.AccessByRole(ui.RoleButton, "Alarm"); !ok || !trig.Expanded {
		t.Fatal("a click did not open the wheel picker")
	}

	hours, ok := tt.AccessByRole(ui.RoleSlider, "")
	if !ok {
		t.Fatal("the picker shows no hours wheel")
	}
	x, y := hours.Bounds.X+hours.Bounds.W/2, hours.Bounds.Y+hours.Bounds.H/2
	tt.FingerDown(ui.Point{X: x, Y: y})
	tt.Advance(16 * time.Millisecond)
	for yy := y - 10; yy >= y-80; yy -= 10 {
		tt.FingerMove(ui.Point{X: x, Y: yy})
		tt.Frame()
		tt.Advance(16 * time.Millisecond)
	}
	tt.Advance(200 * time.Millisecond)
	tt.FingerUp(ui.Point{X: x, Y: y - 80})
	tt.Advance(2 * time.Second)
	if got := tm.Get(); got.Hour() != 9 {
		t.Errorf("spinning the hours wheel two rows set the hour to %d, want 9", got.Hour())
	}
	if got := tm.Get(); got.Minute() != 30 {
		t.Errorf("the minutes changed to %d, want 30", got.Minute())
	}
}

// A disabled touch field is reported disabled, opens nothing and takes no
// focus, as the segmented field does.
func TestTimeFieldTouchDisabled(t *testing.T) {
	tm := ui.NewSignal(time.Date(2026, 10, 4, 7, 30, 0, 0, time.UTC))
	tt := ui.NewTester(func() {
		TimeField(tm, TimeFieldProps{Label: "Alarm", Disabled: true})
	}, 320, 280)
	tt.SetRegion(i18n.Region{Locale: "en-GB", FirstWeekday: time.Monday, HourCycle: 24})
	tt.SetPreferences(ui.Preferences{Pointer: ui.PointerCoarse, AnyPointer: ui.PointerCoarse, NoHover: true, NoAnyHover: true, TextScale: 1})
	tt.Frame()

	trig, ok := tt.AccessNamed("Alarm")
	if !ok || !trig.Disabled {
		t.Fatal("the disabled touch field is not reported disabled")
	}
	tt.ClickAt(ui.Point{X: trig.Bounds.X + trig.Bounds.W/2, Y: trig.Bounds.Y + trig.Bounds.H/2})
	tt.Frame()
	if trig, ok = tt.AccessNamed("Alarm"); ok && trig.Expanded {
		t.Error("a disabled touch field opened its picker")
	}
	if _, ok := tt.AccessByRole(ui.RoleSlider, ""); ok {
		t.Error("a disabled touch field drew the picker")
	}
}

// TimeField needs the time it edits; a nil one is a programming error.
func TestTimeFieldNilTimePanics(t *testing.T) {
	msg, panicked := recoverMessage(func() {
		TimeField(nil, TimeFieldProps{})
	})
	if !panicked {
		t.Fatal("TimeField with a nil time pointer did not panic")
	}
	if !strings.Contains(msg, "TimeField") || !strings.Contains(msg, "time") {
		t.Fatalf("panic message = %q, want it to name TimeField and the time pointer", msg)
	}
}
