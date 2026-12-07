package vlenyui

import (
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
// rather than an unnamed image node.
func Avatar(name string, image *ui.Bitmap, p AvatarProps) ui.Element {
	if name == "" && image == nil {
		return ui.Element{}
	}
	tk := theme.Of()
	size := avatarSize(p)
	// TODO(mygo 1.0): .Radius(size / 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(tk.SurfaceOverlay) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	a := ui.Box().Size(size, size).Style(s.Radius(size/2), s.Overflow(s.Clip), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Background(tk.SurfaceOverlay)).Role(ui.RoleImage).Label(name)
	a.Children(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if image != nil {
			ui.Image(image).Fit(ui.Cover).Size(size, size)
			return
		}
		// TODO(mygo 1.0): .FontSize(size * avatarInitialScale) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(tk.TextLabel) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(avatarInitials(name)).Style(s.FontSize(size*avatarInitialScale), s.FontWeight(s.Weight(
			FontWeightSemibold)), s.TextColor(tk.TextLabel), s.SingleLine(true))
	})
	return a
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
