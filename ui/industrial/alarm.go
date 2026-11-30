package industrial

import (
	"sort"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
	vui "github.com/vleny/vleny-ui/ui"
)

// AlarmLevel is how urgent an alarm is. The zero value is informational.
type AlarmLevel int

const (
	AlarmInfo AlarmLevel = iota
	AlarmWarning
	AlarmCritical
)

// MessageKind maps the level to the shared message surface's tone, so alarm
// colors match the rest of the library.
func (l AlarmLevel) MessageKind() vui.MessageKind {
	switch l {
	case AlarmCritical:
		return vui.MessageError
	case AlarmWarning:
		return vui.MessageWarning
	}
	return vui.MessageInfo
}

// Alarm is one active condition. ID identifies it to OnAck and must be unique
// among the alarms shown.
type Alarm struct {
	ID     string
	Level  AlarmLevel
	Title  string
	Detail string
	At     time.Time
	Acked  bool
}

// AlarmBannerProps is the list and the copy around it. Every visible string
// comes from the caller.
type AlarmBannerProps struct {
	// Alarms is the full active list; acked entries are skipped. The banner
	// copies and sorts what it shows, so the caller's slice stays untouched.
	Alarms []Alarm
	// Max caps the rows drawn. Zero draws 3; a negative value draws all.
	Max int
	// AckLabel is the acknowledge button's text. Empty hides the button.
	AckLabel string
	// OnAck receives the ID of the acknowledged alarm. Nil hides the button
	// even when AckLabel is set.
	OnAck func(id string)
	// MoreLabel writes the row after the capped alarms, given the hidden
	// count. Nil draws no row; the caller decides how to say it.
	MoreLabel func(hidden int) string
	// FormatTime writes an alarm's time beside its title. Nil hides the time.
	FormatTime func(time.Time) string
}

// AlarmBanner draws active alarms as stacked message bars, most severe first
// and newest first within a level. Each unacked row can carry an acknowledge
// button. Overflow beyond Max is reported through MoreLabel rather than
// silently dropped.
//
// The banner owns no alarm state: acknowledging calls OnAck, and the caller
// marks the alarm. With no active alarms the banner draws an empty column.
func AlarmBanner(c *ui.Context, p AlarmBannerProps) ui.Element {
	active := make([]Alarm, 0, len(p.Alarms))
	for _, a := range p.Alarms {
		if !a.Acked {
			active = append(active, a)
		}
	}
	sort.SliceStable(active, func(i, j int) bool {
		if active[i].Level != active[j].Level {
			return active[i].Level > active[j].Level
		}
		return active[i].At.After(active[j].At)
	})

	limit := p.Max
	if limit == 0 {
		limit = 3
	}
	hidden := 0
	if limit > 0 && len(active) > limit {
		hidden = len(active) - limit
		active = active[:limit]
	}

	return ui.Column(c).FillWidth().Gap(vui.AlarmBannerGap).Children(func() {
		for _, a := range active {
			alarmRow(c, a, p)
		}
		if hidden > 0 && p.MoreLabel != nil {
			if text := p.MoreLabel(hidden); text != "" {
				tk := theme.Of(c)
				ui.Text(c, text).FontSize(uiSizeMeta).FixedLineHeight(uiLineMeta).
					TextColor(tk.TextSecondary).SingleLine()
			}
		}
	})
}

// alarmRow draws one alarm through MessageBar so its tone and icon match the
// library's other messages.
func alarmRow(c *ui.Context, a Alarm, p AlarmBannerProps) {
	tk := theme.Of(c)
	vui.MessageBar(c, vui.MessageBarProps{
		Kind: a.Level.MessageKind(), Radius: tk.RadiusSM, PadX: 12, PadY: 8, Center: true,
	}, func(fg ui.Color) {
		ui.Row(c).Grow(1).Gap(12).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, a.Title).FontSize(uiSizeBody).
						FixedLineHeight(uiLineBody).FontWeight(uiWeightSemibold).
						TextColor(fg).SingleLine()
					if p.FormatTime != nil && !a.At.IsZero() {
						ui.Text(c, p.FormatTime(a.At)).FontSize(uiSizeMeta).
							FixedLineHeight(uiLineMeta).TextColor(tk.TextSecondary).
							SingleLine()
					}
				})
				if a.Detail != "" {
					ui.Text(c, a.Detail).FontSize(uiSizeMeta).
						FixedLineHeight(uiLineMeta).TextColor(tk.TextSecondary).
						MaxLines(2)
				}
			})
			if p.AckLabel != "" && p.OnAck != nil {
				if vui.Button(c, p.AckLabel, vui.ButtonProps{Size: vui.Small}).Clicked() {
					p.OnAck(a.ID)
				}
			}
		})
	})
}
