package vlenyui

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// dateFieldTester shows one labeled date field, tall enough for its calendar.
func dateFieldTester(date *ui.Signal[time.Time], p DateFieldProps) *ui.Tester {
	return ui.NewTester(func() {
		DateField(date, p)
	}, 400, 480)
}

// Space opens the calendar from the keyboard, the arrows move the day under
// the keys and Enter chooses it, keeping the time of day.
func TestDateFieldSpaceOpensAndEnterChooses(t *testing.T) {
	date := ui.NewSignal(time.Date(2026, 10, 3, 9, 30, 0, 0, time.UTC))
	tt := dateFieldTester(date, DateFieldProps{Label: "Due"})
	tt.SetRegion(i18n.Region{Locale: "en-US", FirstWeekday: time.Sunday, HourCycle: 12})
	tt.Frame()

	info, ok := tt.AccessByRole(ui.RolePopUpButton, "Due")
	if !ok {
		t.Fatal("the date field is not named Due")
	}
	if info.Disabled {
		t.Error("a date field with the zero props is disabled")
	}

	tt.Key(0, ui.KeyTab)
	if info, ok := tt.AccessByRole(ui.RolePopUpButton, "Due"); !ok || !info.Focused {
		t.Fatal("Tab did not focus the date field")
	}
	tt.Key(0, ui.KeySpace)
	if _, ok := tt.AccessByRole(ui.RoleTable, ""); !ok {
		t.Fatal("Space did not open the calendar")
	}

	// The cursor starts on the field's date: Right to the 4th, Down a week.
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	want := time.Date(2026, 10, 11, 9, 30, 0, 0, time.UTC)
	if got := date.Get(); !got.Equal(want) {
		t.Errorf("Right, Down and Enter chose %s, want %s", got, want)
	}
	if _, ok := tt.AccessByRole(ui.RoleTable, ""); ok {
		t.Error("Enter left the calendar open")
	}
}

// Enter opens the calendar too, and Escape closes it without choosing.
func TestDateFieldEnterOpensAndEscapeCloses(t *testing.T) {
	date := ui.NewSignal(time.Date(2026, 10, 3, 0, 0, 0, 0, time.UTC))
	tt := dateFieldTester(date, DateFieldProps{Label: "Due"})
	tt.SetRegion(i18n.Region{Locale: "en-US", FirstWeekday: time.Sunday, HourCycle: 12})
	tt.Frame()

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if _, ok := tt.AccessByRole(ui.RoleTable, ""); !ok {
		t.Fatal("Enter did not open the calendar")
	}
	tt.Key(0, ui.KeyEscape)
	if _, ok := tt.AccessByRole(ui.RoleTable, ""); ok {
		t.Error("Escape left the calendar open")
	}
	want := time.Date(2026, 10, 3, 0, 0, 0, 0, time.UTC)
	if got := date.Get(); !got.Equal(want) {
		t.Errorf("Escape changed the date to %s", got)
	}
}

// A disabled date field is reported disabled, takes no focus and opens no
// calendar.
func TestDateFieldDisabled(t *testing.T) {
	date := ui.NewSignal(time.Date(2026, 10, 3, 9, 30, 0, 0, time.UTC))
	tt := dateFieldTester(date, DateFieldProps{Label: "Due", Disabled: true})
	tt.Frame()

	info, ok := tt.AccessByRole(ui.RolePopUpButton, "Due")
	if !ok {
		t.Fatal("the date field is not named Due")
	}
	if !info.Disabled {
		t.Fatal("the date field of a disabled props is not disabled")
	}
	tt.Key(0, ui.KeyTab)
	if info, ok := tt.AccessByRole(ui.RolePopUpButton, "Due"); ok && info.Focused {
		t.Error("a disabled date field took the focus")
	}
	tt.Key(0, ui.KeySpace)
	if _, ok := tt.AccessByRole(ui.RoleTable, ""); ok {
		t.Error("a disabled date field opened its calendar")
	}
	want := time.Date(2026, 10, 3, 9, 30, 0, 0, time.UTC)
	if got := date.Get(); !got.Equal(want) {
		t.Errorf("a disabled date field changed the date to %s", got)
	}
}

// The field is a trigger: the pointer over it is a hand, as over Select.
func TestDateFieldPointerIsHand(t *testing.T) {
	date := ui.NewSignal(time.Date(2026, 10, 3, 9, 30, 0, 0, time.UTC))
	var box ui.Rect
	tt := ui.NewTester(func() {
		box = DateField(date, DateFieldProps{Label: "Due"}).Bounds()
	}, 400, 480)
	tt.Frame()

	tt.MoveTo(ui.Point{X: box.X + box.W/2, Y: box.Y + box.H/2})
	if got := tt.Cursor(); got != s.CursorPointer {
		t.Errorf("cursor over the date field = %v, want the hand", got)
	}
}

// DateField needs the date it edits; a nil one is a programming error.
func TestDateFieldNilDatePanics(t *testing.T) {
	msg, panicked := recoverMessage(func() {
		DateField(nil, DateFieldProps{})
	})
	if !panicked {
		t.Fatal("DateField with a nil date pointer did not panic")
	}
	if !strings.Contains(msg, "DateField") || !strings.Contains(msg, "date") {
		t.Fatalf("panic message = %q, want it to name DateField and the date pointer", msg)
	}
}
