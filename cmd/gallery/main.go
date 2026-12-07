// Command gallery tours every control in the Vleny UI kit: a window with the
// kit's page frame, a navigation pane and one page per control family.
//
//	go run ./cmd/gallery
//
// Pass -png to render one page to an image without opening a window, for a
// quick look from the terminal:
//
//	go run ./cmd/gallery -page data -png gallery-data.png
package main

import (
	"flag"
	"fmt"
	"image/png"
	"log"
	"os"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	demoui "github.com/vleny/vleny-ui/cmd/internal/demoui"
)

func main() {
	out := flag.String("png", "", "render one page to a PNG file and exit")
	page := flag.String("page", "overview", "page ID to open or render")
	width := flag.Int("w", 1280, "window width in DIPs")
	height := flag.Int("h", 860, "window height in DIPs")
	scale := flag.Int("scale", 1, "device pixels per DIP for -png")
	palette := flag.String("theme", "dark", "palette: dark or light")
	flag.Parse()

	g := newGallery()
	g.light.Set(*palette == "light")
	g.selectPage(*page)

	if *out != "" {
		if err := renderPNG(g, *width, *height, *scale, *out); err != nil {
			log.Fatal(err)
		}
		return
	}

	// The gallery's copy is Chinese throughout, including the strings MyGo
	// draws itself (dates, calendar weekdays). Declaring the language rather
	// than setting a locale keeps the choice from being saved as a user
	// preference in the app's data directory.
	mygo.App.SetLanguages("zh-Hans")
	mygo.App.WhenReady(func() {
		g.window = mygo.NewWindow(mygo.WindowOptions{
			Title:           "Vleny UI · 组件画廊",
			Width:           *width,
			Height:          *height,
			MinWidth:        900,
			MinHeight:       600,
			TitleBarStyle:   mygo.TitleBarHidden,
			BackgroundColor: demoui.HexColor(g.palette().Canvas),
			Content:         ui.View(g.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// renderPNG renders the gallery headlessly and writes one frame. The result is
// for a person to look at; it is not a pixel snapshot. scale sets the
// device pixels per DIP, so 2 writes a preview for a HiDPI page.
func renderPNG(g *gallery, width, height, scale int, path string) error {
	tt := ui.NewTester(g.view, float32(width), float32(height))
	if scale > 1 {
		tt.SetScale(float32(scale))
	}
	tt.SetLocale("zh-CN")
	tt.SetTitleBar(ui.TitleBar{Height: 35, Right: 140})
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	// Transitions settle over a few frames; the tester's clock stands still
	// unless advanced.
	for range 3 {
		tt.Advance(80 * time.Millisecond)
		tt.Frame()
	}

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := png.Encode(f, tt.Image()); err != nil {
		return err
	}
	fmt.Println(path)
	return nil
}
