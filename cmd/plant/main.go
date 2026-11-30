// Command plant is a hands-on HMI demonstration for the industrial controls.
//
// It simulates an R-101 reactor unit: a scan loop publishes readings into
// bind tags, the screens read snapshots, and setpoints travel back through the
// same tags. The program owns the plant model, the alarms and the screens;
// the kit only supplies tokens and controls. It is not part of the library API.
//
//	go run ./cmd/plant
//
// Render one screen to a PNG without opening a window:
//
//	go run ./cmd/plant -page trends -png plant-trends.png
package main

import (
	"flag"
	"fmt"
	"image/png"
	"log"
	"os"
	"time"

	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/egoist/mygo/ui"

	"github.com/vleny/vleny-ui/theme"
)

func main() {
	out := flag.String("png", "", "render one screen to a PNG file and exit")
	page := flag.String("page", "overview", "screen to open or render")
	width := flag.Int("w", 1360, "window width in DIPs")
	height := flag.Int("h", 900, "window height in DIPs")
	flag.Parse()

	a := newApp()
	a.selectPage(*page)

	if *out != "" {
		if err := renderPNG(a, *width, *height, *out); err != nil {
			log.Fatal(err)
		}
		return
	}

	mygo.App.SetLanguages("zh-Hans")
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:           "Vleny HMI · R-101 反应釜单元",
			Width:           *width,
			Height:          *height,
			MinWidth:        900,
			MinHeight:       620,
			TitleBarStyle:   mygo.TitleBarHidden,
			BackgroundColor: hexColor(theme.Dark().Canvas),
			Content:         ui.View(a.view),
		})
		// The scan loop is the demo's adapter: it owns the simulated device
		// and wakes the interface after each publish. It stops when the
		// process exits, together with the window.
		a.m.Start()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// renderPNG renders one screen headlessly. The result is for a person to look
// at; it is not a pixel snapshot (L-009).
func renderPNG(a *app, width, height int, path string) error {
	tt := ui.NewTester(a.view, width, height)
	tt.SetLocale("zh-CN")
	tt.SetTitleBar(ui.TitleBar{Height: 35, Right: 140})
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, TextScale: 1})
	tt.Frame()
	// Let the gauge needles and row fills settle; the tester's clock stands
	// still unless advanced.
	for range 4 {
		tt.Advance(120 * time.Millisecond)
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

// hexColor writes a token color the way the palette sheet labels it. A
// translucent fill keeps its alpha.
func hexColor(c ui.Color) string {
	if c.A == 255 {
		return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B)
	}
	return fmt.Sprintf("#%02X%02X%02X%02X", c.R, c.G, c.B, c.A)
}
