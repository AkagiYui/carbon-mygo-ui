package main

import (
	"testing"
	"time"

	"github.com/AkagiYui/carbon-mygo-ui/fonts"
	"github.com/egoist/mygo/ui"
)

func TestPreview(t *testing.T) {
	if err := fonts.Register(); err != nil {
		t.Fatal(err)
	}
	host := ui.NewTester(view, 480, 412)
	defer host.Close()
	if b, ok := host.AccessByRole(ui.RoleButton, "更新预览"); !ok || !b.Disabled {
		t.Fatal("initial submit state")
	}
	if err := host.Click("项目名称"); err != nil {
		t.Fatal(err)
	}
	host.Type("北极星")
	host.Key(0, ui.KeyEnter)
	if !host.HasExactText("北极星  ·  私有") {
		t.Fatal("private preview")
	}
	host.Advance(10 * time.Second)
	if err := host.Click("私有访问"); err != nil {
		t.Fatal(err)
	}
	if err := host.Click("更新预览"); err != nil {
		t.Fatal(err)
	}
	if !host.HasExactText("北极星  ·  公开") {
		t.Fatal("public preview")
	}
	host.SetDark(true)
	host.Resize(340, 380)
	host.Advance(10 * time.Second)
	if r, ok := host.Find("北极星  ·  公开"); !ok || r.Y+r.H > 380 {
		t.Fatalf("small window %+v", r)
	}
}
