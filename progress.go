package carbon

import (
	"github.com/AkagiYui/carbon-mygo-ui/icons"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Step is one stage of a progress indicator. An invalid stage has an error
// marker even after the user moves forward.
type Step struct {
	Label, Description string
	Invalid, Disabled  bool
}

// ProgressIndicatorOptions permits going back or jumping to a stage. The
// application decides whether to accept a jump and update the current index.
type ProgressIndicatorOptions struct {
	Vertical bool
	OnSelect func(index int)
}

// ProgressIndicator presents a zero-based step index. An index equal to
// len(steps) means all steps are complete.
func (c *UI) ProgressIndicator(current ui.Reader[int], label string, steps []Step, options ...ProgressIndicatorOptions) ui.Element {
	opts := one(options)
	root := ui.Row().Role(ui.RoleList).Label(label).BaseStyle(s.Direction(s.Horizontal), keep, s.Width(s.Fill), s.Align(s.Stretch), s.Overflow(s.ScrollX))
	if opts.Vertical {
		root.Style(s.Direction(s.Vertical), s.Overflow(s.Clip))
	}
	return root.Children(func() {
		for i, step := range steps {
			active := func() bool { return current.Get() == i }
			done := func() bool { return current.Get() > i }
			upcoming := func() bool { return current.Get() < i }
			slot := ui.Column().Role(ui.RoleListItem).Label(step.Label).Style(s.MinWidth(128), s.Grow(1), s.Basis(0), s.BorderWidth(2, 0, 0, 0),
				s.BorderColor(c.Layer().Border), s.When(func() bool { return current.Get() >= i }, s.BorderColor(c.Interactive)),
				s.When(step.Invalid, s.BorderColor(c.SupportError)), s.When(step.Disabled, s.BorderColor(c.BorderDisabled)))
			if opts.Vertical {
				slot.Style(s.BorderWidth(0, 0, 0, 2), s.MinHeight(64), s.Grow(0), s.Basis(s.Auto))
			}
			ui.Effect(func() {
				if active() {
					slot.Current(ui.CurrentStep)
				} else {
					slot.Current(ui.CurrentNone)
				}
			})
			slot.Children(func() {
				var row ui.Element
				if opts.OnSelect != nil {
					row = headless.Button(step.Label).OnClick(func() { opts.OnSelect(i) }).Style(pointer, s.Hover(s.Background(c.BackgroundHover)))
				} else {
					row = ui.Row()
				}
				row.Disabled(step.Disabled).Style(s.Width(s.Fill), s.Align(s.Start), s.Justify(s.Start), s.Padding(12, 12, 16, 0), s.Gap(8),
					s.When(opts.Vertical, s.PaddingLeft(16))).Children(func() {
					icon := ui.Box().Style(s.Size(16), keep, s.MarginTop(2), s.Align(s.Center), s.Justify(s.Center),
						s.TextColor(c.Interactive), s.Disabled(s.TextColor(c.IconDisabled)))
					icon.Children(func() {
						if step.Invalid {
							glyph(icons.WarningFilled, 16).Style(s.TextColor(c.SupportError), s.Disabled(s.TextColor(c.IconDisabled)))
							return
						}
						glyph(icons.CheckmarkOutline, 16).Hidden(func() bool { return !done() })
						ui.Box().Style(s.Size(16), s.Radius(8), s.BorderWidth(1), s.BorderColor(c.IconSecondary),
							s.When(active, s.BorderWidth(5), s.BorderColor(c.Interactive)), s.Disabled(s.BorderColor(c.IconDisabled))).Hidden(done)
					})
					ui.Column().Style(s.Gap(4), s.MinWidth(0)).Children(func() {
						c.Text(step.Label).Style(s.When(active, s.FontWeight(s.Semibold)), s.When(upcoming, s.TextColor(c.TextSecondary)),
							s.When(step.Invalid, s.TextColor(c.TextError)), s.Disabled(s.TextColor(c.TextDisabled)))
						if step.Description != "" {
							c.Text(step.Description, Label01).Style(s.TextColor(c.TextSecondary), s.Disabled(s.TextColor(c.TextDisabled)))
						}
					})
				})
			})
		}
	})
}

// InlineLoading shows a compact busy state. Change status from Info to
// Success or Error to replace the spinner without moving adjacent content.
func (c *UI) InlineLoading[V ui.StringValue](label V, status ui.Reader[Kind]) ui.Element {
	return ui.Row().Role(ui.RoleStatus).Label(label).BaseStyle(rowLayout, s.Gap(8), s.MinHeight(24), keep).Children(func() {
		ui.DynamicOn(status.Get, func(kind Kind) {
			if kind == Info || kind == "" {
				c.Loading(c.Labels.Loading, XS).AccessHidden(true)
				return
			}
			icon, color, _ := c.status(kind)
			glyph(icon, 16).Style(s.TextColor(color))
		})
		c.Text(label, BodyCompact01).Style(s.TextColor(c.TextSecondary))
	})
}
