package industrial

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// The banner sorts by severity and then by recency, and leaves the caller's
// slice untouched.
func TestAlarmBannerOrder(t *testing.T) {
	now := time.Now()
	alarms := []Alarm{
		{ID: "w1", Level: AlarmWarning, Title: "Warning older", At: now.Add(-2 * time.Minute)},
		{ID: "c1", Level: AlarmCritical, Title: "Critical", At: now.Add(-3 * time.Minute)},
		{ID: "w2", Level: AlarmWarning, Title: "Warning newer", At: now.Add(-time.Minute)},
	}
	tr := ui.NewTester(func(c *ui.Context) {
		AlarmBanner(c, AlarmBannerProps{Alarms: alarms})
	}, 600, 300)
	tr.Frame()

	critical, ok := tr.Find("Critical")
	if !ok {
		t.Fatal("critical alarm not shown")
	}
	newer, ok := tr.Find("Warning newer")
	if !ok {
		t.Fatal("newer warning not shown")
	}
	older, ok := tr.Find("Warning older")
	if !ok {
		t.Fatal("older warning not shown")
	}
	if critical.Y >= newer.Y {
		t.Error("critical alarm should come before warnings")
	}
	if newer.Y >= older.Y {
		t.Error("newer warning should come before the older one")
	}
	if alarms[0].ID != "w1" {
		t.Error("the caller's slice was reordered")
	}
}

// Acknowledging calls OnAck with the ID; acked alarms disappear.
func TestAlarmBannerAck(t *testing.T) {
	var acked []string
	alarms := []Alarm{{ID: "a1", Level: AlarmCritical, Title: "Overheat"}}
	tr := ui.NewTester(func(c *ui.Context) {
		AlarmBanner(c, AlarmBannerProps{
			Alarms: alarms, AckLabel: "Acknowledge",
			OnAck: func(id string) { acked = append(acked, id) },
		})
	}, 600, 200)
	tr.Frame()
	if err := tr.Click("Acknowledge"); err != nil {
		t.Fatalf("click: %v", err)
	}
	if len(acked) != 1 || acked[0] != "a1" {
		t.Fatalf("acked = %v, want [a1]", acked)
	}

	alarms[0].Acked = true
	tr.Frame()
	if _, ok := tr.Find("Overheat"); ok {
		t.Error("an acked alarm should be hidden")
	}
}

// The row cap reports the hidden count through the caller's MoreLabel.
func TestAlarmBannerOverflow(t *testing.T) {
	now := time.Now()
	alarms := []Alarm{
		{ID: "1", Title: "One", At: now.Add(-3 * time.Second)},
		{ID: "2", Title: "Two", At: now.Add(-2 * time.Second)},
		{ID: "3", Title: "Three", At: now.Add(-time.Second)},
	}
	hidden := -1
	tr := ui.NewTester(func(c *ui.Context) {
		AlarmBanner(c, AlarmBannerProps{
			Alarms: alarms, Max: 2,
			MoreLabel: func(n int) string {
				hidden = n
				return "more"
			},
		})
	}, 600, 300)
	tr.Frame()
	if hidden != 1 {
		t.Errorf("hidden = %d, want 1", hidden)
	}
	if _, ok := tr.Find("more"); !ok {
		t.Error("the overflow row is missing")
	}
	if _, ok := tr.Find("One"); ok {
		t.Error("the oldest alarm should be capped")
	}
}

// An empty list draws nothing and keeps its height at zero.
func TestAlarmBannerEmpty(t *testing.T) {
	tr := ui.NewTester(func(c *ui.Context) {
		AlarmBanner(c, AlarmBannerProps{})
	}, 600, 200)
	tr.Frame()
	if texts := tr.Texts(); len(texts) != 0 {
		t.Errorf("texts = %q, want none", texts)
	}
}
