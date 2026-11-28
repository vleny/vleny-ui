package uikit

import "testing"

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
