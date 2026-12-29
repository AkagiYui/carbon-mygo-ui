// Command gallery opens the native component catalog. Use -png to render
// the same view to a reproducible image with the MyGo test host.
package main

import (
	"flag"
	"fmt"
	"image/png"
	"log"
	"os"
	"time"

	c "github.com/AkagiYui/carbon-mygo-ui"
	"github.com/AkagiYui/carbon-mygo-ui/fonts"
	"github.com/AkagiYui/carbon-mygo-ui/internal/gallery"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func main() {
	out := flag.String("png", "", "write a headless preview to this path and exit")
	theme := flag.String("theme", "white", "white, g10, g90, g100")
	page := flag.String("page", "overview", "initial page, e.g. overview, buttons, table, icons")
	width := flag.Int("width", 1360, "initial width")
	height := flag.Int("height", 920, "initial height")
	flag.Parse()
	modes := map[string]c.Theme{"white": c.White, "g10": c.Gray10, "g90": c.Gray90, "g100": c.Gray100}
	mode, ok := modes[*theme]
	if !ok || !gallery.HasPage(*page) || *width < 320 || *height < 240 || *width > 8192 || *height > 8192 {
		log.Fatal("invalid theme, page or window size")
	}
	if err := fonts.Register(); err != nil {
		log.Fatal(err)
	}
	view := func() { gallery.View(mode, *page) }
	if *out != "" {
		if err := preview(view, *width, *height, *out); err != nil {
			log.Fatal(err)
		}
		return
	}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{Title: "Carbon for MyGo", Width: *width, Height: *height, MinWidth: 360, MinHeight: 360, Content: ui.View(view)})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func preview(view func(), width, height int, path string) error {
	host := ui.NewTester(view, float32(width), float32(height))
	defer host.Close()
	host.SetReduceMotion(true)
	host.Advance(time.Second)
	if reads := host.Untracked(); len(reads) > 0 {
		return fmt.Errorf("untracked reads: %v", reads)
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(file, host.Image()); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}
