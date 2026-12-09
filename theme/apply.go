package theme

import (
	"sync"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The two themes every caller shares. They are compiled once, at package
// initialization, and registered so OfTheme and Of can find their palettes.
var (
	darkTheme  *ui.Theme
	lightTheme *ui.Theme
)

func init() {
	darkTheme = Compile(Dark())
	lightTheme = Compile(Light())
}

// Theme returns the kit's dark theme: the shell recedes, the picture and the
// status words carry the contrast. The theme is shared; a caller must not
// modify it. A variant is a new palette compiled with Compile.
func Theme() *ui.Theme { return darkTheme }

// LightTheme returns the kit's light theme. It shares the geometry and type
// scale with Theme; only colors and shadows differ.
func LightTheme() *ui.Theme { return lightTheme }

// Apply gives the current window the theme of tokens, which it then keeps. The
// two shipped palettes reuse the shared compiled themes; a custom palette is
// compiled once per distinct Tokens value and reused, so calling Apply from an
// effect or a dynamic that runs again does not register another theme each
// time. Prefer this over compiling a theme at the call site: it is the one path
// that keeps the native theme and the kit tokens in step. It runs in a view, a
// handler or an effect, where ui.Current is available.
//
// Apply also sets the app's appearance source to the palette's side. Some
// surfaces MyGo draws natively — the window chrome and the menus the platform
// owns, such as a toolbar's overflow — follow that source, not the window
// theme; without this they would paint in the system's appearance, so a dark
// window on a light system shows light menus. The source is app-wide, while
// the window theme is not: an app giving two windows different themes takes
// the appearance of the last Apply for those native surfaces. FollowSystem
// gives them back to the system.
//
// A custom palette reaches native MyGo widgets, the s.Palette roles in
// roles.go, and theme.OfTheme readers through its compiled theme. The kit-only
// s.LightDark roles stay on the shipped palettes' values for every non-accent
// field; only accent-derived roles follow a custom accent. A custom non-accent
// kit role shows where the kit reads tokens with theme.OfPainter or
// theme.OfTheme, not in a static style built from those roles.
func Apply(tokens Tokens) *ui.Theme {
	c := ui.Current()
	var th *ui.Theme
	switch {
	case tokens == Dark():
		th = darkTheme
	case tokens == Light():
		th = lightTheme
	default:
		th = compiledCustom(tokens)
	}
	c.SetTheme(th)
	followAppearance(th.Dark)
	return th
}

// followAppearance keeps the app's appearance source on the side of the window
// theme, so the surfaces MyGo draws natively match it. A source already on that
// side is left alone: setting it redraws the native chrome of every window.
//
// A tester or a render before the app runs has no native chrome to match, and
// MyGo would queue the change on an event loop that is not running, so it is
// skipped there.
func followAppearance(dark bool) {
	if !mygo.App.IsReady() {
		return
	}
	want := mygo.ThemeDark
	if !dark {
		want = mygo.ThemeLight
	}
	if mygo.Theme.Source() != want {
		mygo.Theme.SetSource(want)
	}
}

// compiledCustom returns tokens' compiled theme, compiling it once. Tokens is
// comparable, so equal palettes share one *ui.Theme and one registration in
// the theme map; without the cache, every Apply call on a custom palette would
// make a new theme and wake the window's theme dependency in an effect.
func compiledCustom(tokens Tokens) *ui.Theme {
	customMu.Lock()
	defer customMu.Unlock()
	if th, ok := customThemes[tokens]; ok {
		return th
	}
	th := Compile(tokens)
	customThemes[tokens] = th
	return th
}

var (
	customMu     sync.Mutex
	customThemes = map[Tokens]*ui.Theme{}
)

// FollowSystem has the current window follow the system's light or dark
// appearance with the kit's two themes, as MyGo's SetThemes does. A window that
// calls Apply stops following the system until FollowSystem or
// Context.SetTheme(nil) is called again. The app's appearance source goes back
// to the system too, so the surfaces MyGo draws natively follow it rather than
// the palette Apply set last.
func FollowSystem() {
	if mygo.App.IsReady() && mygo.Theme.Source() != mygo.ThemeSystem {
		mygo.Theme.SetSource(mygo.ThemeSystem)
	}
	ui.Current().SetThemes(lightTheme, darkTheme)
}

// Dynamic is the kit's one dynamic style helper: it rebuilds the attributes
// fn returns when the window's theme changes. Use it only for a role that a
// custom palette must change and that the static roles in roles.go cannot
// express. A role that is a Palette token or a LightDark pair belongs in a
// plain style, which needs no binding.
func Dynamic(fn func(*Tokens) s.Attr) s.Attr {
	return s.Dynamic(func() s.Attr { return fn(Of()) })
}

// variantKey names a theme variant: a base theme and the kind of tweak.
type variantKey struct {
	base *ui.Theme
	kind uint8
}

const (
	variantNavRow uint8 = iota + 1
	variantRating
)

var variants sync.Map // variantKey -> *ui.Theme

// variant compiles base's tokens with mutate applied, once per base and kind.
// The result is registered like any other compiled theme.
func variant(base *ui.Theme, kind uint8, mutate func(*Tokens)) *ui.Theme {
	key := variantKey{base: base, kind: kind}
	if v, ok := variants.Load(key); ok {
		return v.(*ui.Theme)
	}
	t := *OfTheme(base)
	mutate(&t)
	th := Compile(t)
	variants.Store(key, th)
	return th
}

// NavRowTheme returns the theme a navigation row draws with: the window's,
// with the accent set to the row's text color. MyGo draws a sidebar item's
// leading icon in the accent and fills a chosen row that has the focus with
// the accent, writing the inverted text color over the label and the icon. The
// kit marks the chosen row with the bar and the heavier label instead, and
// keeps the icon on the text color.
func NavRowTheme() *ui.Theme {
	return variant(ui.Current().Theme(), variantNavRow, func(t *Tokens) {
		t.Accent = t.TextPrimary
		t.AccentForeground = t.TextPrimary
	})
}

// RatingTheme returns the theme a rating's stars draw with: the window's, with
// the warning tone set to the accent for the filled stars. MyGo paints the
// stars itself, in the compiled theme's Warning and TextMuted, and offers no
// hook to change them; WinUI's RatingControl fills the chosen stars with the
// accent and strokes the others with the secondary text tone.
func RatingTheme() *ui.Theme {
	return variant(ui.Current().Theme(), variantRating, func(t *Tokens) {
		t.Warning = t.Accent
	})
}
