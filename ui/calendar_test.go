package vlenyui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// Clicking a day writes it back, keeping the time of day.
func TestCalendarChoosesDay(t *testing.T) {
	date := ui.NewSignal(time.Date(2026, time.January, 5, 9, 30, 0, 0, time.UTC))
	tr := ui.NewTester(func() {
		Calendar(date, CalendarProps{})
	}, 400, 400)
	if err := tr.Click("15"); err != nil {
		t.Fatalf("click 15: %v", err)
	}
	if got := date.Get(); got.Day() != 15 {
		t.Fatalf("day %d after the click, want 15", got.Day())
	}
	if got := date.Get(); got.Hour() != 9 || got.Minute() != 30 {
		t.Fatalf("time became %v, want 09:30 kept", got)
	}
}

// Label names the surrounding group; the month table keeps its own name.
func TestCalendarLabelNamesGroup(t *testing.T) {
	date := ui.NewSignal(time.Date(2026, time.January, 5, 0, 0, 0, 0, time.UTC))
	tr := ui.NewTester(func() {
		Calendar(date, CalendarProps{Label: "Due date"})
	}, 400, 400)
	if _, ok := tr.AccessByRole(ui.RoleGroup, "Due date"); !ok {
		t.Fatal("no group named Due date")
	}
	if _, ok := tr.AccessByRole(ui.RoleTable, ""); !ok {
		t.Fatal("the month table lost its own name")
	}
}

// A nil date pointer is a programming error.
func TestCalendarNilPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("a nil date did not panic")
		}
	}()
	tr := ui.NewTester(func() {
		Calendar(nil, CalendarProps{})
	}, 400, 400)
	tr.Frame()
}
