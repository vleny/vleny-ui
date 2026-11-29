package vlenyui

import (
	"embed"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
)

//go:embed icons/*.svg
var iconFiles embed.FS

var (
	iconOnce sync.Once
	iconSet  map[string]*ui.SVG
)

// Icon returns an embedded Lucide icon by file name without the extension. The
// set is embedded, so a missing name is a programming error, not user input.
func Icon(name string) *ui.SVG {
	iconOnce.Do(func() {
		entries, err := iconFiles.ReadDir("icons")
		if err != nil {
			panic(err)
		}
		iconSet = make(map[string]*ui.SVG, len(entries))
		for _, entry := range entries {
			data, err := iconFiles.ReadFile("icons/" + entry.Name())
			if err != nil {
				panic(err)
			}
			iconSet[strings.TrimSuffix(entry.Name(), ".svg")] = ui.MustParseSVG(data)
		}
	})
	s, ok := iconSet[name]
	if !ok {
		panic("missing icon: " + name)
	}
	return s
}

// Lucide draws an embedded Lucide icon in a given color and size.
func Lucide(c *ui.Context, name string, size float32, col ui.Color) ui.Element {
	return ui.Icon(c, Icon(name)).Size(size, size).TextColor(col)
}
