package carbon_test

import (
	"testing"
	"time"

	c "github.com/AkagiYui/carbon-mygo-ui"
	"github.com/AkagiYui/carbon-mygo-ui/icons"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Explicit app sizes take precedence over Carbon's default 320 DIP cap.
// The default must still apply to an unconstrained button beside them.
func TestButtonStyleOverrides(t *testing.T) {
	width := ui.NewSignal(float32(368))
	clicks := 0
	tt := mount(t, func(kit *c.UI) {
		kit.Button("This action has a long label to test the maximum width of a Carbon button")
		kit.Button("Save", c.ButtonOptions{Icon: icons.Add}).
			Style(s.Width(width), s.Height(56), s.Background(s.Hex("#7a29b0"))).
			OnClick(func() { clicks++ })
		kit.Button("Full").Style(s.Width(s.Fill))
		kit.MenuButton("Actions", nil).Style(s.Width(380))
		kit.Popover(ui.NewSignal(false), "Details", func(*c.UI, func()) {}).Style(s.Width(360))
		kit.IconButton("Settings", icons.Settings).Style(s.Size(28))
	})
	tt.SetReduceMotion(true)
	tt.Advance(time.Second)
	wantSize := func(name string, w, h float32) ui.Rect {
		t.Helper()
		r, ok := tt.Find(name)
		if !ok || r.W != w || r.H != h {
			t.Fatalf("%q has bounds %+v, want %.0f × %.0f", name, r, w, h)
		}
		return r
	}
	wantSize("This action has a long label to test the maximum width of a Carbon button", 320, 48)
	r := wantSize("Save", 368, 56)
	if pixel := tt.Image().RGBAAt(int(r.X)+6, int(r.Y)+6); pixel.R != 0x7a || pixel.G != 0x29 || pixel.B != 0xb0 {
		t.Fatalf("custom button color: %v", pixel)
	}
	wantSize("Full", 408, 48)
	wantSize("Actions", 380, 40)
	wantSize("Details", 360, 40)
	wantSize("Settings", 28, 28)
	width.Set(400)
	tt.Advance(time.Second)
	wantSize("Save", 400, 56)
	click(t, tt, "Save")
	if clicks != 1 {
		t.Fatal("custom styling broke activation")
	}
}

func TestFieldOverrideSurvivesValidation(t *testing.T) {
	errText := ui.NewSignal("")
	selection := ui.NewSignal(1)
	tt := mount(t, func(kit *c.UI) {
		kit.Select(selection, []c.Choice[int]{{Value: 1, Label: "One"}, {Value: 2, Label: "Two"}},
			c.FieldOptions{Label: "Pick", Error: errText.Get}).Style(s.Width(372), s.Height(56))
	})
	for _, msg := range []string{"", "Please choose Two", ""} {
		errText.Set(msg)
		tt.Advance(time.Second)
		a := access(t, tt, ui.RolePopUpButton, "Pick")
		if a.Invalid != (msg != "") || a.Bounds.W != 372 || a.Bounds.H != 56 {
			t.Fatalf("validation %q: %+v", msg, a)
		}
	}
	// Click the displayed value. The separate field label focuses the control.
	click(t, tt, "One")
	tt.Advance(time.Second)
	click(t, tt, "Two")
	if selection.Peek() != 2 {
		t.Fatalf("selection = %d", selection.Peek())
	}
}
