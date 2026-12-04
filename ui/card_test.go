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
	foot, ok := tt.AccessByRole(ui.RoleButton, "Open")
	if !ok {
		t.Fatal("the footer action is not reachable")
	}
	if !near(foot.Bounds.X, card.X+cardEdge+cardPadX) {
		t.Errorf("footer action at X %v, want %v", foot.Bounds.X, card.X+cardEdge+cardPadX)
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

// A leading mark replaces the icon, the meta row sits under the header, and the
// header actions take the trailing edge of the header row.
func TestCardHeaderSlots(t *testing.T) {
	var card ui.Rect
	tt := cardView(func(c *ui.Context) {
		card = Card(c, CardProps{
			// The icon is set on purpose: Leading must take its place, and the
			// title's offset proves which of the two drew.
			Icon: Icon("rocket"),
			Leading: func() {
				ui.Box(c).Size(32, 32).Children(func() { ui.Text(c, "mark") })
			},
			Header:      "Migrate",
			Description: "Copy the old table",
			HeaderActions: func() {
				ui.Text(c, "More")
			},
			Meta: func() {
				ui.Text(c, "Beta")
			},
		}, nil).Bounds()
	})

	mark, ok := tt.Find("mark")
	if !ok {
		t.Fatal("the leading mark is not placed")
	}
	if !near(mark.X, card.X+cardEdge+cardPadX) {
		t.Errorf("leading mark at X %v, want %v", mark.X, card.X+cardEdge+cardPadX)
	}
	head, ok := tt.Find("Migrate")
	if !ok {
		t.Fatal("the header is not placed")
	}
	if want := mark.X + 32 + cardIconGap; !near(head.X, want) {
		t.Errorf("header text at X %v, want %v past the leading mark", head.X, want)
	}
	more, ok := tt.Find("More")
	if !ok {
		t.Fatal("the header actions are not placed")
	}
	if want := card.X + card.W - cardEdge - cardPadX; !near(more.X+more.W, want) {
		t.Errorf("header actions end at X %v, want the card's content edge %v", more.X+more.W, want)
	}
	meta, ok := tt.Find("Beta")
	if !ok {
		t.Fatal("the meta row is not placed")
	}
	if !near(meta.X, card.X+cardEdge+cardPadX) {
		t.Errorf("meta at X %v, want %v", meta.X, card.X+cardEdge+cardPadX)
	}
	if meta.Y <= head.Y {
		t.Errorf("meta at Y %v, want it under the header at Y %v", meta.Y, head.Y)
	}
}

// Header actions alone still draw a header row and take its trailing edge,
// without a title column or a stray leading gap.
func TestCardHeaderActionsAlone(t *testing.T) {
	var card ui.Rect
	tt := cardView(func(c *ui.Context) {
		card = Card(c, CardProps{
			HeaderActions: func() { ui.Text(c, "More") },
		}, nil).Bounds()
	})
	more, ok := tt.Find("More")
	if !ok {
		t.Fatal("the header actions are not placed")
	}
	if want := card.X + card.W - cardEdge - cardPadX; !near(more.X+more.W, want) {
		t.Errorf("header actions end at X %v, want %v", more.X+more.W, want)
	}
	if card.H <= 2*cardPadY {
		t.Errorf("card is %v high, want more than its padding", card.H)
	}
}

// A footer's leading content stays at the start while its actions take the
// trailing edge, past the content.
func TestCardFooterSlots(t *testing.T) {
	var card ui.Rect
	tt := cardView(func(c *ui.Context) {
		card = Card(c, CardProps{
			Header: "Deploy",
			Footer: func() { ui.Text(c, "note") },
			FooterActions: func() {
				SecondaryButton(c, "Run")
				PrimaryButton(c, "Open")
			},
		}, nil).Bounds()
	})

	note, ok := tt.Find("note")
	if !ok {
		t.Fatal("the footer's leading content is not placed")
	}
	if !near(note.X, card.X+cardEdge+cardPadX) {
		t.Errorf("footer content at X %v, want %v", note.X, card.X+cardEdge+cardPadX)
	}
	run, ok := tt.AccessByRole(ui.RoleButton, "Run")
	if !ok {
		t.Fatal("the first footer action is not reachable")
	}
	open, ok := tt.AccessByRole(ui.RoleButton, "Open")
	if !ok {
		t.Fatal("the last footer action is not reachable")
	}
	if want := card.X + card.W - cardEdge - cardPadX; !near(open.Bounds.X+open.Bounds.W, want) {
		t.Errorf("footer actions end at X %v, want %v", open.Bounds.X+open.Bounds.W, want)
	}
	if run.Bounds.X <= note.X+note.W {
		t.Errorf("the actions at X %v are not past the footer content ending at %v", run.Bounds.X, note.X+note.W)
	}
}

// Footer actions without leading content still take the trailing edge.
func TestCardFooterActionsAlone(t *testing.T) {
	var card ui.Rect
	tt := cardView(func(c *ui.Context) {
		card = Card(c, CardProps{
			Header: "Deploy",
			FooterActions: func() {
				SecondaryButton(c, "Open")
			},
		}, nil).Bounds()
	})
	open, ok := tt.AccessByRole(ui.RoleButton, "Open")
	if !ok {
		t.Fatal("the footer action is not reachable")
	}
	if want := card.X + card.W - cardEdge - cardPadX; !near(open.Bounds.X+open.Bounds.W, want) {
		t.Errorf("footer action ends at X %v, want %v", open.Bounds.X+open.Bounds.W, want)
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
