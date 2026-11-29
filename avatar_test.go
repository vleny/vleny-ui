package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// A zero or negative size takes the default diameter; a given size is kept.
func TestAvatarSize(t *testing.T) {
	cases := []struct {
		in   AvatarProps
		want float32
	}{
		{AvatarProps{}, AvatarSize},
		{AvatarProps{Size: 48}, 48},
		{AvatarProps{Size: -1}, AvatarSize},
	}
	for _, tc := range cases {
		if got := avatarSize(tc.in); got != tc.want {
			t.Errorf("avatarSize(%+v) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

// The initials are the first letters of the first and last words; punctuation
// starts a new word, one word gives one letter, and a blank name gives none.
func TestAvatarInitials(t *testing.T) {
	cases := []struct {
		name string
		want string
	}{
		{"", ""},
		{"   ", ""},
		{"Ada", "A"},
		{"ada lovelace", "AL"},
		{"Ada  King  Lovelace", "AL"},
		{"ada-lovelace", "AL"},
		{"123 456", "14"},
	}
	for _, tc := range cases {
		if got := avatarInitials(tc.name); got != tc.want {
			t.Errorf("avatarInitials(%q) = %q, want %q", tc.name, got, tc.want)
		}
	}
}

// The avatar is an image named after the person, drawn at the requested size,
// with the initials readable inside it.
func TestAvatarAccessible(t *testing.T) {
	tr := ui.NewTester(func(c *ui.Context) {
		Avatar(c, "Ada Lovelace", nil, AvatarProps{Size: 48})
	}, 200, 200)
	tr.Frame()
	info, ok := tr.AccessByRole(ui.RoleImage, "Ada Lovelace")
	if !ok {
		t.Fatal("no image named Ada Lovelace")
	}
	if info.Bounds.W != 48 || info.Bounds.H != 48 {
		t.Errorf("avatar is %vx%v, want 48x48", info.Bounds.W, info.Bounds.H)
	}
	if !tr.HasText("AL") {
		t.Error("the avatar does not show the initials")
	}
}

// A blank name with no image draws nothing, rather than an unnamed image node.
func TestAvatarEmptyDrawsNothing(t *testing.T) {
	var avatar ui.Element
	tr := ui.NewTester(func(c *ui.Context) {
		avatar = Avatar(c, "", nil, AvatarProps{})
	}, 200, 200)
	tr.Frame()
	if avatar.Valid() {
		t.Error("an empty avatar drew an element")
	}
	if _, ok := tr.AccessByRole(ui.RoleImage, ""); ok {
		t.Error("an empty avatar left an unnamed image node")
	}
}
