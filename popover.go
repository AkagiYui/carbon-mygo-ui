package carbon

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PopoverOptions configures the popup. The content receives a new UI
// layer and a dismiss function that returns focus to the trigger.
type PopoverOptions struct {
	Button    ButtonOptions
	Width     float32
	Placement ui.Placement
	Modal     bool
}

// Popover creates a controlled button and its contextual panel.
func (c *UI) Popover(open *ui.Signal[bool], label string, body func(*UI, func()), options ...PopoverOptions) ui.Element {
	opts := one(options)
	pop, trigger := c.popover(open, label, body, opts, false)
	b := opts.Button
	c.styleButton(trigger, b.Kind, b.Size.height(MD, SM, LG), s.Of(s.Gap(16), s.PaddingX(16))).Checked(pop.Open())
	return trigger.Children(func() {
		ui.Text(label).Style(s.SingleLine(true))
		if b.Icon != nil {
			glyph(b.Icon, 16)
		}
	})
}

// AILabel marks AI-assisted content and explains its origin in a popover.
// The caller supplies the accessible label and the actual disclosure.
func (c *UI) AILabel(label string, body func(*UI, func())) ui.Element {
	_, trigger := c.popover(ui.NewSignal(false), label, body, PopoverOptions{}, true)
	return trigger.BaseStyle(buttonLayout, pointer, fast, HeadingCompact01.Attr(), s.Size(24), s.TextColor(c.TextPrimary),
		s.BorderWidth(1), s.BorderColor(c.BorderInverse), s.Background(s.Transparent),
		s.Hover(s.Background(c.AIAuraHoverBackground), s.BorderColor(c.AIBorderStrong)),
		s.Disabled(s.TextColor(c.TextDisabled), s.BorderColor(c.BorderDisabled))).Children(func() { ui.Text("AI") })
}

func (c *UI) popover(open *ui.Signal[bool], label string, body func(*UI, func()), o PopoverOptions, ai bool) (headless.PopoverParts, ui.Element) {
	if o.Placement == (ui.Placement{}) {
		o.Placement = ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 6}
	}
	pop := headless.Popover(open, headless.PopoverOptions{Modal: o.Modal, Placement: o.Placement})
	trigger := pop.Trigger(label)
	size := ui.Current().Size()
	pop.Attach(trigger, func(panel ui.Element) {
		panel.Label(label).Style(c.popupStyle(), s.Width(func() float32 { return min(or(o.Width, float32(320)), max(0, size.Get().Width-32)) }),
			s.MaxHeight(func() float32 { return max(0, size.Get().Height-32) }), s.Padding(16), s.Gap(12), s.Align(s.Start))
		next := c.Next()
		if ai {
			panel.Style(s.Background(c.AIPopoverBackground), s.BorderColor(c.AIBorderStrong), s.BorderWidth(1))
		}
		body(next, func() { pop.SetOpen(false); trigger.Focus() })
	})
	return pop, trigger
}
