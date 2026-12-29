package vlenyui

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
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

// A touch screen has no hardware keys, so MyGo gives the segment a finger
// focuses its number keyboard: the typed digits set the time. The field is the
// same segmented control a mouse gets, not a separate touch picker.
func TestTimeFieldTouchTypesDigits(t *testing.T) {
	tm := ui.NewSignal(time.Date(2026, 10, 4, 7, 30, 0, 0, time.UTC))
	tt := timeFieldTester(tm, TimeFieldProps{Label: "Alarm"})
	tt.SetRegion(i18n.Region{Locale: "en-GB", FirstWeekday: time.Monday, HourCycle: 24})
	tt.SetPreferences(ui.Preferences{Pointer: ui.PointerCoarse, AnyPointer: ui.PointerCoarse, NoHover: true, NoAnyHover: true, TextScale: 1})
	tt.Frame()

	hours, ok := tt.AccessByRole(ui.RoleStepper, "")
	if !ok {
		t.Fatal("a touch screen drew no hours segment")
	}
	x, y := hours.Bounds.X+hours.Bounds.W/2, hours.Bounds.Y+hours.Bounds.H/2
	tt.FingerDown(ui.Point{X: x, Y: y})
	tt.FingerUp(ui.Point{X: x, Y: y})
	tt.Frame()
	if hours, ok = tt.AccessByRole(ui.RoleStepper, ""); !ok || !hours.Focused {
		t.Fatal("a finger tap did not focus the hours")
	}
	tt.Type("09")
	if got := tm.Get(); got.Hour() != 9 || got.Minute() != 30 {
		t.Errorf("typed 09 on a touch screen = %d:%02d, want 9:30", got.Hour(), got.Minute())
	}
}

