package carbon

import (
	"strings"

	"github.com/AkagiYui/carbon-mygo-ui/icons"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func choiceLabels[T comparable](choices []Choice[T]) map[T]string {
	labels := make(map[T]string, len(choices))
	for _, choice := range choices {
		if _, exists := labels[choice.Value]; exists {
			panic("carbon: duplicate choice value")
		}
		labels[choice.Value] = choice.Label
	}
	return labels
}

func (c *UI) popupStyle() s.Attr {
	return s.Of(s.Background(c.Layer().Surface), s.MaxHeight(288), s.Overflow(s.Scroll), s.Radius(0),
		s.Shadow(s.BoxShadow{Y: 2, Blur: 6, Color: c.Shadow}), s.Gap(0), s.Padding(0))
}

func (c *UI) optionStyle(h float32) s.Attr {
	l := c.Layer()
	return s.Of(pointer, fast, keep, BodyCompact01.Attr(), s.Width(s.Fill), s.Height(h), s.PaddingX(16), s.Gap(12),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.SpaceBetween),
		s.TextColor(c.TextSecondary), s.BorderWidth(0, 0, 1, 0), s.BorderColor(c.Next().Layer().Border),
		s.Hover(s.Background(l.Hover), s.TextColor(c.TextPrimary)),
		s.Checked(s.Background(l.Selected), s.TextColor(c.TextPrimary)),
		s.Pressed(s.Background(l.Active)), s.Disabled(s.TextColor(c.TextDisabled), s.Background(s.Transparent)))
}

// Select opens a keyboard-navigable list. Zero is a valid value. Use a
// value not present in choices to display the placeholder.
func (c *UI) Select[T comparable](selected *ui.Signal[T], choices []Choice[T], o FieldOptions) ui.Element {
	labels := choiceLabels(choices)
	return c.dropdown(choices, o, func() string { return labels[selected.Get()] }, func() *headless.SelectParts[T] {
		return headless.Select(selected, nil)
	})
}

// MultiSelect stays open between picks. Use ui.NewSignalFunc to create
// the slice signal. The caller can also replace the selection at any time.
func (c *UI) MultiSelect[T comparable](selected *ui.Signal[[]T], choices []Choice[T], o FieldOptions) ui.Element {
	labels := choiceLabels(choices)
	return c.dropdown(choices, o, func() string {
		names := make([]string, 0, len(selected.Get()))
		for _, v := range selected.Get() {
			if name, ok := labels[v]; ok {
				names = append(names, name)
			}
		}
		return strings.Join(names, ", ")
	}, func() *headless.SelectParts[T] { return headless.SelectMultiple(selected) })
}

func (c *UI) dropdown[T comparable](choices []Choice[T], o FieldOptions, display func() string, makeParts func() *headless.SelectParts[T]) ui.Element {
	return c.field(o, func() ui.Element {
		summary := ui.NewMemo(display)
		var part *headless.SelectParts[T]
		var trigger ui.Element
		if o.ReadOnly {
			trigger = ui.Row().Focusable().Role(ui.RoleComboBox).ReadOnly(true)
		} else {
			part = makeParts()
			trigger = part.Trigger
		}
		trigger.BaseStyle(rowLayout, c.fieldFrame(o), s.PaddingX(16), s.Justify(s.SpaceBetween), s.Gap(8),
			s.When(!o.ReadOnly, controlMotion, pointer, s.Hover(s.Background(c.Layer().FieldHover))),
			s.TextColor(c.IconPrimary), s.Disabled(s.TextColor(c.IconDisabled))).Style(c.fieldError(o)).
			FocusRing(false).Value(summary).Children(func() {
			ui.Text(func() string { return or(summary.Get(), o.Placeholder) }).Style(BodyCompact01.Attr(), s.SingleLine(true), s.Grow(1),
				s.TextColor(c.TextPrimary), s.When(func() bool { return summary.Get() == "" }, s.TextColor(c.TextSecondary)), s.Disabled(s.TextColor(c.TextDisabled)))
			c.fieldIndicator(o)
			if part != nil {
				glyph(icons.ChevronDown, 16).Style(fast, s.When(part.Open, s.Rotate(180)))
			}
		})
		if part != nil {
			part.Popup(func(panel ui.Element) {
				panel.Style(c.popupStyle())
				for _, choice := range choices {
					part.Item(choice.Value, choice.Label).Disabled(choice.Disabled).Style(c.optionStyle(o.height())).
						Children(func() {
							ui.Text(choice.Label).Style(s.SingleLine(true))
							glyph(icons.Checkmark, 16).Hidden(func() bool { return !part.IsSelected(choice.Value) })
						})
				}
				if len(choices) == 0 {
					ui.Text(c.Labels.Empty).Style(Body01.Attr(), s.TextColor(c.TextSecondary), s.Padding(16))
				}
			}, ui.Placement{Side: ui.SideBottom, Align: s.Start, MatchWidth: true})
		}
		return trigger
	})
}

