package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	demoui "github.com/vleny/vleny-ui/cmd/internal/demoui"
	vui "github.com/vleny/vleny-ui/ui"
)

// relatedSiblings is how many components on each side of the current one the
// footer offers before the pager takes over. A family of twelve would turn the
// footer into a second sidebar if it listed every component; the nearest ones
// are what a reader reaches for next.
const relatedSiblings = 2

// tourEntry is one destination of the gallery's reading order: the row's ID,
// its name and note, its icon and the family it belongs to. A page without
// parts has no family of its own, so its card names the page alone.
type tourEntry struct {
	id, label, note, icon, family string
}

// tourEntries is every destination in the order the sidebar lists them: the
// pages without parts as one entry each, and the components of a family in
// their own order. The pager walks this list, so a reader can keep going from
// the last component of one family into the first of the next.
var tourEntries = buildTour()

// buildTour flattens pages into the destinations the pager moves between.
func buildTour() []tourEntry {
	var out []tourEntry
	for _, p := range pages {
		if len(p.parts) == 0 {
			out = append(out, tourEntry{id: p.id, label: p.label, note: p.subtitle, icon: p.icon})
			continue
		}
		for _, part := range p.parts {
			out = append(out, tourEntry{
				id: part.id, label: part.label, note: part.note, icon: part.icon, family: p.label,
			})
		}
	}
	return out
}

// tourNeighbors returns the destinations before and after id, or nil at the
// ends of the tour.
func tourNeighbors(id string) (prev, next *tourEntry) {
	for i := range tourEntries {
		if tourEntries[i].id != id {
			continue
		}
		if i > 0 {
			prev = &tourEntries[i-1]
		}
		if i+1 < len(tourEntries) {
			next = &tourEntries[i+1]
		}
		return prev, next
	}
	return nil, nil
}

// siblingEntries returns the components beside part in its family: up to
// relatedSiblings on each side, in reading order. The pager's own destinations
// are left out, so a component never appears twice in the footer.
func siblingEntries(p pageDef, part *partDef, skip map[string]bool) []tourEntry {
	if part == nil {
		return nil
	}
	index := -1
	for i := range p.parts {
		if p.parts[i].id == part.id {
			index = i
			break
		}
	}
	if index < 0 {
		return nil
	}
	lo, hi := max(0, index-relatedSiblings), min(len(p.parts), index+relatedSiblings+1)
	var out []tourEntry
	for _, q := range p.parts[lo:hi] {
		if q.id == part.id || skip[q.id] {
			continue
		}
		out = append(out, tourEntry{
			id: q.id, label: q.label, note: q.note, icon: q.icon, family: p.label,
		})
	}
	return out
}

// drawRelated closes a page with the ways out of it: the components around the
// current one in its family, previewed as cards, and the previous and next
// destinations of the tour, as a documentation site closes a page. It runs
// after the page body and the playground, so the footer sits under everything
// the page itself shows.
func (g *gallery) drawRelated(p pageDef, current string, part *partDef) {
	prev, next := tourNeighbors(current)
	skip := make(map[string]bool, 2)
	if prev != nil {
		skip[prev.id] = true
	}
	if next != nil {
		skip[next.id] = true
	}
	siblings := siblingEntries(p, part, skip)
	if prev == nil && next == nil && len(siblings) == 0 {
		return
	}
	note := "同组组件与前后页面"
	if len(siblings) == 0 {
		note = "按阅读顺序浏览前后页面"
	}
	demoui.Section("继续浏览", note, func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(24)).Children(func() {
			if len(siblings) > 0 {
				ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					demoui.InlineLabel("同组组件")
					g.relatedCards(siblings)
				})
			}
			g.relatedPager(p, prev, next)
		})
	})
}

// relatedCards lays the same family's components out in one row on a wide
// window and in one column on a phone, where the row has no width to wrap in.
func (g *gallery) relatedCards(entries []tourEntry) {
	if compact() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			for _, e := range entries {
				g.relatedCard(e, false, "")
			}
		})
		return
	}
	ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Stretch)).Children(func() {
		for _, e := range entries {
			g.relatedCard(e, true, "")
		}
		// One component alone would stretch across the page as a banner. A
		// spacer keeps the row reading as cards, half the page wide.
		if len(entries) == 1 {
			ui.Box().Style(s.Grow(1))
		}
	})
}

// relatedPager draws the previous and next destinations. The missing end of
// the tour keeps its half empty, so the page that is there stays on its own
// side as a documentation site's pager does. A phone stacks the two cards.
func (g *gallery) relatedPager(p pageDef, prev, next *tourEntry) {
	// The arrow is only for the eye; the card's accessible name says the
	// direction in words.
	item := func(e *tourEntry, display, name string, grow bool) {
		attrs := []s.Attr{s.Gap(6), s.MinWidth(0)}
		if grow {
			attrs = append(attrs, s.Grow(1))
		} else {
			attrs = append(attrs, s.Width(s.Fill))
		}
		ui.Column().Style(attrs...).Children(func() {
			demoui.InlineLabel(display)
			g.relatedCard(*e, false, name)
		})
	}
	var prevDisplay, prevName string
	if prev != nil {
		caption := pagerCaption("上一项", prev, p.label)
		prevDisplay, prevName = "← "+caption, caption+" "+prev.label
	}

	var nextDisplay, nextName string
	if next != nil {
		caption := pagerCaption("下一项", next, p.label)
		nextDisplay, nextName = caption+" →", caption+" "+next.label
	}
	if compact() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			if prev != nil {
				item(prev, prevDisplay, prevName, false)
			}
			if next != nil {
				item(next, nextDisplay, nextName, false)
			}
		})
		return
	}
	ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Stretch)).Children(func() {
		if prev != nil {
			item(prev, prevDisplay, prevName, true)
		} else {
			ui.Box().Style(s.Grow(1))
		}
		if next != nil {
			item(next, nextDisplay, nextName, true)
		} else {
			ui.Box().Style(s.Grow(1))
		}
	})
}

// pagerCaption names the direction and, when the destination belongs to
// another family, that family as well; within one family the component's name
// already says where the card goes.
func pagerCaption(dir string, e *tourEntry, family string) string {
	if e.family != "" && e.family != family {
		return dir + " · " + e.family
	}
	return dir
}

// relatedCard is one destination: its icon, name and note, on the outline
// surface a quiet link takes. The whole card is the button. name replaces the
// accessible name when the pager says more than the header does.
func (g *gallery) relatedCard(e tourEntry, grow bool, name string) {
	card := vui.Card(vui.CardProps{
		Header:      e.label,
		Description: e.note,
		Icon:        vui.Icon(e.icon),
		Appearance:  vui.CardOutline,
		OnClick:     func() { g.selectPage(e.id) },
	}, nil)
	if grow {
		card.Style(s.Grow(1), s.MinWidth(0))
	} else {
		card.Style(s.Width(s.Fill))
	}
	if name != "" {
		card.Label(name)
	}
}
