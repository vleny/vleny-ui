package vlenyui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

// cardEdge is the card's hairline. Padding is measured inside it, so a reading
// from the element's bounds starts one past the edge.
const cardEdge float32 = 1

// cardView draws a card alone in a window, with reduced motion so a state
// change settles in the same frame.
func cardView(build func(c *ui.Context)) *ui.Tester {
	tt := ui.NewTester(build, 480, 360)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	tt.Frame()
	return tt
}

// Every filled slot is drawn in its place: the preview meets the card's edge,
// while the header, the body and the footer start inside its padding.
func TestCardSlotsAndGeometry(t *testing.T) {
	var card ui.Rect
	tt := cardView(func(c *ui.Context) {
		card = Card(c, CardProps{
			Header:      "Deploy",
			Description: "Ship the build to the cluster",
			Icon:        Icon("rocket"),
			Preview:     func() { ui.Text(c, "preview") },
			Footer:      func() { SecondaryButton(c, "Open") },
		}, func() {
			ui.Text(c, "Body copy")
		}).Bounds()
	})

	for _, want := range []string{"Deploy", "Ship the build to the cluster", "preview", "Body copy"} {
		if !tt.HasText(want) {
			t.Errorf("the card does not show %q; it shows %q", want, tt.Texts())
		}
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Open"); !ok {
		t.Error("the footer action is not reachable")
	}
	preview, ok := tt.Find("preview")
	if !ok {
		t.Fatal("the preview is not placed")
	}
	head, ok := tt.Find("Deploy")
	if !ok {
		t.Fatal("the header is not placed")
	}
	body, ok := tt.Find("Body copy")
	if !ok {
		t.Fatal("the body is not placed")
	}
	// The icon comes first in the header row, so the header text starts past it.
	wantHeadX := card.X + cardEdge + cardPadX + cardIconSize + cardIconGap
	if !near(head.X, wantHeadX) {
		t.Errorf("header text at X %v, want %v", head.X, wantHeadX)
	}
	if !near(preview.X, card.X+cardEdge) {
		t.Errorf("preview at X %v, want the card's edge %v", preview.X, card.X+cardEdge)
	}
	if !near(body.X, card.X+cardEdge+cardPadX) {
		t.Errorf("body at X %v, want %v", body.X, card.X+cardEdge+cardPadX)
	}
	if card.H <= 2*cardPadY {
		t.Errorf("card is %v high, want more than its padding", card.H)
	}
}

// A card without a header, a body or a footer is still a padded surface, and a
// header with only a title leaves no description line behind.
func TestCardEmptyAndBareHeader(t *testing.T) {
	var empty ui.Rect
	tt := cardView(func(c *ui.Context) {
		empty = Card(c, CardProps{}, nil).Bounds()
		Card(c, CardProps{Header: "Only a title"}, nil)
	})
	if empty.H <= 2*cardPadY {
		t.Errorf("empty card is %v high, want its padding and edges", empty.H)
	}
	if !tt.HasText("Only a title") {
		t.Fatal("the bare header is not drawn")
	}
}

// A clickable card runs its callback on a click and on Enter and Space, takes
// the focus, and is a button named by its header and description.
func TestCardClickAndKeys(t *testing.T) {
	clicks := 0
	name := linkName("Deploy", "Ship the build to the cluster")
	tt := cardView(func(c *ui.Context) {
		Card(c, CardProps{
			Header:      "Deploy",
			Description: "Ship the build to the cluster",
			OnClick:     func() { clicks++ },
		}, nil)
	})

	if err := tt.Click("Deploy"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 {
		t.Fatalf("a click ran the callback %d times, want 1", clicks)
	}
	if !tt.Focused(name) {
		t.Fatal("the click did not focus the card")
	}
	info, ok := tt.AccessByRole(ui.RoleButton, name)
	if !ok {
		t.Fatalf("no button named %q; it has %q", name, tt.Texts())
	}
	if info.Name != name {
		t.Errorf("card name = %q, want the header and the description", info.Name)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	if clicks != 3 {
		t.Errorf("Enter and Space ran the callback %d times in all, want 3", clicks)
	}
}

// A disabled card takes neither the pointer nor the focus.
func TestCardDisabled(t *testing.T) {
	clicks := 0
	name := linkName("Deploy", "")
	tt := cardView(func(c *ui.Context) {
		Card(c, CardProps{
			Header:   "Deploy",
			OnClick:  func() { clicks++ },
			Disabled: true,
		}, nil)
	})

	if err := tt.Click("Deploy"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyTab)
	if clicks != 0 {
		t.Errorf("a disabled card ran its callback %d times", clicks)
	}
	if tt.Focused(name) {
		t.Error("a disabled card took the focus")
	}
}

// Each appearance picks its own fill and edge, and a clickable one steps to the
// kit's hover and pressed layers.
func TestCardColors(t *testing.T) {
	tk := theme.Dark()
	cases := []struct {
		name       string
		appearance CardAppearance
		state      buttonState
		wantBG     ui.Color
		wantBorder ui.Color
	}{
		{"filled", CardFilled, buttonRest, tk.SurfaceRaised, tk.BorderHairline},
		{"filled hover", CardFilled, buttonHover, layer(tk.SurfaceRaised, tk.Fill), tk.BorderHairline},
		{"filled pressed", CardFilled, buttonActive, layer(tk.SurfaceRaised, tk.FillStrong), tk.BorderHairline},
		{"outline", CardOutline, buttonRest, ui.Transparent, tk.Border},
		{"outline hover", CardOutline, buttonHover, tk.Fill, tk.Border},
		{"outline pressed", CardOutline, buttonActive, tk.FillStrong, tk.Border},
		{"subtle", CardSubtle, buttonRest, ui.Transparent, ui.Transparent},
		{"subtle hover", CardSubtle, buttonHover, tk.Fill, ui.Transparent},
		{"subtle pressed", CardSubtle, buttonActive, tk.FillStrong, ui.Transparent},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bg, border := cardColors(&tk, tc.appearance, tc.state)
			if bg != tc.wantBG || border != tc.wantBorder {
				t.Fatalf("got %v/%v, want %v/%v", bg, border, tc.wantBG, tc.wantBorder)
			}
		})
	}
}
