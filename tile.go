package carbon

import (
	"reflect"
	"time"

	"github.com/AkagiYui/carbon-mygo-ui/icons"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Tile renders a flat surface. Use the UI passed to body for nested fields.
func (c *UI) Tile(body func(*UI)) ui.Element {
	return ui.Column().BaseStyle(s.Background(c.Layer().Surface), s.Padding(16), s.Gap(8), s.MinHeight(64), s.MinWidth(0)).
		Children(func() { body(c.Next()) })
}

func (c *UI) activeTile(el ui.Element, body func(*UI)) ui.Element {
	l := c.Layer()
	return el.BaseStyle(keep, pointer, fast, s.Direction(s.Vertical), s.Align(s.Stretch), s.Justify(s.Start), s.Width(s.Fill), s.MinWidth(0),
		s.Background(l.Surface), s.Padding(16), s.Gap(8), s.MinHeight(64), s.Hover(s.Background(l.Hover)),
		s.Pressed(s.Background(l.Active)), s.Disabled(s.Background(l.Surface))).
		Children(func() { body(c.Next()) })
}

// ClickableTile accepts a whole-tile action via OnClick. Its body should
// contain informational content and no other interactive controls.
func (c *UI) ClickableTile(label string, body func(*UI)) ui.Element {
	return c.activeTile(headless.Button(label), body)
}

// SelectableTile exposes a checkbox role and a corner indicator.
func (c *UI) SelectableTile(selected *ui.Signal[bool], label string, body func(*UI)) ui.Element {
	return c.activeTile(headless.Checkbox(selected, label), func(next *UI) {
		ui.Column().Style(s.PaddingEnd(24), s.Gap(8)).Children(func() { body(next) })
		glyph(icons.CheckmarkFilled, 16).Style(s.Position(s.Absolute), s.Top(16), s.InsetEnd(16), s.TextColor(c.IconPrimary)).
			Hidden(func() bool { return !selected.Get() })
	}).Style(s.Checked(s.BorderColor(c.BorderInverse), s.BorderWidth(1)))
}

// ExpandableTile retains its header and mounts the body on expansion.
func (c *UI) ExpandableTile(open *ui.Signal[bool], title string, body func(*UI)) ui.Element {
	return c.Tile(func(next *UI) {
		parts := headless.Collapsible(open, title)
		parts.Trigger.Style(pointer, s.Width(s.Fill), s.MinHeight(32), s.Gap(16), s.Justify(s.SpaceBetween)).Children(func() {
			c.Text(title, Heading01)
			glyph(icons.ChevronDown, 16).Style(fast, s.When(open, s.Rotate(180)), s.TextColor(c.IconPrimary))
		})
		parts.Panel(func(panel ui.Element) {
			panel.Style(s.PaddingTop(8), s.Gap(8))
			body(next)
		})
	})
}

// CodeSnippet shows selectable source and a copy button. The caller may
// replace the source reactively. Clipboard failures are announced.
func (c *UI) CodeSnippet[V ui.StringValue](code V) ui.Element {
	return c.CodeSnippetFunc(func() string {
		switch x := any(code).(type) {
		case string:
			return x
		case func() string:
			return x()
		case interface{ Get() string }:
			return x.Get()
		default:
			// StringValue also accepts named types with underlying type string.
			return reflect.ValueOf(x).String()
		}
	})
}

// CodeSnippetFunc copies the current text, including line breaks.
func (c *UI) CodeSnippetFunc(source func() string) ui.Element {
	ctx := ui.Current()
	feedback := ui.NewSignal("")
	var cancel func()
	var revision int
	ui.OnCleanup(func() {
		revision++
		if cancel != nil {
			cancel()
		}
	})
	return ui.Row().BaseStyle(rowLayout, s.Width(s.Fill), s.Background(c.Layer().Surface), s.Align(s.Start), s.Padding(4), s.Gap(4), keep).
		Children(func() {
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Overflow(s.ScrollX), s.Padding(10, 12)).Children(func() {
				ui.Text(source).Selectable().Style(Code02.Attr(), s.TextColor(c.TextPrimary), s.NoWrap(true))
			})
			ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
				ui.Text(feedback).Role(ui.RoleStatus).Style(Label01.Attr(), s.TextColor(c.TextSecondary)).Hidden(func() bool { return feedback.Get() == "" })
				b := c.quietAction(headless.Button(c.Labels.Copy), 32)
				b.Children(func() {
					glyph(icons.Copy, 16).Hidden(func() bool { return feedback.Get() == c.Labels.Copied })
					glyph(icons.Checkmark, 16).Hidden(func() bool { return feedback.Get() != c.Labels.Copied })
				})
				c.Tooltip(b, c.Labels.Copy).OnClick(func() {
					revision++
					current := revision
					ctx.WriteClipboardThen(ui.Untrack(source), func(err error) {
						if current != revision || !b.Valid() {
							return
						}
						if cancel != nil {
							cancel()
						}
						msg := c.Labels.Copied
						if err != nil {
							msg = c.Labels.CopyFailed
						}
						feedback.Set(msg)
						ctx.Announce(msg)
						cancel = ctx.After(2*time.Second, func() { feedback.Set("") })
					})
				})
			})
		})
}
