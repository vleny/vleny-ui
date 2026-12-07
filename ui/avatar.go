package vlenyui

import (
	"fmt"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// avatarInitialScale sets the initials at 40% of the diameter, the step that
// reads as a mark rather than a paragraph. It is a ratio, not a DIP, so it
// stays out of the token block.
const avatarInitialScale float32 = 0.4

// AvatarProps is an avatar's size. The zero value takes AvatarSize.
type AvatarProps struct {
	// Size is the diameter in DIPs. Zero or negative takes AvatarSize.
	Size float32
}

// Avatar draws a person or thing named name: the image cropped to a circle, or
// the initials of name over the spotlight fill. Assistive technology sees an
// image named name.
//
// MyGo's Avatar bakes its diameter, its child image size, its initials size and
// its name-derived fill in at build, so none of them can be replaced from the
// returned element. This draws the same circle from elements to honour Size and
// the kit's fill and text tokens. A blank name with no image draws nothing,
// rather than an unnamed image node. name may be a string, a function, a
// signal, a memo or an async: the accessible name and the initials follow it.
func Avatar[V ui.StringValue](name V, image *ui.Bitmap, p AvatarProps) ui.Element {
	if stringIsEmpty(name) && image == nil {
		return ui.Element{}
	}
	size := avatarSize(p)
	a := ui.Box().Style(
		s.Width(size),
		s.Height(size),
		s.Radius(size/2),
		s.Overflow(s.Clip),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(theme.SurfaceOverlay),
	).Role(ui.RoleImage).Label(name)
	if image == nil {
		// An empty static name returned above; a dynamic name that reads empty
		// hides the circle, so no unnamed mark is left. An image still shows,
		// whatever the name says.
		a = hideWhenEmpty(a, name)
	}
	a.Children(func() {
		if image != nil {
			ui.Image(image).Fit(ui.Cover).Style(s.Width(size), s.Height(size))
			return
		}
		read := stringReader(name)
		ui.Text(func() string { return avatarInitials(read()) }).Style(
			s.FontSize(size*avatarInitialScale),
			s.FontWeight(s.Weight(FontWeightSemibold)),
			s.TextColor(theme.TextLabel),
			s.SingleLine(true),
		)
	})
	return a
}

// stringReader returns v's current text. Called inside a binding, it follows
// the signal, memo or async it reads; a plain string is fixed.
func stringReader[V ui.StringValue](v V) func() string {
	switch x := any(v).(type) {
	case func() string:
		return x
	case *ui.Signal[string]:
		return x.Get
	case *ui.Memo[string]:
		return x.Get
	case *ui.Async[string]:
		return x.Get
	}
	text := fmt.Sprint(v)
	return func() string { return text }
}

// avatarSize is the diameter the avatar draws at: p.Size, or AvatarSize when it
// is zero or negative.
func avatarSize(p AvatarProps) float32 {
	if p.Size > 0 {
		return p.Size
	}
	return AvatarSize
}

// avatarInitials is the first letter of the first and last words of name, for
// the picture of someone without an image. Punctuation and spaces start a new
// word; a name of one word gives one letter, and a blank name gives none.
func avatarInitials(name string) string {
	var first, last rune
	atWordStart := true
	for _, r := range name {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			atWordStart = true
			continue
		}
		if atWordStart {
			if first == 0 {
				first = unicode.ToUpper(r)
			} else {
				last = unicode.ToUpper(r)
			}
			atWordStart = false
		}
	}
	switch {
	case first == 0:
		return ""
	case last == 0:
		return string(first)
	}
	return string([]rune{first, last})
}
