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
	iconSet   map[string]*ui.SVG
	iconNames []string
)

// loadIcons parses the embedded set once and records its names in sorted
// order.
func loadIcons() {
	iconOnce.Do(func() {
		entries, err := iconFiles.ReadDir("icons")
		if err != nil {
			panic(err)
		}
		iconSet = make(map[string]*ui.SVG, len(entries))
		iconNames = make([]string, 0, len(entries))
		for _, entry := range entries {
			data, err := iconFiles.ReadFile("icons/" + entry.Name())
			if err != nil {
				panic(err)
			}
			name := strings.TrimSuffix(entry.Name(), ".svg")
			iconSet[name] = ui.MustParseSVG(data)
			iconNames = append(iconNames, name)
		}
		sort.Strings(iconNames)
	})
}

// Icon returns an embedded Lucide icon by file name without the extension. The
// set is embedded, so a missing name is a programming error, not user input.
func Icon(name string) *ui.SVG {
	loadIcons()
	s, ok := iconSet[name]
	if !ok {
		panic("missing icon: " + name)
	}
	return s
}

// IconNames returns every embedded icon name in sorted order, for a picker or a
// search field. The slice is a fresh copy, so changing it leaves the set alone.
func IconNames() []string {
	loadIcons()
	return append([]string(nil), iconNames...)
}

// Lucide draws an embedded Lucide icon in a given color and size.
func Lucide(c *ui.Context, name string, size float32, col ui.Color) ui.Element {
	return ui.Icon(c, Icon(name)).Size(size, size).TextColor(col)
}
