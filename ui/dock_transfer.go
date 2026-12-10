package vlenyui

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
)

// dockTransferFormat is the representation a tab drag carries out of its
// window. It is this kit's own, and no other app reads it.
const dockTransferFormat transfer.Format = "application/x-vlenyui-dock-tab+json"

// dockTransferToken names this process. A dock takes a payload only when
// the token matches, so a drag from another build or another app of the
// same name is left alone.
var dockTransferToken = dockTransferID()

// dockTransferPayload is what a drag of tabs carries to another window.
type dockTransferPayload struct {
	Token string    `json:"token"`
	Drag  string    `json:"drag"`
	Tabs  []DockTab `json:"tabs"`
}

// dockTransferID returns a random name for this process or one drag.
func dockTransferID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err == nil {
		return hex.EncodeToString(b[:])
	}
	// Entropy is a system service; a drag still needs a name without it.
	return fmt.Sprintf("%x", time.Now().UnixNano())
}

// dockTaken names the drags a dock of this process took, by the ID in the
// payload they carried, so the window they came from takes the tabs out.
// The source entry is removed once it asks, so the map holds no history.
var dockTaken = struct {
	sync.Mutex
	ids map[string]bool
}{ids: map[string]bool{}}

// dockNoteTaken records that a dock took drag id.
func dockNoteTaken(id string) {
	if id == "" {
		return
	}
	dockTaken.Lock()
	dockTaken.ids[id] = true
	dockTaken.Unlock()
}

// dockTake reports whether a dock took drag id, and forgets it.
func dockTake(id string) bool {
	if id == "" {
		return false
	}
	dockTaken.Lock()
	defer dockTaken.Unlock()
	took := dockTaken.ids[id]
	delete(dockTaken.ids, id)
	return took
}

// withTabData makes a drag of tabs start the system's drag too, so a dock
// in another window takes it; the drag keeps its value for this window's
// elements. It does nothing unless the dock takes part in cross-window
// drags and every tab has an ID, since another window names a tab by ID.
func (s *dockRenderState) withTabData(el ui.Element, d dockDrag, tabs []DockTab) ui.Element {
	if !s.props.CrossWindow || len(tabs) == 0 {
		return el
	}
	for _, t := range tabs {
		if t.ID == "" {
			return el
		}
	}
	return el.DragDataFrom(func() transfer.Data {
		return s.tabTransfer(d)
	}, transfer.DragOptions{
		Operations: transfer.Move,
		Done:       func(r transfer.Result) { s.dragLeft(d, r) },
	})
}

// tabTransfer returns what a drag of d carries out of the window: the tabs
// as the drag started, under this process's token and the drag's name.
func (s *dockRenderState) tabTransfer(d dockDrag) transfer.Data {
	sess := d.session
	if sess == nil {
		return transfer.Data{}
	}
	tabs := sess.tabs
	if len(tabs) == 0 {
		tabs = d.tabs()
	}
	if sess.dragID == "" {
		sess.dragID = dockTransferID()
	}
	b, err := json.Marshal(dockTransferPayload{
		Token: dockTransferToken, Drag: sess.dragID, Tabs: tabs,
	})
	if err != nil {
		return transfer.Data{}
	}
	return transfer.New(transfer.NewItem(transfer.Bytes(dockTransferFormat, b)))
}

// dragLeft takes the tabs of a drag out of this dock after the system's
// drag ends. A drop this dock took moved them already; a drop no dock took
// is reported to OnTearOff when the drag was let go rather than given up.
func (s *dockRenderState) dragLeft(d dockDrag, r transfer.Result) {
	sess := d.session
	if sess == nil || sess.moved {
		return
	}
	if r.Operation != transfer.Move || !dockTake(sess.dragID) {
		if r.Canceled && !r.Escaped && s.props.OnTearOff != nil && len(sess.tabs) > 0 {
			s.props.OnTearOff(sess.tabs, ui.Point{X: float32(r.Point.X), Y: float32(r.Point.Y)})
		}
		return
	}
	removed := false
	for _, id := range sess.tabIDs {
		if DockRemoveTab(s.layout, id) {
			removed = true
		}
	}
	if !removed {
		return
	}
	// The drag did take the tabs, so it ends as dropped rather than
	// cancelled.
	for _, ident := range sess.ids {
		s.dragDropped[ident] = true
	}
	s.changed = true
	s.bump()
}

// dockDataOptions is what a dock element takes from another window.
func dockDataOptions() transfer.DropOptions {
	return transfer.DropOptions{
		Formats:    []transfer.Format{dockTransferFormat},
		Operations: transfer.Move,
	}
}

// readTabPayload reads what a drop carries, and reports whether it came
// from a dock of this process.
func readTabPayload(drop transfer.Drop) (dockTransferPayload, bool) {
	b, err := drop.Data.Read(dockTransferFormat)
	if err != nil {
		return dockTransferPayload{}, false
	}
	var p dockTransferPayload
	if json.Unmarshal(b, &p) != nil || p.Drag == "" || p.Token != dockTransferToken {
		return dockTransferPayload{}, false
	}
	return p, true
}

