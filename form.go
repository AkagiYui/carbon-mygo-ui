package carbon

import (
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FormOptions describes a form and its action bar. CanSubmit and Busy are
// reactive. Set Busy while the application handles an asynchronous request.
type FormOptions struct {
	Label, SubmitText, CancelText string
	CanSubmit, Busy               func() bool
	Error                         func() string
	OnSubmit, OnCancel            func()
}

// Form creates a named form with a common submit function. Pass it to
// TextInput.OnSubmit so Enter and pointer activation take the same path.
// The application owns the values, errors and submission lifecycle.
func (c *UI) Form(o FormOptions, body func(submit func())) ui.Element {
	busy := func() bool { return o.Busy != nil && o.Busy() }
	blocked := func() bool { return busy() || o.OnSubmit == nil || (o.CanSubmit != nil && !o.CanSubmit()) }
	submit := func() {
		if !ui.Untrack(blocked) {
			o.OnSubmit()
		}
	}
	return headless.FormRoot(o.Label).BaseStyle(s.Width(s.Fill), s.Gap(24), keep).Children(func() {
		ui.Column().Disabled(busy).Style(s.Width(s.Fill), s.Gap(24)).Children(func() { body(submit) })
		if o.Error != nil {
			c.Text(o.Error).Role(ui.RoleAlert).Style(s.TextColor(c.TextError)).Hidden(func() bool { return o.Error() == "" })
		}
		if o.OnCancel == nil && o.OnSubmit == nil {
			return
		}
		ui.Row().Style(s.Align(s.Center), s.Gap(12), s.Wrap(true)).Children(func() {
			if o.OnCancel != nil {
				c.Button(or(o.CancelText, c.Labels.Cancel), ButtonOptions{Kind: Secondary}).Disabled(busy).OnClick(o.OnCancel)
			}
			if o.OnSubmit != nil {
				c.Button(or(o.SubmitText, c.Labels.Submit)).Disabled(blocked).OnClick(submit)
			}
			if o.Busy != nil {
				ui.Show(busy, func() { c.Loading(c.Labels.Loading, XS) })
			}
		})
	})
}

// Fieldset groups related controls with one visible legend and an accessible
// name. Calling Disabled on the returned container affects the whole group.
func (c *UI) Fieldset(legend string, body func()) ui.Element {
	set := headless.Fieldset(legend)
	return set.Root.BaseStyle(s.Width(s.Fill), s.Gap(12), keep).Children(func() {
		set.Legend().Style(Label01.Attr(), s.TextColor(c.TextSecondary), s.Disabled(s.TextColor(c.TextDisabled)))
		body()
	})
}
