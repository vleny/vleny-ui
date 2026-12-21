package vlenyui

import (
	"encoding/json"
	"errors"
	"fmt"
)

// DockWorkspaceVersion is the shape DockWorkspaceEncode writes and
// DockWorkspaceDecode brings a document up to.
const DockWorkspaceVersion = 1

// DockWindow is one window of a saved workspace: the dock layout it shows
// and the box it took on its screen.
type DockWindow struct {
	// ID names the window across restarts, so its layout comes back to it.
	// IDs are unique within a workspace; two windows sharing one are a
	// programming error.
	ID string `json:"id,omitempty"`
	// Layout is the window's dock layout; nil for a window without a dock.
	Layout *DockLayout `json:"layout,omitempty"`
	// X, Y, W and H are the window's box in screen DIPs, as the app's
	// window system reports it.
	X float32 `json:"x,omitempty"`
	Y float32 `json:"y,omitempty"`
	W float32 `json:"w,omitempty"`
	H float32 `json:"h,omitempty"`
	// Scale is the display scale the box was saved at, such as 1.5. Zero
	// means unknown. DockRecoverWorkspace uses it to keep the window's
	// physical size when it lands on a screen of another scale.
	Scale float32 `json:"scale,omitempty"`
}

// DockWorkspace is the windows of an app and their dock layouts, saved and
// restored as one document. It belongs to the caller like a DockLayout: the
// library does not create windows or place them, it only reads the boxes
// DockRecoverWorkspace is given.
type DockWorkspace struct {
	// Version is the schema version the workspace was saved at, zero for
	// one from before numbering.
	Version int          `json:"version,omitempty"`
	Windows []DockWindow `json:"windows,omitempty"`
}

// DockScreen is one screen's box in DIPs, as the app's window system
// reports it, for DockRecoverWorkspace.
type DockScreen struct {
	X, Y, W, H float32
	// Scale is the screen's DPI scale, such as 1.5; zero reads as 1.
	Scale float32
}

// dockRecoverInset is where a window whose screen is gone reopens on the
// first screen, from its corner.
const dockRecoverInset float32 = 40

// DockWorkspaceEncode marshals w, each layout at DockSchemaVersion. It
// reports the duplicate window IDs and the layout errors DockValidate
// reports, since a document that would not load again is not worth writing.
func DockWorkspaceEncode(w *DockWorkspace) ([]byte, error) {
	if w == nil {
		return nil, errors.New("vlenyui: DockWorkspaceEncode needs a non-nil workspace")
	}
	out := DockWorkspace{Version: DockWorkspaceVersion, Windows: make([]DockWindow, len(w.Windows))}
	seen := map[string]bool{}
	for i, win := range w.Windows {
		if win.ID != "" {
			if seen[win.ID] {
				return nil, fmt.Errorf("vlenyui: duplicate dock window ID %q", win.ID)
			}
			seen[win.ID] = true
		}
		c := win
		if win.Layout != nil {
			if err := DockValidate(win.Layout); err != nil {
				return nil, fmt.Errorf("vlenyui: dock window %q: %w", win.ID, err)
			}
			l := DockClone(win.Layout)
			dockNormalize(l)
			l.Version = DockSchemaVersion
			c.Layout = l
		}
		out.Windows[i] = c
	}
	return json.Marshal(out)
}