// ComboBox adds type-to-filter, highlighted matches and keyboard selection.
// Bind to selected (not the transient filter query) to observe a choice.
func (c *UI) ComboBox[T comparable](selected *ui.Signal[T], choices []Choice[T], o FieldOptions) *ui.TextInputElement {
	labels := choiceLabels(choices)
	values := make([]T, len(choices))
	disabled := make(map[T]bool)
	for i, x := range choices {
		values[i] = x.Value
		disabled[x.Value] = x.Disabled
	}
	format := func(v T) string { return labels[v] }
	var input *ui.TextInputElement
	c.field(o, func() ui.Element {
		cb := headless.Combobox(selected, nil, nil, headless.ComboboxOptions[T]{AutoHighlight: true, FormatLabel: format, ReadOnly: o.ReadOnly})
		input = cb.Input.Placeholder(o.Placeholder)
		c.editor(o, input.Element, c.fieldFrame(o), s.Grow(0), s.Basis(s.Auto), s.PaddingEnd(40))
		input.Style(c.fieldError(o))
		var color s.Color
		var svg *ui.SVG
		ui.Effect(func() {
			color, svg = c.IconPrimary, icons.ChevronDown
			if o.hasError() {
				color, svg = c.SupportError, icons.WarningFilled
			} else if o.hasWarning() {
				color, svg = c.SupportWarning, icons.WarningAltFilled
			} else if cb.Open() {
				svg = icons.ChevronUp
			}
			input.Repaint()
		})
		input.DrawOver(func(p *ui.Painter, r ui.Rect) {
			ink := color
			if p.Disabled() {
				ink = c.IconDisabled
			}
			if !o.ReadOnly {
				p.Icon(svg, ui.Rect{X: r.X + r.W - 32, Y: r.Y + (r.H-16)/2, W: 16, H: 16}, ink)
			}
		})
		cb.Popup(func(panel ui.Element) {
			panel.Style(c.popupStyle())
			matches := func() []headless.FilteredItem[T] { return cb.Filtered(values, format) }
			ui.For(matches, func(m headless.FilteredItem[T]) T { return m.Value }, func(m headless.FilteredItem[T]) {
				cb.Item(m.Value, m.Label).Disabled(disabled[m.Value]).Style(c.optionStyle(o.height()),
					s.When(func() bool { return cb.IsHighlighted(m.Value) }, s.Background(c.Layer().Hover), s.TextColor(c.TextPrimary))).
					Children(func() {
						ui.Spans(headless.HighlightSpans(m.Label, m.Ranges, s.FontWeight(s.Semibold))).Style(s.SingleLine(true))
						cb.ItemIndicator(m.Value, func() { glyph(icons.Checkmark, 16) })
					})
			})
			cb.Empty(func() { ui.Text(c.Labels.Empty).Style(Body01.Attr(), s.TextColor(c.TextSecondary), s.Padding(16)) })
		}, ui.Placement{Side: ui.SideBottom, Align: s.Start, MatchWidth: true})
		return input.Element
	})
	return input
}

// SliderOptions configures the continuous or stepped value, with an
// optional formatter for percentages, durations and other units.
type SliderOptions struct {
	Min, Max, Step float64
	Format         func(float64) string
	OnCommit       func(float64)
}

// Slider returns the focusable track. With zero options the range is 0…100.
func (c *UI) Slider(value *ui.Signal[float64], label string, options ...SliderOptions) ui.Element {
	o := one(options)
	sl := headless.Slider(value, label, headless.SliderOptions{Min: o.Min, Max: o.Max, Step: o.Step, Format: o.Format, OnCommit: o.OnCommit})
	sl.Root.BaseStyle(s.Width(s.Fill), keep).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
			sl.Label(label).Style(Label01.Attr(), s.TextColor(c.TextSecondary))
			sl.Value().Style(Code01.Attr(), s.TextColor(c.TextPrimary))
		})
		sl.Control.Style(s.Height(32), s.MarginX(7), s.Justify(s.Center), pointer).Group().Children(func() {
			sl.Track().Style(s.Height(4), s.Background(c.Layer().Accent)).Children(func() {
				sl.Indicator().Style(s.Height(4), s.Background(c.IconPrimary), s.Disabled(s.Background(c.BorderDisabled)))
				sl.Thumb().Style(s.Size(14), s.Top(-5), s.Radius(7), s.Background(c.IconPrimary), s.GroupHover(s.Scale(1.15)),
					s.GroupPressed(s.Background(c.Interactive)), s.Disabled(s.Background(c.IconDisabled)))
			})
		})
	})
	return sl.Control
}
