package vlenyui

import (
	"embed"
	"sort"
	"strings"
	"sync"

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
	loadIconNames()
	if i := sort.SearchStrings(iconNames, name); i == len(iconNames) || iconNames[i] != name {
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

// IconNames returns every embedded icon name in sorted order, for a picker or a
// search field. The slice is a fresh copy, so changing it leaves the set alone.
func IconNames() []string {
	loadIconNames()
	return append([]string(nil), iconNames...)
}

// Lucide draws an embedded Lucide icon in a given color and size.
func Lucide(c *ui.Context, name string, size float32, col ui.Color) ui.Element {
	return ui.Icon(c, Icon(name)).Size(size, size).TextColor(col)
}
