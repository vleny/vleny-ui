package vlenyui

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// ratingTester frames a rating of max stars labelled name in 300 by 100 DIPs.
func ratingTester(stars *ui.Signal[int], max int, name string) *ui.Tester {
	return ui.NewTester(func() {
		Rating(stars, max, RatingProps{Label: name})
	}, 300, 100)
}

// starPoint returns the centre of the i-th star of a rating whose slider
// bounds are box: MyGo sizes each star at 1.25 times the theme's font size and
// spaces the stars by half a spacing step. The kit compiles its stars from the
// fallback dark tokens under a test window, which are theme.Dark's.
func starPoint(box ui.Rect, i int) (x, y float32) {
	star := theme.Dark().FontSize * 1.25
	gap := theme.Dark().Spacing * 0.5
	return box.X + float32(i)*(star+gap) + star/2, box.Y + box.H/2
}

// A click on the first star fills one star through the caller's pointer, and
// a second click on the star set clears the rating. MyGo reports the change on
// the element it marks, the inner rating; the kit returns the Themed column
// that carries the theme variant, so the test reads the value the click writes
// rather than the wrapper's Changed, which is always false.
func TestRatingClickSetsAndClears(t *testing.T) {
	stars := ui.NewSignal(0)
	tr := ratingTester(stars, 5, "Stars")
	tr.Frame()

	box, ok := tr.AccessByRole(ui.RoleSlider, "Stars")
	if !ok {
		t.Fatal("the rating is not a slider named Stars")
	}
	x, y := starPoint(box.Bounds, 0)
	tr.ClickAt(ui.Point{X: x, Y: y})
	if got := stars.Get(); got != 1 {
		t.Fatalf("a click on the first star gave %d, want 1", got)
	}
	tr.ClickAt(ui.Point{X: x, Y: y})
	if got := stars.Get(); got != 0 {
		t.Fatalf("a second click on the same star gave %d, want 0", got)
	}
}

// Once a click gives the rating the focus, Right and Left step the value by
// one and Home and End take it to the ends; assistive technology reads the
// same value as a slider from 0 to max.
func TestRatingKeysMoveTheValue(t *testing.T) {
	stars := ui.NewSignal(0)
	tr := ratingTester(stars, 5, "Stars")
	tr.Frame()

	box, _ := tr.AccessByRole(ui.RoleSlider, "Stars")
	x, y := starPoint(box.Bounds, 0)
	tr.ClickAt(ui.Point{X: x, Y: y}) // fills one star and takes the focus

	tr.Key(0, ui.KeyRight)
	if got := stars.Get(); got != 2 {
		t.Errorf("Right gave %d, want 2", got)
	}
	tr.Key(0, ui.KeyLeft)
	if got := stars.Get(); got != 1 {
		t.Errorf("Left gave %d, want 1", got)
	}
	tr.Key(0, ui.KeyHome)
	if got := stars.Get(); got != 0 {
		t.Errorf("Home gave %d, want 0", got)
	}
	tr.Key(0, ui.KeyEnd)
	if got := stars.Get(); got != 5 {
		t.Errorf("End gave %d, want the max 5", got)
	}
	info, ok := tr.AccessByRole(ui.RoleSlider, "Stars")
	if !ok {
		t.Fatal("the rating stopped being a named slider")
	}
	if info.Min != 0 || info.Max != 5 || info.Now != 5 {
		t.Errorf("the slider reads %v..%v now %v, want 0..5 now 5", info.Min, info.Max, info.Now)
	}
}

// The stars draw with the accent where the base would fill them, for both
// palettes: the variant maps the tokens' Accent onto MyGo's Warning and keeps
// TextSecondary as MyGo's TextMuted, WinUI's two roles for the chosen and the
// other stars. Each palette is a separate compiled base, as the kit's own
// Theme and LightTheme are, so the cache compiles one variant per base.
func TestRatingTheme(t *testing.T) {
	dark, light := theme.Dark(), theme.Light()
	for _, test := range []struct {
		name string
		base *ui.Theme
		tk   *theme.Tokens
	}{
		{"dark", Theme(), &dark},
		{"light", LightTheme(), &light},
	} {
		t.Run(test.name, func(t *testing.T) {
			var got *ui.Theme
			tr := ui.NewTester(func() {
				c := ui.Current()
				c.SetTheme(test.base)
				got = ratingTheme(test.tk)
			}, 100, 50)
			tr.Frame()

			if got.Warning != test.base.Accent || got.TextMuted != test.base.TextMuted {
				t.Errorf("the variant fills stars with %v and strokes them with %v, want %v and %v",
					got.Warning, got.TextMuted, test.base.Accent, test.base.TextMuted)
			}
		})
	}
}

// A nil value signal is a programming error named for the caller.
func TestRatingNilValue(t *testing.T) {
	msg, panicked := recoverMessage(func() { Rating(nil, 5, RatingProps{}) })
	if !panicked {
		t.Fatal("Rating with a nil value did not panic")
	}
	if !strings.Contains(msg, "Rating") || !strings.Contains(msg, "value") {
		t.Fatalf("panic message = %q, want it to name Rating and value", msg)
	}
}

// A rating of no stars draws an empty row instead of panicking, and offers no
// slider to assistive technology.
func TestRatingNoStars(t *testing.T) {
	stars := ui.NewSignal(3)
	tr := ui.NewTester(func() {
		Rating(stars, 0, RatingProps{Label: "Stars"})
		Rating(stars, -2, RatingProps{})
	}, 200, 50)
	tr.Frame()

	if _, ok := tr.AccessByRole(ui.RoleSlider, ""); ok {
		t.Error("a rating without stars is still a slider")
	}
	if got := stars.Get(); got != 3 {
		t.Errorf("drawing an empty rating changed the value to %d", got)
	}
}