// adopt takes a drag from a dock of another window into host. It reports
// whether this dock took it.
func (s *dockRenderState) adopt(host dockHost, v dockDrag, zone dockZone, at int) bool {
	sess := v.session
	if sess == nil || s.layout == nil {
		return false
	}
	return s.adoptTabs(sess.tabs, sess.dragID, dockTargetFor(host, zone, at), func(tabs []DockTab) {
		s.queue(dockAction{kind: dockActAdopt, host: host, tabs: tabs, zone: zone, at: at})
	})
}

// adoptRoot takes a drag from a dock of another window into an empty
// layout, starting its tree.
func (s *dockRenderState) adoptRoot(v dockDrag) bool {
	sess := v.session
	if sess == nil || s.layout == nil {
		return false
	}
	return s.adoptTabs(sess.tabs, sess.dragID, DockDropTarget{}, func(tabs []DockTab) {
		s.queue(dockAction{kind: dockActAdoptRoot, tabs: tabs})
	})
}

// adoptData takes a drop of another window's tab data, which carries no
// value of this process, at the end of host.
func (s *dockRenderState) adoptData(host dockHost, drop transfer.Drop, zone dockZone, at int) bool {
	p, ok := readTabPayload(drop)
	if !ok {
		return false
	}
	return s.adoptTabs(p.Tabs, p.Drag, dockTargetFor(host, zone, at), func(tabs []DockTab) {
		s.queue(dockAction{kind: dockActAdopt, host: host, tabs: tabs, zone: zone, at: at})
	})
}

// adoptDataRoot is adoptData for a layout with no tree.
func (s *dockRenderState) adoptDataRoot(drop transfer.Drop) bool {
	p, ok := readTabPayload(drop)
	if !ok {
		return false
	}
	return s.adoptTabs(p.Tabs, p.Drag, DockDropTarget{}, func(tabs []DockTab) {
		s.queue(dockAction{kind: dockActAdoptRoot, tabs: tabs})
	})
}

// adoptTabs checks a drag from another window and runs take with its tabs.
func (s *dockRenderState) adoptTabs(tabs []DockTab, drag string, target DockDropTarget, take func([]DockTab)) bool {
	if !s.adoptOK(tabs, target) {
		return false
	}
	dockNoteTaken(drag)
	take(tabs)
	return true
}

// adoptOK reports whether this dock may take tabs from another window: the
// dock is open, every tab is enabled and named by an ID this layout does not
// hold yet, and DropAllowed agrees. A protected tabset takes a join, not a
// split.
func (s *dockRenderState) adoptOK(tabs []DockTab, target DockDropTarget) bool {
	if len(tabs) == 0 || s.props.Locked {
		return false
	}
	if target.Node != nil && target.Node.Protected && target.Split {
		return false
	}
	for _, t := range tabs {
		if t.ID == "" || t.Disabled || dockHasTab(s.layout, t.ID) {
			return false
		}
		if s.props.DropAllowed != nil && !s.props.DropAllowed(t, target) {
			return false
		}
	}
	return true
}

// foreignOK reports whether a drag from another window would land on
// target, for the preview a drag draws while it is still over the dock.
func (s *dockRenderState) foreignOK(v dockDrag, target DockDropTarget) bool {
	return v.session != nil && s.adoptOK(v.session.tabs, target)
}

// overOK reports whether v would land on target: a drag of this dock
// follows its own rules, one of another window the adoption rules.
func (s *dockRenderState) overOK(v dockDrag, target DockDropTarget) bool {
	if v.owner != nil && v.owner != s {
		return s.foreignOK(v, target)
	}
	return s.allowsDrop(v, target)
}

// foreignDrag reports whether v comes from a dock of another window. A
// drop in this dock is marked taken, so the source keeps the tabs it
// already placed.
func (s *dockRenderState) foreignDrag(v dockDrag) bool {
	if v.owner != nil && v.owner != s {
		return true
	}
	if v.session != nil {
		v.session.moved = true
	}
	return false
}

// dockHasTab reports whether the layout holds the tab with id.
func dockHasTab(l *DockLayout, id string) bool {
	if l == nil || id == "" {
		return false
	}
	var walk func(*DockNode) bool
	walk = func(n *DockNode) bool {
		if n == nil {
			return false
		}
		if n.Type != DockSplitNode {
			return dockTabIndex(n.Tabs, id) >= 0
		}
		return walk(n.First) || walk(n.Second)
	}
	if walk(l.Root) {
		return true
	}
	for _, b := range l.Borders {
		if dockTabIndex(b.Tabs, id) >= 0 {
			return true
		}
		for _, g := range b.Groups {
			if dockTabIndex(g.Tabs, id) >= 0 {
				return true
			}
		}
	}
	for _, f := range l.Floating {
		if dockTabIndex(f.Tabs, id) >= 0 {
			return true
		}
	}
	return false
}
