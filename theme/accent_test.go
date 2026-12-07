package theme

import (
	"testing"

	s "github.com/egoist/mygo/style"
)

// WithAccent derives a whole accent ramp from one color, so a palette can take
// an application's brand color without hand-filling sixteen fields that must
// stay in step. The tests pin what a caller relies on: the base lands exactly,
// both ramps move in a readable direction, and the foreground always clears the
// accent under it.

func TestWithAccentSetsTheBase(t *testing.T) {
	got := WithAccent(Dark(), s.RGB(123, 97, 255))
	if got.Accent != s.RGB(123, 97, 255) {
		t.Errorf("Accent = %v, want the color given", got.Accent)
	}
	if got.Primary != got.Accent {
		t.Errorf("Primary = %v, want it to follow Accent", got.Primary)
	}
	if got.Info != got.Accent {
		t.Errorf("Info = %v, want it to follow Accent", got.Info)
	}
	if got.InfoSubtle != got.AccentSubtle || got.InfoBorder != got.AccentBorder {
		t.Error("Info's tint and border must follow the accent's")
	}
	if got.AccentForeground != got.PrimaryForeground || got.InfoForeground != got.AccentForeground {
		t.Error("every foreground over the accent must be one color")
	}
}

func TestWithAccentKeepsTheRampDirection(t *testing.T) {
	for _, tk := range []Tokens{Dark(), Light()} {
		got := WithAccent(tk, s.RGB(123, 97, 255))
		base := RelativeLuminance(got.Accent)
		hover := RelativeLuminance(got.AccentHover)
		press := RelativeLuminance(got.AccentActive)
		// Hover always moves the accent away from its background: darker on
		// the dark palette, lighter on the light one. Press goes one step
		// further.
		if tk.Dark {
			if !(hover < base && press < hover) {
				t.Errorf("dark ramp must darken: base %v hover %v press %v",
					got.Accent, got.AccentHover, got.AccentActive)
			}
		} else if !(hover > base && press > hover) {
			t.Errorf("light ramp must lighten: base %v hover %v press %v",
				got.Accent, got.AccentHover, got.AccentActive)
		}
	}
}

// The foreground is picked from the accent's own luminance, not from the
// palette: a brand accent may be light on a dark palette or dark on a light
// one, and the label has to stay readable either way.
func TestWithAccentPicksAReadableForeground(t *testing.T) {
	brand := s.RGB(123, 97, 255)
	got := WithAccent(Dark(), brand)
	if ContrastRatio(got.AccentForeground, got.Accent) < 4.5 {
		t.Errorf("foreground %v on accent %v is under 4.5:1",
			got.AccentForeground, got.Accent)
	}
	// A pale accent on a light palette flips the foreground to black.
	pale := WithAccent(Light(), s.RGB(250, 230, 140))
	if pale.AccentForeground != s.RGB(0, 0, 0) {
		t.Errorf("a pale accent takes black text, got %v", pale.AccentForeground)
	}
}

// A transparent accent has no hue to follow; the ramp must leave the palette
// alone rather than hand back transparent states that would erase a button.
func TestWithAccentRejectsTransparent(t *testing.T) {
	tk := Dark()
	got := WithAccent(tk, s.Transparent)
	if got.Accent != tk.Accent {
		t.Error("a transparent color must leave the palette's own accent")
	}
}