// DockWorkspaceDecode reads a document DockWorkspaceEncode wrote. m
// supplies the steps a window's layout older than DockSchemaVersion needs,
// as DockDecode does. A document newer than DockWorkspaceVersion is
// refused, so a newer build's windows never load half-known.
func DockWorkspaceDecode(data []byte, m DockMigrations) (*DockWorkspace, error) {
	var head struct {
		Version int `json:"version"`
	}
	if err := json.Unmarshal(data, &head); err != nil {
		return nil, fmt.Errorf("vlenyui: dock workspace: %w", err)
	}
	if head.Version > DockWorkspaceVersion {
		return nil, fmt.Errorf(
			"vlenyui: dock workspace needs version %d, newer than %d",
			head.Version, DockWorkspaceVersion)
	}
	var raw struct {
		Windows []struct {
			ID     string          `json:"id"`
			Layout json.RawMessage `json:"layout"`
			X      float32         `json:"x"`
			Y      float32         `json:"y"`
			W      float32         `json:"w"`
			H      float32         `json:"h"`
			Scale  float32         `json:"scale"`
		} `json:"windows"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("vlenyui: dock workspace: %w", err)
	}
	out := &DockWorkspace{Version: DockWorkspaceVersion}
	seen := map[string]bool{}
	for _, win := range raw.Windows {
		if win.ID != "" {
			if seen[win.ID] {
				return nil, fmt.Errorf("vlenyui: duplicate dock window ID %q", win.ID)
			}
			seen[win.ID] = true
		}
		w := DockWindow{ID: win.ID, X: win.X, Y: win.Y, W: win.W, H: win.H, Scale: win.Scale}
		if len(win.Layout) > 0 && string(win.Layout) != "null" {
			l, err := DockDecode(win.Layout, m)
			if err != nil {
				return nil, fmt.Errorf("vlenyui: dock window %q: %w", win.ID, err)
			}
			w.Layout = l
		}
		out.Windows = append(out.Windows, w)
	}
	return out, nil
}

// DockRecoverWorkspace pulls windows that no longer touch any screen back
// onto the first one, and keeps every box within the screen it lands on,
// for a monitor unplugged or a resolution changed since the save. screens
// are the screens the app sees now, in DIPs. It reports whether it moved
// or resized a window.
func DockRecoverWorkspace(w *DockWorkspace, screens []DockScreen) bool {
	if w == nil || len(screens) == 0 {
		return false
	}
	changed := false
	for i := range w.Windows {
		win := &w.Windows[i]
		if win.W <= 0 || win.H <= 0 {
			continue
		}
		s := dockScreenMostOverlapped(*win, screens)
		if s == nil {
			s = &screens[0]
			win.X, win.Y = s.X+dockRecoverInset, s.Y+dockRecoverInset
			changed = true
		}
		// A screen of another scale keeps the window's physical size: the
		// DIP box shrinks as the scale grows. A box saved without a scale
		// cannot be converted, so it only records the screen it lands on.
		sScale := s.Scale
		if sScale <= 0 {
			sScale = 1
		}
		if (win.Scale != 0 || s.Scale > 0) && win.Scale != sScale {
			if win.Scale > 0 && win.W > 0 && win.H > 0 {
				f := win.Scale / sScale
				win.W *= f
				win.H *= f
				changed = true
			}
			win.Scale = sScale
			changed = true
		}
		if win.W > s.W {
			win.W, changed = s.W, true
		}
		if win.H > s.H {
			win.H, changed = s.H, true
		}
		if win.X+win.W > s.X+s.W {
			win.X, changed = s.X+s.W-win.W, true
		}
		if win.Y+win.H > s.Y+s.H {
			win.Y, changed = s.Y+s.H-win.H, true
		}
		if win.X < s.X {
			win.X, changed = s.X, true
		}
		if win.Y < s.Y {
			win.Y, changed = s.Y, true
		}
	}
	return changed
}

// dockScreenMostOverlapped returns the screen a window's box overlaps most,
// nil when it touches none.
func dockScreenMostOverlapped(w DockWindow, screens []DockScreen) *DockScreen {
	var best *DockScreen
	var bestArea float32
	for i := range screens {
		s := &screens[i]
		x := max(w.X, s.X)
		y := max(w.Y, s.Y)
		r := min(w.X+w.W, s.X+s.W)
		b := min(w.Y+w.H, s.Y+s.H)
		if r <= x || b <= y {
			continue
		}
		if area := (r - x) * (b - y); area > bestArea {
			best, bestArea = s, area
		}
	}
	return best
}
