package vlenyui

import (
	"embed"
	"sort"
	"strings"
	"sync"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

//go:embed icons/*.svg
var iconFiles embed.FS

var (
	iconOnce  sync.Once
	iconNames []string

	iconMu    sync.Mutex
	iconCache map[string]*ui.SVG
)

// loadIconNames records the embedded icon names in sorted order without
// reading or parsing any SVG. Parsing waits for the first use of each icon, so
// a program that draws a few icons does not pay for the whole set.
func loadIconNames() {
	iconOnce.Do(func() {
		entries, err := iconFiles.ReadDir("icons")
		if err != nil {
			panic(err)
		}
		iconNames = make([]string, 0, len(entries))
		for _, entry := range entries {
			iconNames = append(iconNames, strings.TrimSuffix(entry.Name(), ".svg"))
		}
		sort.Strings(iconNames)
		iconCache = make(map[string]*ui.SVG)
	})
}

// Icon returns an embedded Lucide icon by file name without the extension. The
// first call for a name parses its SVG and caches the result. The set is
// embedded, so a missing name is a programming error, not user input.
func Icon(name string) *ui.SVG {
	if !hasIcon(name) {
		panic("missing icon: " + name)
	}

	iconMu.Lock()
	defer iconMu.Unlock()
	if s, ok := iconCache[name]; ok {
		return s
	}
	data, err := iconFiles.ReadFile("icons/" + name + ".svg")
	if err != nil {
		panic(err)
	}
	s := ui.MustParseSVG(data)
	iconCache[name] = s
	return s
}

// hasIcon reports whether the embedded set has an icon called name.
func hasIcon(name string) bool {
	loadIconNames()
	i := sort.SearchStrings(iconNames, name)
	return i < len(iconNames) && iconNames[i] == name
}

// iconNamed returns the embedded icon called name, or nil when the set has no
// such name. A name that arrives with data, as a saved dock tab's does, may
// come from another build of the kit; the view draws it through this instead of
// Icon, which reports a missing name as a programming error. ui.Icon draws
// nothing for a nil SVG, so an unknown name costs the glyph, not the frame.
func iconNamed(name string) *ui.SVG {
	if name == "" || !hasIcon(name) {
		return nil
	}
	return Icon(name)
}

// IconNames returns every embedded icon name in sorted order, for a picker or a
// search field. The slice is a fresh copy, so changing it leaves the set alone.
func IconNames() []string {
	loadIconNames()
	return append([]string(nil), iconNames...)
}

// Lucide draws an embedded Lucide icon in a given color and size.
func Lucide(name string, size float32, col style.Color) ui.Element {
	return lucide(Icon(name), size, col)
}

// lucide draws an already looked up icon in a given color and size. A nil SVG
// draws nothing, so a view can pass the result of iconNamed.
func lucide(s *ui.SVG, size float32, col style.Color) ui.Element {
	if s == nil {
		return ui.Element{}
	}
	return ui.Icon(s).Style(style.Width(size), style.Height(size), style.TextColor(col))
}
