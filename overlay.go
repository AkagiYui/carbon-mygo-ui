package carbon

import (
	"github.com/AkagiYui/carbon-mygo-ui/icons"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ModalOptions configures a controlled dialog. Body runs on each opening.
// OnSubmit returns true to dismiss and false to keep the form open. Use
// CanSubmit for a reactive disabled state. Passive hides the action bar.
type ModalOptions struct {
	Title, Label, Description string
	SubmitText, CancelText    string
	Width                     float32
	Danger, Passive           bool
	DisableOutsideDismiss     bool
	Body                      func(*UI)
	CanSubmit                 func() bool
	OnSubmit                  func() bool
	OnCancel                  func()
}

// Modal registers a modal layer. Set open to true from any trigger. Escape,
// close, backdrop dismissal and Cancel are cancellation paths. Direct
// writes to open do not fire callbacks. Danger ignores outside presses.
func (c *UI) Modal(open *ui.Signal[bool], o ModalOptions) {
	viewport := ui.Current().Size()
	dialog := headless.Dialog(open, headless.DialogOptions{
		DisablePointerDismissal: o.Danger || o.DisableOutsideDismiss,
		OnOpenChange: func(next bool, d *headless.ChangeDetails) {
			if !next && o.OnCancel != nil {
				o.OnCancel()
			}
		},
	})
	dialog.Portal(func(back, panel ui.Element) {
		back.Style(s.Background(c.Overlay))
		panel.Style(s.Width(func() float32 { return min(or(o.Width, float32(512)), max(0, viewport.Get().Width-32)) }),
			s.MaxHeight(func() float32 { return max(0, viewport.Get().Height-32) }), s.Radius(0), s.Gap(0),
			s.Background(c.Layer().Surface), s.TextColor(c.TextPrimary), s.Padding(0))
		ui.Row().Style(keep, s.Align(s.Start), s.Gap(12), s.PaddingLeft(16)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.PaddingTop(16), s.Gap(4)).Children(func() {
				if o.Label != "" {
					ui.Text(o.Label).Style(Label01.Attr(), s.TextColor(c.TextSecondary))
				}
				dialog.Title(o.Title).Style(Heading03.Attr(), s.TextColor(c.TextPrimary))
			})
			c.quietAction(dialog.Close(c.Labels.Close), 40).Children(func() { glyph(icons.Close, 20) })
		})
		ui.Column().Style(s.Overflow(s.Scroll), s.MinHeight(0), s.Gap(16), s.Padding(16, 16, 40, 16)).Children(func() {
			if o.Description != "" {
				dialog.Description(o.Description).Style(Body01.Attr(), s.TextColor(c.TextPrimary))
			}
			if o.Body != nil {
				o.Body(c.Next())
			}
		})
		if o.Passive {
			return
		}
		ui.Row().Style(s.Gap(1), s.Width(s.Fill), keep).Children(func() {
			btnStyle := s.Of(s.Grow(1), s.Basis(0), s.MaxWidth(s.Fill), s.PaddingX(16), s.MinWidth(0), s.NoShrink(false))
			cancel := c.Button(or(o.CancelText, c.Labels.Cancel), ButtonOptions{Kind: Secondary, Size: XL}).Style(btnStyle).
				OnClick(func() { dialog.SetOpen(false) })
			kind := Primary
			if o.Danger {
				kind = Danger
				cancel.AutoFocus()
			}
			confirm := c.Button(or(o.SubmitText, c.Labels.Confirm), ButtonOptions{Kind: kind, Size: XL}).Style(btnStyle)
			if o.CanSubmit != nil {
				confirm.Disabled(func() bool { return !o.CanSubmit() })
			}
			confirm.OnClick(func() {
				if o.OnSubmit == nil || o.OnSubmit() {
					open.Set(false)
				}
			})
		})
	})
}

// MenuItem describes a single action. A divider may precede a destructive item.
type MenuItem struct {
	Label                     string
	Icon                      *ui.SVG
	Disabled, Danger, Divider bool
	OnClick                   func()
}

func (c *UI) menuPopup(menu *headless.MenuParts, items []MenuItem, align s.Alignment) {
	menu.Popup(func(panel ui.Element) {
		panel.Style(c.popupStyle(), s.Width(208))
		for _, item := range items {
			if item.Divider {
				c.Divider()
			}
			row := menu.Item(item.Label).Disabled(item.Disabled).Style(c.optionStyle(40), s.BorderWidth(0),
				s.Focused(s.Background(c.Layer().Hover), s.TextColor(c.TextPrimary)))
			if item.Danger {
				row.Style(s.TextColor(c.TextError), s.Hover(s.TextColor(c.TextOnColor), s.Background(c.ButtonDangerPrimary)),
					s.Focused(s.TextColor(c.TextOnColor), s.Background(c.ButtonDangerPrimary)))
			}
			row.Children(func() {
				ui.Text(item.Label).Style(s.SingleLine(true))
				if item.Icon != nil {
					glyph(item.Icon, 16)
				}
			})
			if item.OnClick != nil {
				row.OnClick(item.OnClick)
			}
		}
	}, ui.Placement{Side: ui.SideBottom, Align: align})
}

// OverflowMenu opens a compact action menu. Each item handles pointer,
// keyboard and screen-reader activation through MyGo's native menu base.
func (c *UI) OverflowMenu(label string, items []MenuItem) ui.Element {
	menu := headless.Menu(ui.NewSignal(false), or(label, c.Labels.More))
	c.quietAction(menu.Trigger, 40).Children(func() { glyph(icons.OverflowMenuVertical, 16) })
	c.menuPopup(menu, items, s.End)
	return menu.Trigger
}

// MenuButton opens a named menu aligned with the leading edge.
func (c *UI) MenuButton(label string, items []MenuItem, options ...ButtonOptions) ui.Element {
	o := one(options)
	open := ui.NewSignal(false)
	menu := headless.Menu(open, label)
	c.styleButton(menu.Trigger, o.Kind, o.Size.height(MD, SM, LG), s.Of(s.PaddingX(16), s.Gap(32))).
		Children(func() {
			ui.Text(label).Style(s.SingleLine(true))
			glyph(or(o.Icon, icons.ChevronDown), 16).Style(fast, s.When(open, s.Rotate(180)))
		})
	c.menuPopup(menu, items, s.Start)
	return menu.Trigger
}

// Toggletip is a keyboard-accessible contextual help popover.
func (c *UI) Toggletip(label, message string) ui.Element {
	pop := headless.Popover(ui.NewSignal(false), headless.PopoverOptions{Placement: ui.Placement{Side: ui.SideBottom, Offset: 6}})
	trigger := c.quietAction(pop.Trigger(label), 24).Children(func() { glyph(icons.Information, 16) })
	pop.Attach(trigger, func(panel ui.Element) {
		panel.Style(s.MaxWidth(288), s.Padding(16), s.Background(c.BackgroundInverse), s.Radius(0))
		ui.Text(message).Style(Body01.Attr(), s.TextColor(c.TextInverse))
	})
	return trigger
}
