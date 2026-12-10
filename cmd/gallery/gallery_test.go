package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// newGalleryTester builds the gallery's view headlessly, with the title bar the
// desktop window gives it, and lays out one frame.
func newGalleryTester(t *testing.T, g *gallery) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(g.view, 1280, 860)
	tt.SetLocale("zh-CN")
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	// Let the first layout and any entering content settle, as a user sees it.
	tt.Advance(500 * time.Millisecond)
	return tt
}

// TestSidebarRowSwitchesPage clicks a component row in the sidebar and checks
// that the content follows it. The family is opened first, and marked seen, so
// opening the section does not by itself choose its first component: the click
// under test is the row's.
func TestSidebarRowSwitchesPage(t *testing.T) {
	g := newGallery()
	g.open["page"].Set(true)
	g.seen["page"] = true
	tt := newGalleryTester(t, g)
	if got := g.page.Peek(); got != "overview" {
		t.Fatalf("starting page = %q, want overview", got)
	}
	if err := tt.Click("命令栏"); err != nil {
		t.Fatalf("clicking the sidebar row: %v", err)
	}
	tt.Frame()
	if got := g.page.Peek(); got != "page/commandbar" {
		t.Fatalf("page after clicking the row = %q, want page/commandbar", got)
	}
	if !tt.HasText("图标、标签、切换、菜单与尾部溢出。") {
		t.Fatal("the chosen component's block is not on screen")
	}
}

// TestTeachingTipInspectorKeepsFocus types into the bench's title field on the
// teaching tip page. Reading the tip's copy at page-build time used to rebuild
// the whole page on the first keystroke and drop the field's focus, so the
// field kept only the first letter; the inner Dynamic keeps it in place.
func TestTeachingTipInspectorKeepsFocus(t *testing.T) {
	g := newGallery()
	g.selectPage("overlays/teachingtip")
	g.play.tipTitle.Set("")
	g.play.tipSubtitle.Set("")
	g.play.tipBody.Set("")
	tt := newGalleryTester(t, g)

	var field ui.AccessInfo
	for _, a := range tt.AccessAll() {
		if a.Role != ui.RoleTextField || a.Bounds.W == 0 || a.Bounds.X <= 400 {
			continue
		}
		field = a
		break
	}
	if field.Bounds.W == 0 {
		t.Fatal("no inspector text field found")
	}
	tt.ClickAt(ui.Point{X: field.Bounds.X + field.Bounds.W/2, Y: field.Bounds.Y + field.Bounds.H/2})
	// One character per frame, as a person types; a page rebuild between keys
	// would take the field's focus and lose the rest.
	for _, ch := range "abc" {
		tt.Type(string(ch))
		tt.Frame()
	}
	if got := g.play.tipTitle.Peek(); got != "abc" {
		t.Fatalf("title field after typing = %q, want abc", got)
	}
}

// TestEveryGalleryFamilyBuilds draws every component page once. A family page
// draws one component at a time, so the test walks a family's components the
// way the sidebar does; a page whose sample reads state the gallery never made
// panics here instead of only when that page is opened.
func TestEveryGalleryFamilyBuilds(t *testing.T) {
	g := newGallery()
	tt := newGalleryTester(t, g)
	for _, p := range pages {
		if len(p.parts) == 0 {
			g.page.Set(p.id)
			tt.Frame()
			if got := g.page.Peek(); got != p.id {
				t.Fatalf("page after drawing %q = %q", p.id, got)
			}
			continue
		}
		for _, part := range p.parts {
			g.page.Set(part.id)
			g.part.Set(part.id)
			tt.Frame()
			if got := g.page.Peek(); got != part.id {
				t.Fatalf("page after drawing %q = %q", part.id, got)
			}
			if !tt.HasText(part.note) {
				t.Fatalf("the block for %q is not on screen", part.id)
			}
		}
	}
}
