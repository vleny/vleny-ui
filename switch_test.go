package uikit

import (
	"testing"

	"github.com/vleny/vleny-ui/theme"
)

func TestSwitchColors(t *testing.T) {
	tk := theme.Dark()
	track, knob := switchColors(&tk, true)
	if track != tk.Primary {
		t.Errorf("on track = %v, want %v", track, tk.Primary)
	}
	if knob != tk.PrimaryForeground {
		t.Errorf("on knob = %v, want %v", knob, tk.PrimaryForeground)
	}
	track, knob = switchColors(&tk, false)
	if track != tk.BgSpotlight {
		t.Errorf("off track = %v, want %v", track, tk.BgSpotlight)
	}
	if knob != tk.TextSecondary {
		t.Errorf("off knob = %v, want %v", knob, tk.TextSecondary)
	}
}

// switchKnobX carries the knob from the end opposite the state to the state's
// end, mirrored right to left, and never lets it leave the track.
func TestSwitchKnobX(t *testing.T) {
	const width, knob = float32(SwitchWidth), float32(SwitchKnobSize)
	const start, end = float32(2), float32(18)
	cases := []struct {
		name     string
		on       bool
		progress float32
		rtl      bool
		want     float32
	}{
		{"ltr start", true, 0, false, start},
		{"ltr middle", true, 0.5, false, (start + end) / 2},
		{"ltr end", true, 1, false, end},
		{"rtl start", true, 0, true, end},
		{"rtl middle", true, 0.5, true, (start + end) / 2},
		{"rtl end", true, 1, true, start},
		{"off start", false, 0, false, end},
		{"off end", false, 1, false, start},
	}
	for _, tc := range cases {
		if got := switchKnobX(width, knob, tc.on, tc.progress, tc.rtl); got != tc.want {
			t.Errorf("%s: x = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestSwitchKnobStaysInsideTheTrack(t *testing.T) {
	const width, knob = float32(SwitchWidth), float32(SwitchKnobSize)
	const inset = float32(2)
	for _, rtl := range []bool{false, true} {
		for _, on := range []bool{false, true} {
			for _, progress := range []float32{-1, 0, 0.25, 0.5, 0.75, 1, 2} {
				x := switchKnobX(width, knob, on, progress, rtl)
				if x < inset || x+knob > width-inset {
					t.Errorf("on=%v rtl=%v progress=%v: x=%v leaves [%v, %v]",
						on, rtl, progress, x, inset, width-inset-knob)
				}
			}
		}
	}
}
