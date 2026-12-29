package carbon

import (
	"time"

	"github.com/AkagiYui/carbon-mygo-ui/icons"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CalendarOptions sets the date format and selectable endpoints.
// Layout is a Go time layout. The default uses the window's region.
// DisabledDay receives the civil calendar date at midnight UTC.
type CalendarOptions struct {
	Layout      string
	DisabledDay func(time.Time) bool
}

// Calendar shows one inline month. Moving the cursor does not commit
// the value. Use Enter, Space or a pointer to pick a day.
func (c *UI) Calendar(date *ui.Signal[time.Time], label string, options ...CalendarOptions) ui.Element {
	cal := headless.Calendar(date, label, headless.CalendarOptions{DisabledDay: one(options).DisabledDay})
	cal.Browse()
	return c.month(cal.CalendarGrid)
}

// RangeCalendar previews the interval until a second endpoint is chosen.
func (c *UI) RangeCalendar(period *ui.Signal[ui.DateRange], label string, options ...CalendarOptions) ui.Element {
	cal := headless.RangeCalendar(period, label, headless.CalendarOptions{DisabledDay: one(options).DisabledDay})
	return c.month(cal.CalendarGrid)
}

func (c *UI) month(grid headless.CalendarGrid) ui.Element {
	m := grid.Month(0)
	l := c.Layer()
	root := grid.Root.BaseStyle(s.Width(288), s.MaxWidth(s.Fill), keep, s.Background(l.Surface), s.Padding(8), s.Gap(0))
	root.FocusRing(false)
	root.Children(func() {
		ui.Row().Style(s.Height(40), s.Align(s.Center), s.Justify(s.SpaceBetween), keep).Children(func() {
			arrow := func(label string, icon *ui.SVG, move func()) {
				b := c.quietAction(headless.Button(label), 40).OnClick(func() { move(); root.Focus() })
				b.Children(func() { glyph(icon, 16) })
				c.Tooltip(b, label)
			}
			arrow(c.Labels.PreviousMonth, icons.ChevronLeft, grid.Previous)
			c.Text(m.Title, Heading01).Style(s.SingleLine(true)).Role(ui.RoleStatus)
			arrow(c.Labels.NextMonth, icons.ChevronRight, grid.Next)
		})
		ui.Box().Style(s.Columns(s.Repeat(7, s.Fr(1))), s.Gap(0), s.Width(s.Fill)).Children(func() {
			for i := range 7 {
				ui.Text(func() string { return m.Weekday(i) }).Style(Label01.Attr(), s.TextColor(c.TextSecondary), s.TextAlign(s.Center), s.PaddingY(10), s.SingleLine(true))
			}
			for i := range 42 {
				cell := m.Cell(i)
				day := cell.State
				// Slots keep the weekday alignment even when the range calendar
				// hides dates outside its current month.
				ui.Box().Style(s.Height(40)).Children(func() {
					b := cell.Button().TabStop(false).Style(pointer, BodyCompact01.Attr(), s.Size(s.Fill), s.TextColor(c.TextPrimary),
						s.When(func() bool { return !day().InMonth }, s.TextColor(c.TextSecondary)),
						s.When(func() bool { return day().IsToday }, s.TextColor(c.LinkPrimary), s.FontWeight(s.Semibold)),
						s.When(func() bool { return day().InRange }, s.Background(c.Highlight)),
						s.Hover(s.Background(l.Hover)),
						s.Checked(s.Background(c.Interactive), s.TextColor(c.TextOnColor)),
						s.When(func() bool { return day().AtCursor }, s.BorderWidth(2), s.BorderColor(c.Focus)),
						s.Disabled(s.TextColor(c.TextDisabled), s.Background(s.Transparent)))
					b.Children(func() {
						ui.Text(cell.Number).Style(s.NoWrap(true))
						ui.Box().Style(s.Position(s.Absolute), s.Bottom(4), s.Size(4), s.Radius(2), s.Background(c.Interactive)).
							Hidden(func() bool { return !day().IsToday || day().IsEndpoint })
					})
				})
			}
		})
	})
	return root
}

// DatePicker opens a single-date calendar. A zero time shows the placeholder.
func (c *UI) DatePicker(date *ui.Signal[time.Time], o FieldOptions, options ...CalendarOptions) ui.Element {
	opts := one(options)
	o.Placeholder = or(o.Placeholder, c.Labels.ChooseDate)
	return c.field(o, func() ui.Element {
		if o.ReadOnly {
			return c.dateTrigger(ui.Row().Focusable().ReadOnly(true), func() string {
				if date.Get().IsZero() {
					return ""
				}
				return date.Get().Format(or(opts.Layout, time.DateOnly))
			}, o)
		}
		picker := headless.DatePicker(date, o.Label, headless.CalendarOptions{DisabledDay: opts.DisabledDay})
		trigger := c.dateTrigger(picker.Trigger, func() string {
			if date.Get().IsZero() {
				return ""
			}
			if opts.Layout != "" {
				return date.Get().Format(opts.Layout)
			}
			return picker.Summary.Get()
		}, o)
		picker.Attach(func(panel ui.Element) {
			panel.Style(c.popupStyle(), s.Width(288), s.MaxHeight(400))
			c.month(picker.Calendar().CalendarGrid)
		})
		return trigger
	})
}

// DateRangePicker commits only after both endpoints have been selected.
func (c *UI) DateRangePicker(period *ui.Signal[ui.DateRange], o FieldOptions, options ...CalendarOptions) ui.Element {
	opts := one(options)
	o.Placeholder = or(o.Placeholder, c.Labels.ChooseRange)
	return c.field(o, func() ui.Element {
		display := func() string {
			d := period.Get()
			if d.Start.IsZero() || d.End.IsZero() {
				return ""
			}
			layout := or(opts.Layout, time.DateOnly)
			return d.Start.Format(layout) + " – " + d.End.Format(layout)
		}
		if o.ReadOnly {
			return c.dateTrigger(ui.Row().Focusable().ReadOnly(true), display, o)
		}
		picker := headless.DateRangePicker(period, o.Label, headless.CalendarOptions{DisabledDay: opts.DisabledDay})
		trigger := c.dateTrigger(picker.Trigger, func() string {
			if opts.Layout != "" || display() == "" {
				return display()
			}
			return picker.Summary.Get()
		}, o)
		picker.Attach(func(panel ui.Element) {
			panel.Style(c.popupStyle(), s.Width(288), s.MaxHeight(400))
			c.month(picker.Calendar().CalendarGrid)
		})
		return trigger
	})
}

func (c *UI) dateTrigger(el ui.Element, value func() string, o FieldOptions) ui.Element {
	el.BaseStyle(rowLayout, c.fieldFrame(o), s.PaddingX(16), s.Gap(8), s.TextColor(c.IconPrimary),
		s.When(!o.ReadOnly, controlMotion, pointer, s.Justify(s.Center), s.Hover(s.Background(c.Layer().FieldHover))),
		s.Disabled(s.TextColor(c.IconDisabled))).Style(c.fieldError(o)).Value(value).FocusRing(false)
	return el.Children(func() {
		ui.Text(func() string { return or(value(), o.Placeholder) }).Style(BodyCompact01.Attr(), s.Grow(1), s.SingleLine(true),
			s.TextColor(c.TextPrimary), s.When(func() bool { return value() == "" }, s.TextColor(c.TextSecondary)), s.Disabled(s.TextColor(c.TextDisabled)))
		c.fieldIndicator(o)
		if !o.ReadOnly {
			glyph(icons.Calendar, 16)
		}
	})
}

// TimePicker edits localized hour, minute and optional day-period segments.
func (c *UI) TimePicker(clock *ui.Signal[time.Time], o FieldOptions) ui.Element {
	return c.field(o, func() ui.Element {
		if o.ReadOnly {
			return c.dateTrigger(ui.Row().Focusable().ReadOnly(true), func() string { return clock.Get().Format("15:04") }, o)
		}
		// Keep the native time input's segmented layout and focus handling.
		return headless.TimePicker(clock, o.Label).Input.Style(c.fieldFrame(o), c.fieldError(o), BodyCompact01.Attr(), s.TextColor(c.TextPrimary), s.PaddingX(16))
	})
}
