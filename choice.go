package carbon

import (
	"time"

	"github.com/AkagiYui/carbon-mygo-ui/icons"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Choice separates a stable value from the label displayed to the user.
type Choice[T comparable] struct {
	Value    T
	Label    string
	Disabled bool
}

// Checkbox binds directly to a boolean signal. Use OnChange for side effects.
func (c *UI) Checkbox(checked *ui.Signal[bool], label string) ui.Element {
	return c.check(headless.Checkbox(checked, label), label, checked.Get, nil)
}

// TriStateCheckbox supports an indeterminate (mixed) state, for instance
// when part of a collection is selected. Activating mixed checks the box.
func (c *UI) TriStateCheckbox(state *ui.Signal[ui.CheckState], label string) ui.Element {
	return c.check(headless.TriStateCheckbox(state, label), label,
		func() bool { return state.Get() == ui.CheckOn }, func() bool { return state.Get() == ui.CheckMixed })
}

func (c *UI) check(el ui.Element, label string, checked, mixed func() bool) ui.Element {
	return el.Group().FocusRingOffset(2).BaseStyle(rowLayout, controlMotion, keep, pointer, s.Width(s.Fit), s.Gap(8), s.MinHeight(24),
		s.Align(s.Center), s.TextColor(c.TextPrimary), s.Disabled(s.TextColor(c.TextDisabled))).Children(func() {
		filled := func() bool { return checked() || (mixed != nil && mixed()) }
		ui.Box().Style(keep, fast, s.Size(16), s.Radius(2), s.BorderWidth(1), s.BorderColor(c.IconPrimary),
			s.TextColor(c.TextInverse), s.Align(s.Center), s.Justify(s.Center),
			s.When(filled, s.Background(c.IconPrimary)),
			s.Disabled(s.BorderColor(c.IconDisabled)),
			s.When(filled, s.Disabled(s.Background(c.IconDisabled), s.BorderColor(s.Transparent))),
		).Children(func() {
			glyph(icons.Checkmark, 14).Hidden(func() bool { return !checked() })
			if mixed != nil {
				glyph(icons.Subtract, 14).Hidden(func() bool { return !mixed() })
			}
		})
		if label != "" {
			ui.Text(label).Style(Body01.Attr())
		}
	})
}

// RadioOptions chooses horizontal or vertical arrangement.
type RadioOptions struct{ Vertical bool }

// RadioGroup creates a group with a single tab stop and arrow selection.
func (c *UI) RadioGroup[T comparable](selected *ui.Signal[T], label string, choices []Choice[T], options ...RadioOptions) ui.Element {
	opts := one(options)
	group := headless.RadioGroup(selected, label, func(item func(T, string) ui.Element) {
		for _, choice := range choices {
			item(choice.Value, choice.Label).Disabled(choice.Disabled).FocusRingOffset(2).
				BaseStyle(rowLayout, controlMotion, keep, pointer, s.Gap(8), s.MinHeight(24), s.Width(s.Fit), s.TextColor(c.TextPrimary), s.Disabled(s.TextColor(c.TextDisabled))).
				Children(func() {
					ui.Box().Style(s.Size(20), keep, s.Radius(10), s.BorderColor(c.IconPrimary), s.BorderWidth(1),
						s.Disabled(s.BorderColor(c.IconDisabled)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						ui.Box().Style(s.Size(10), s.Radius(5), s.Background(c.IconPrimary), s.Disabled(s.Background(c.IconDisabled))).
							Hidden(func() bool { return selected.Get() != choice.Value })
					})
					ui.Text(choice.Label).Style(Body01.Attr())
				})
		}
	})
	if opts.Vertical {
		return group.BaseStyle(s.Direction(s.Vertical), s.Gap(8), s.Align(s.Start))
	}
	return group.BaseStyle(s.Direction(s.Horizontal), s.Gap(24), s.GapY(8), s.Wrap(true), s.Align(s.Center))
}

// ToggleOptions changes the text by the switch. If both strings are empty,
// the accessible label is also the visible text.
type ToggleOptions struct {
	Size      Size
	On, Off   string
	HideLabel bool
}

// Toggle provides a binary Carbon switch. The signal is the source of truth.
func (c *UI) Toggle(on *ui.Signal[bool], label string, options ...ToggleOptions) ui.Element {
	o := one(options)
	w, h, d := float32(48), float32(24), float32(18)
	if o.Size == SM || o.Size == XS {
		w, h, d = 32, 16, 10
	}
	return headless.Switch(on, label).FocusRingOffset(2).
		BaseStyle(rowLayout, controlMotion, pointer, keep, s.Width(s.Fit), s.MinHeight(24), s.Gap(8), s.TextColor(c.TextPrimary), s.Disabled(s.TextColor(c.TextDisabled))).
		Children(func() {
			ui.Row().Style(fast, keep, s.Width(w), s.Height(h), s.Radius(h/2), s.Background(c.ToggleOff), s.Padding(3),
				s.When(on, s.Background(c.SupportSuccess), s.Justify(s.End)), s.Disabled(s.Background(c.ButtonDisabled))).
				Children(func() {
					ui.Box().Style(s.Size(d), s.Radius(d/2), s.Background(c.IconOnColor),
						ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 110 * time.Millisecond, Ease: ui.CubicBezier(.2, 0, 1, .9)}, Position: true}))
				})
			if !o.HideLabel {
				ui.Text(func() string {
					if on.Get() {
						return or(o.On, label)
					}
					return or(o.Off, label)
				}).Style(BodyCompact01.Attr())
			}
		})
}
