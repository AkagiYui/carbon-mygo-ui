package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	c "github.com/AkagiYui/carbon-mygo-ui"
	"github.com/AkagiYui/carbon-mygo-ui/fonts"
	"github.com/AkagiYui/carbon-mygo-ui/internal/gallery"
)

func TestExportPNG(t *testing.T) {
	if err := fonts.Register(); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "preview.png")
	if err := preview(func() { gallery.View(c.Gray100, "overview") }, 640, 480, out); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	img, err := png.Decode(file)
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != 640 || b.Dy() != 480 {
		t.Fatal(b)
	}
}
