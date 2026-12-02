package vlenyui

import (
	"testing"

	"github.com/vleny/vleny-ui/theme"
)

// The track is the mix of the off and on colors at the knob's position, so the
// fill and the travel settle together; the knob keeps the on or off ink at
// every pointer state, so the ends still read apart.
func TestSwitchFaceAt(t *testing.T) {
	tk := theme.Dark()

	track, knob := switchFaceAt(&tk, true, 1, 0)
	if track != tk.Accent {
		t.Errorf("on track = %v, want %v", track, tk.Accent)
	}
	if knob != tk.AccentForeground {
		t.Errorf("on knob = %v, want %v", knob, tk.AccentForeground)
	}

	track, knob = switchFaceAt(&tk, false, 0, 0)
	if track != tk.SurfaceOverlay {
		t.Errorf("off track = %v, want %v", track, tk.SurfaceOverlay)
	}
	if knob != tk.TextSecondary {
		t.Errorf("off knob = %v, want %v", knob, tk.TextSecondary)
	}

	want := theme.Mix(tk.SurfaceOverlay, tk.Accent, 0.5)
	if track, _ := switchFaceAt(&tk, true, 0.5, 0); track != want {
		t.Errorf("midway track = %v, want %v", track, want)
	}
	if track, _ := switchFaceAt(&tk, false, 0.5, 0); track != want {
		t.Errorf("midway track while off = %v, want %v", track, want)
	}

	for _, state := range []float32{0, 1, 2} {
		if _, k := switchFaceAt(&tk, true, 1, state); k != tk.AccentForeground {
			t.Errorf("state %v: on knob = %v, want %v", state, k, tk.AccentForeground)
		}
		if _, k := switchFaceAt(&tk, false, 0, state); k != tk.TextSecondary {
			t.Errorf("state %v: off knob = %v, want %v", state, k, tk.TextSecondary)
		}
	}
}

// switchTrack is the test's reading of the track: its width, its knob and the
// inset that keeps the knob off the rounded ends.
const (
	switchTrackWidth = float32(switchWidth)
	switchKnob       = float32(switchKnobSize)
	switchInset      = float32((switchHeight - switchKnobSize) / 2)
	switchFar        = switchTrackWidth - switchInset - switchKnob
)

func TestSwitchKnobX(t *testing.T) {
	const width, knob = switchTrackWidth, switchKnob
	const start, end = switchInset, switchFar
	cases := []struct {
		name string
		pos  float32
		rtl  bool
		want float32
	}{
		{"ltr off", 0, false, start},
		{"ltr middle", 0.5, false, (start + end) / 2},
		{"ltr on", 1, false, end},
		{"rtl off", 0, true, end},
		{"rtl middle", 0.5, true, (start + end) / 2},
		{"rtl on", 1, true, start},
	}
	for _, tc := range cases {
		if got := switchKnobX(width, knob, tc.pos, tc.rtl); got != tc.want {
			t.Errorf("%s: x = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// At rest the knob hugs the inner padding on both sides, mirrored right to
// left.
func TestSwitchKnobLandsFlush(t *testing.T) {
	const width, knob = switchTrackWidth, switchKnob
	const inset, far = switchInset, switchFar
	cases := []struct {
		name string
		pos  float32
		rtl  bool
		want float32
	}{
		{"ltr off", 0, false, inset},
		{"ltr on", 1, false, far},
		{"rtl off", 0, true, far},
		{"rtl on", 1, true, inset},
	}
	for _, tc := range cases {
		x := switchKnobX(width, knob, tc.pos, tc.rtl)
		if x != tc.want {
			t.Errorf("%s: x = %v, want %v", tc.name, x, tc.want)
		}
		if x < inset || x+knob > width-inset {
			t.Errorf("%s: knob leaves the track", tc.name)
		}
	}
}

func TestSwitchKnobStaysInsideTheTrack(t *testing.T) {
	const width, knob = switchTrackWidth, switchKnob
	const inset = switchInset
	for _, rtl := range []bool{false, true} {
		for _, pos := range []float32{-1, 0, 0.25, 0.5, 0.75, 1, 2} {
			x := switchKnobX(width, knob, pos, rtl)
			if x < inset || x+knob > width-inset {
				t.Errorf("rtl=%v pos=%v: x=%v leaves [%v, %v]",
					rtl, pos, x, inset, width-inset-knob)
			}
		}
	}
}