// A disabled field is reported disabled and takes no focus from a finger, as
// it takes none from the mouse or the keys.
func TestTimeFieldTouchDisabled(t *testing.T) {
	tm := ui.NewSignal(time.Date(2026, 10, 4, 7, 30, 0, 0, time.UTC))
	tt := timeFieldTester(tm, TimeFieldProps{Label: "Alarm", Disabled: true})
	tt.SetRegion(i18n.Region{Locale: "en-GB", FirstWeekday: time.Monday, HourCycle: 24})
	tt.SetPreferences(ui.Preferences{Pointer: ui.PointerCoarse, AnyPointer: ui.PointerCoarse, NoHover: true, NoAnyHover: true, TextScale: 1})
	tt.Frame()

	info, ok := tt.AccessNamed("Alarm")
	if !ok || !info.Disabled {
		t.Fatal("the disabled field is not reported disabled")
	}
	hours, ok := tt.AccessByRole(ui.RoleStepper, "")
	if !ok {
		t.Fatal("the disabled field drew no hours segment")
	}
	x, y := hours.Bounds.X+hours.Bounds.W/2, hours.Bounds.Y+hours.Bounds.H/2
	tt.FingerDown(ui.Point{X: x, Y: y})
	tt.FingerUp(ui.Point{X: x, Y: y})
	tt.Frame()
	if hours, ok = tt.AccessByRole(ui.RoleStepper, ""); ok && hours.Focused {
		t.Error("a finger tap focused a disabled field")
	}
	tt.Type("09")
	if got := tm.Get(); got.Hour() != 7 {
		t.Errorf("a disabled field typed the hours to %d", got.Hour())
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

// The field's own tones are the kit's package roles: the focused segment
// takes the subtle fill and primary text of the kit's focused popup rows
// rather than the base's accent fill, and the separator takes the tertiary
// text tone.
func TestTimeFieldLookUsesKitRoles(t *testing.T) {
	bg, fg, sep := timeFieldLook()
	if bg != theme.FillSubtle || fg != theme.TextPrimary || sep != theme.TextTertiary {
		t.Errorf("timeFieldLook = %v / %v / %v, want %v / %v / %v",
			bg, fg, sep, theme.FillSubtle, theme.TextPrimary, theme.TextTertiary)
	}
}

// The focused segment shows the kit's quiet fill, not the base's accent fill,
// and keeps it when the regional format or language rebuilds the segments:
// the half-day segment added by a 12-hour region and the period-first layout
// a Chinese locale gives it take the same style.
func TestTimeFieldFocusedSegmentKeepsKitStyle(t *testing.T) {
	cases := []struct {
		name string
		tk   theme.Tokens
	}{
		{"light", theme.Light()},
		{"dark", theme.Dark()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tm := ui.NewSignal(time.Date(2026, 10, 4, 7, 30, 0, 0, time.UTC))
			tt := ui.NewTester(func() {
				theme.Apply(tc.tk)
				TimeField(tm, TimeFieldProps{Label: "Alarm"})
			}, 320, 120)
			tt.SetRegion(i18n.Region{Locale: "en-GB", FirstWeekday: time.Monday, HourCycle: 24})
			tt.Frame()

			// tone reads the pixel just inside a segment's leading edge, clear
			// of the digits, where only the segment's fill paints.
			tone := func(name string) s.Color {
				t.Helper()
				info, ok := tt.AccessNamed(name)
				if !ok {
					t.Fatalf("no segment named %q", name)
				}
				img := tt.Image()
				c := img.RGBAAt(int(info.Bounds.X)+1, int(info.Bounds.Y+info.Bounds.H/2))
				return s.RGB(c.R, c.G, c.B)
			}
			// The rest ground is the input surface over the canvas; a focused
			// segment lays the subtle fill over it.
			ground := tc.tk.SurfaceInput.Over(tc.tk.Canvas)
			wantFocused := tc.tk.FillSubtle.Over(ground)
			wantRest := s.RGB(ground.R, ground.G, ground.B)
			wantFocusedRGB := s.RGB(wantFocused.R, wantFocused.G, wantFocused.B)

			rest := tone("Alarm hours")
			if rest != wantRest {
				t.Fatalf("rest hours = %v, want the input surface %v", rest, wantRest)
			}
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			hours, ok := tt.AccessNamed("Alarm hours")
			if !ok || !hours.Focused {
				t.Fatal("Tab did not focus the hours")
			}
			focused := tone("Alarm hours")
			if focused != wantFocusedRGB {
				t.Errorf("focused hours = %v, want the kit's fill %v over the ground", focused, wantFocusedRGB)
			}
			if got := tone("Alarm minutes"); got != rest {
				t.Errorf("an unfocused segment changed from %v to %v while the hours had the focus", rest, got)
			}

			// A 12-hour region rebuilds the segments: the focused minutes keep
			// the tone and the new half-day segment takes it when Tab reaches it.
			tt.Key(0, ui.KeyRight)
			tt.Frame()
			tt.SetRegion(i18n.Region{Locale: "en-US", FirstWeekday: time.Sunday, HourCycle: 12})
			tt.Frame()
			minutes, ok := tt.AccessNamed("Alarm minutes")
			if !ok || !minutes.Focused {
				t.Fatal("the 12-hour rebuild lost the focused minutes")
			}
			if got := tone("Alarm minutes"); got != focused {
				t.Errorf("focused minutes after the 12-hour rebuild = %v, want the focused fill %v", got, focused)
			}
			tt.Key(0, ui.KeyTab)
			tt.Frame()
			if ampm, ok := tt.AccessNamed("Alarm AM/PM"); !ok || !ampm.Focused {
				t.Fatal("Tab did not focus the half-day segment")
			}
			if got := tone("Alarm AM/PM"); got != focused {
				t.Errorf("focused half-day = %v, want the focused fill %v", got, focused)
			}

			// A period-first locale rebuilds again; whichever segment keeps the
			// focus through the rebuild still wears the kit's fill.
			tt.SetLocale("zh-Hans")
			tt.Frame()
			focusedName := ""
			for _, info := range tt.AccessAll() {
				if info.Role == ui.RoleStepper && info.Focused {
					focusedName = info.Name
				}
			}
			if focusedName == "" {
				t.Fatal("the period-first rebuild left no segment focused")
			}
			if got := tone(focusedName); got != focused {
				t.Errorf("focused %s after the locale rebuild = %v, want the focused fill %v", focusedName, got, focused)
			}
		})
	}
}
