package carbon

import (
	"unicode/utf8"

	"github.com/AkagiYui/carbon-mygo-ui/icons"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FieldOptions is shared by text fields and pickers. Error and Warning are
// reactive functions. An empty string clears the message. A hidden label is
// still used by assistive technology. Size defaults to MD (40 DIPs).
type FieldOptions struct {
	Label, Placeholder, Helper    string
	Size                          Size
	HideLabel, Disabled, ReadOnly bool
	DisabledWhen                  func() bool
	Error, Warning                func() string
	// MaxLength limits text, in runes. Zero leaves the editor unrestricted.
	MaxLength int
	// Rows sets the height of a text area in lines. The default is 4.
	Rows int
}

func (o FieldOptions) height() float32 { return o.Size.height(MD, SM, LG) }
func (o FieldOptions) hasError() bool  { return o.Error != nil && o.Error() != "" }
func (o FieldOptions) hasWarning() bool {
	return !o.hasError() && o.Warning != nil && o.Warning() != ""
}
func (o FieldOptions) disabled() bool {
	return o.Disabled || (o.DisabledWhen != nil && o.DisabledWhen())
}

// field associates the visible label and messages with the actual input,
// including the editable child of a compound field.
func (c *UI) field(o FieldOptions, control func() ui.Element) ui.Element {
	var target ui.Element
	ui.Column().Disabled(o.disabled).BaseStyle(s.Width(s.Fill), s.MinWidth(0), keep).Children(func() {
		var label ui.Element
		if o.Label != "" && !o.HideLabel {
			label = ui.Text(o.Label).Style(Label01.Attr(), s.TextColor(c.TextSecondary), s.MarginBottom(8), s.Width(s.Fit), s.Disabled(s.TextColor(c.TextDisabled)))
		}
		target = control().Label(or(o.Label, o.Placeholder))
		if label.Valid() {
			target.LabelledBy(label)
		}
		msgStyle := s.Of(HelperText01.Attr(), s.MarginTop(4), s.Disabled(s.TextColor(c.TextDisabled)))
		if o.Error != nil {
			msg := ui.Text(o.Error).Style(msgStyle, s.TextColor(c.TextError)).Role(ui.RoleAlert).Hidden(func() bool { return !o.hasError() })
			target.Invalid(o.hasError).ErrorMessage(msg)
		}
		if o.Warning != nil {
			msg := ui.Text(o.Warning).Style(msgStyle, s.TextColor(c.TextPrimary)).Role(ui.RoleStatus).Hidden(func() bool { return !o.hasWarning() })
			target.DescribedBy(msg)
		}
		if o.Helper != "" {
			help := ui.Text(o.Helper).Style(msgStyle, s.TextColor(c.TextHelper)).Hidden(func() bool { return o.hasError() || o.hasWarning() })
			target.DescribedBy(help)
		}
	})
	return target
}

func (c *UI) fieldFrame(o FieldOptions) s.Attr {
	l := c.Layer()
	return s.Of(s.Width(s.Fill), s.MinWidth(0), s.Height(o.height()), s.Align(s.Center), s.Radius(0), keep,
		s.Background(l.Field), s.BorderWidth(0, 0, 1, 0), s.BorderColor(l.BorderStrong),
		s.When(o.ReadOnly, s.Background(s.Transparent), s.BorderWidth(1), s.BorderColor(l.Border)),
		s.FocusWithin(s.BorderColor(c.Focus), s.BorderWidth(2)),
		s.Disabled(s.Background(l.Field), s.BorderColor(s.Transparent), s.TextColor(c.TextDisabled)))
}

// Validation depends on live signals, so it belongs above the constant base.
func (c *UI) fieldError(o FieldOptions) s.Attr {
	if o.Error == nil {
		return s.Attr{}
	}
	return s.When(o.hasError, s.BorderColor(c.SupportError), s.BorderWidth(2))
}

func (c *UI) fieldIndicator(o FieldOptions) {
	if o.Error != nil {
		glyph(icons.WarningFilled, 16).Style(s.MarginRight(16), s.TextColor(c.SupportError)).Hidden(func() bool { return !o.hasError() })
	}
	if o.Warning != nil {
		glyph(icons.WarningAltFilled, 16).Style(s.MarginRight(16), s.TextColor(c.SupportWarning)).Hidden(func() bool { return !o.hasWarning() })
	}
}

func (c *UI) editor(o FieldOptions, el ui.Element, extra ...s.Attr) {
	el.FocusRing(false).BaseStyle(s.Cursor(s.CursorText), controlMotion, BodyCompact01.Attr(), s.Height(s.Fill), s.Grow(1), s.Basis(0), s.MinWidth(0), s.PaddingX(16),
		s.CaretColor(c.TextPrimary), s.TextColor(c.TextPrimary), s.PlaceholderColor(c.TextPlaceholder),
		s.Disabled(s.TextColor(c.TextDisabled), s.PlaceholderColor(c.TextDisabled), s.Cursor(s.CursorNotAllowed)), s.Of(extra...))
	if o.ReadOnly {
		el.ReadOnly(true)
	}
}

type inputKind uint8

const (
	plainInput inputKind = iota
	passwordInput
	searchInput
)

func (c *UI) input(value *ui.Signal[string], o FieldOptions, kind inputKind) *ui.TextInputElement {
	var in *ui.TextInputElement
	c.field(o, func() ui.Element {
		frame := ui.Row().BaseStyle(rowLayout, c.fieldFrame(o)).Style(c.fieldError(o))
		frame.Children(func() {
			if kind == searchInput {
				glyph(icons.Search, 16).Style(s.MarginLeft(16), s.TextColor(c.IconSecondary), s.Disabled(s.TextColor(c.IconDisabled)))
			}
			var pw headless.PasswordFieldParts
			if kind == passwordInput {
				pw = headless.PasswordField(value, nil)
				in = pw.Input()
			} else {
				in = headless.Input(value)
			}
			in.Placeholder(o.Placeholder).ReadOnly(o.ReadOnly)
			if o.MaxLength > 0 {
				in.MaxLength(o.MaxLength)
			}
			c.editor(o, in.Element)
			c.fieldIndicator(o)
			switch kind {
			case passwordInput:
				accessible := func() string {
					if pw.Revealed() {
						return c.Labels.HidePassword
					}
					return c.Labels.ShowPassword
				}
				btn := c.quietAction(pw.Toggle(c.Labels.ShowPassword).Label(accessible), o.height())
				btn.Children(func() {
					glyph(icons.View, 16).Hidden(pw.Revealed)
					glyph(icons.ViewOff, 16).Hidden(func() bool { return !pw.Revealed() })
				})
				c.Tooltip(btn, accessible)
			case searchInput:
				if !o.ReadOnly {
					clear := func() {
						if text := value.Peek(); text != "" {
							in.ReplaceText(0, utf8.RuneCountInString(text), "")
						}
						in.Focus()
					}
					b := c.quietAction(headless.Button(c.Labels.Clear), o.height()).Hidden(func() bool { return value.Get() == "" }).
						OnClick(clear).Children(func() { glyph(icons.Close, 16) })
					c.Tooltip(b, c.Labels.Clear)
					in.OnTextKey(func(event ui.TextKey) bool {
						if event.Key == ui.KeyEscape && event.Mods == 0 && value.Peek() != "" {
							clear()
							return true
						}
						return false
					})
				}
			}
		})
		frame.OnClick(func() { in.Focus() })
		return in.Element
	})
	return in
}

// TextInput edits a single line, with native IME, selection and undo.
func (c *UI) TextInput(value *ui.Signal[string], o FieldOptions) *ui.TextInputElement {
	return c.input(value, o, plainInput)
}

// PasswordInput starts masked and includes an accessible reveal control.
func (c *UI) PasswordInput(value *ui.Signal[string], o FieldOptions) *ui.TextInputElement {
	return c.input(value, o, passwordInput)
}

// Search provides a clear action and Escape to clear. Bind results to value.
func (c *UI) Search(value *ui.Signal[string], o FieldOptions) *ui.TextInputElement {
	return c.input(value, o, searchInput).Search()
}

// TextArea is a multiline field. Enter inserts a newline.
func (c *UI) TextArea(value *ui.Signal[string], o FieldOptions) *ui.TextAreaElement {
	var in *ui.TextAreaElement
	c.field(o, func() ui.Element {
		height := max(2, or(o.Rows, 4))*20 + 24
		ui.Row().BaseStyle(rowLayout, c.fieldFrame(o), s.Height(height), s.Align(s.Start)).Style(c.fieldError(o)).Children(func() {
			in = ui.TextAreaBase(value).Placeholder(o.Placeholder).ReadOnly(o.ReadOnly)
			if o.MaxLength > 0 {
				in.MaxLength(o.MaxLength)
			}
			c.editor(o, in.Element, Body01.Attr(), s.PaddingY(12))
			if o.Error != nil || o.Warning != nil {
				ui.Row().Style(s.PaddingTop(12)).Children(func() { c.fieldIndicator(o) })
			}
		})
		return in.Element
	})
	return in
}

// NumberInput uses a local text draft. It clamps on commit, and supports
// the arrow keys, Home, End and the attached step buttons.
func (c *UI) NumberInput(value *ui.Signal[float64], minValue, maxValue, step float64, o FieldOptions) *ui.TextInputElement {
	var in *ui.TextInputElement
	c.field(o, func() ui.Element {
		n := headless.NumberField(value, minValue, maxValue, step, headless.NumberFieldOptions{ReadOnly: ui.NewSignal(o.ReadOnly)})
		n.Root.BaseStyle(rowLayout, c.fieldFrame(o)).Style(c.fieldError(o)).Children(func() {
			in = n.Input().Placeholder(o.Placeholder)
			c.editor(o, in.Element)
			c.fieldIndicator(o)
			if !o.ReadOnly {
				c.quietAction(n.Decrement().Label(c.Labels.Decrease), o.height()).Children(func() { glyph(icons.Subtract, 16) })
				ui.Box().Style(s.Width(1), s.Height(16), s.Background(c.Layer().Border))
				c.quietAction(n.Increment().Label(c.Labels.Increase), o.height()).Children(func() { glyph(icons.Add, 16) })
			}
		})
		return in.Element
	})
	return in
}
