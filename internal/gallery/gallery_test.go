package gallery

import (
	"strings"
	"testing"
	"time"

	c "github.com/AkagiYui/carbon-mygo-ui"
	"github.com/AkagiYui/carbon-mygo-ui/fonts"
	"github.com/egoist/mygo/ui"
)

func render(t *testing.T, id string, width float32, theme c.Theme) *ui.Tester {
	t.Helper()
	if err := fonts.Register(); err != nil {
		t.Fatal(err)
	}
	host := ui.NewTester(func() { View(theme, id) }, width, 960)
	t.Cleanup(func() {
		if u := host.Untracked(); len(u) > 0 {
			t.Errorf("untracked: %v", u)
		}
		if writes := host.OwnedWrites(); len(writes) > 0 {
			t.Errorf("owned writes: %v", writes)
		}
		host.Close()
	})
	host.SetReduceMotion(true)
	host.Advance(time.Second)
	return host
}

func click(t *testing.T, host *ui.Tester, label string) {
	t.Helper()
	if err := host.Click(label); err != nil {
		t.Fatal(err)
	}
	host.Advance(300 * time.Millisecond)
}

func TestCatalogPages(t *testing.T) {
	for _, p := range pages {
		t.Run(p.Value, func(t *testing.T) {
			h := render(t, p.Value, 1320, c.White)
			if !h.HasExactText(p.Label) {
				t.Errorf("missing %q", p.Label)
			}
			if _, found := h.AccessByRole(ui.RoleMain, "Catalog"); !found {
				t.Fatal("missing main landmark")
			}
			if entries, ok := demos[p.Value]; ok {
				for _, e := range entries {
					if !strings.Contains(e.source(), "func "+e.name+"(") {
						t.Fatalf("missing code: %s", e.name)
					}
				}
				click(t, h, "View code")
				if !h.HasText("func " + entries[0].name + "(") {
					t.Fatal("source was not expanded")
				}
				click(t, h, "Hide code")
			}
			click(t, h, "Gray 100")
			h.Resize(390, 840)
			h.Advance(time.Second)
			if h.Image().RGBAAt(1, 51).R != 22 {
				t.Error("dark mode did not apply")
			}
		})
	}
}

func TestOverviewAndSelection(t *testing.T) {
	h := render(t, "overview", 1360, c.White)
	click(t, h, "Service name")
	h.Type("example-api")
	click(t, h, "Running")
	click(t, h, "Gray 90")
	click(t, h, "Add service")
	if !h.HasText("example-api") {
		t.Error("theme change lost draft")
	}
	click(t, h, "Add")
	if !h.HasExactText("Service added") {
		t.Fatal("did not submit")
	}
	click(t, h, "Search services")
	h.Type("example-api")
	if !h.HasExactText("Stopped") || h.HasExactText("api-gateway") {
		t.Fatal("unexpected matching service")
	}
	click(t, h, "Select row example-api")
	click(t, h, "Delete (1)")
	click(t, h, "Cancel")
	click(t, h, "Delete (1)")
	click(t, h, "Delete")
	if !h.HasExactText("No matching services") {
		t.Fatal("did not remove selection")
	}
	click(t, h, "Clear")
	if !h.HasExactText("api-gateway") {
		t.Error("did not return to full table")
	}
}

func TestNarrowCatalog(t *testing.T) {
	h := render(t, "overview", 390, c.Gray10)
	for _, w := range []float32{320, 390, 600, 768, 860, 1024, 1360} {
		h.Resize(w, 960)
		h.Advance(time.Second)
		for _, name := range []string{"View Buttons", "View Form controls", "Zebra rows", "View Data table", "Browse icons", "Add service"} {
			r, ok := h.Find(name)
			if !ok || r.X < 0 || r.X+r.W > w+1 {
				t.Errorf("at %.0f: %q %+v", w, name, r)
			}
		}
	}
	h.Resize(390, 960)
	h.Advance(time.Second)
	click(t, h, "Toggle navigation")
	click(t, h, "Filter navigation")
	h.Type("icons")
	click(t, h, "Icons")
	if !h.HasText("Choose an icon") {
		t.Fatal("drawer did not navigate")
	}
	click(t, h, "Search icons")
	h.Type("ChevronDown")
	click(t, h, "ChevronDown")
	if h.Clipboard() != "icons.ChevronDown" {
		t.Errorf("icon clipboard %q", h.Clipboard())
	}
}
