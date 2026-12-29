package carbon

import (
	"github.com/AkagiYui/carbon-mygo-ui/icons"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Tab may have a retained panel. Leave Content nil to render elsewhere.
type Tab struct {
	Label    string
	Icon     *ui.SVG
	Disabled bool
	Content  func()
}

type TabsOptions struct {
	Contained bool
}

// Tabs is an automatically activated tab list. Hidden panels keep state.
// selected is a zero-based index and must point to an enabled tab.
func (c *UI) Tabs(selected *ui.Signal[int], label string, tabs []Tab, options ...TabsOptions) ui.Element {
	o := one(options)
	parts := headless.Tabs(selected, label)
	list := parts.List.BaseStyle(rowLayout, keep, s.Width(s.Fill), s.Gap(0), s.Overflow(s.ScrollX))
	l := c.Layer()
	triggers := make([]ui.Element, len(tabs))
	list.Children(func() {
		for i, tab := range tabs {
			item := parts.Tab().Label(tab.Label).Disabled(tab.Disabled).Style(pointer, fast, BodyCompact01.Attr(),
				s.PaddingX(16), s.Gap(8), s.Align(s.Center), s.TextColor(c.TextSecondary), s.Width(s.Fit), keep)
			if o.Contained {
				item.Style(s.Height(48), s.Background(l.Accent), s.BorderWidth(2, 0, 0, 0), s.BorderColor(s.Transparent),
					s.Hover(s.Background(l.AccentHover)), s.Checked(s.Background(l.Surface), s.BorderColor(c.BorderInteractive)))
			} else {
				item.Style(s.Height(40), s.BorderWidth(0, 0, 2, 0), s.BorderColor(l.Border),
					s.Hover(s.BorderColor(l.BorderStrong)), s.Checked(s.BorderColor(c.BorderInteractive)))
			}
			item.Style(s.Hover(s.TextColor(c.TextPrimary)),
				s.Checked(s.TextColor(c.TextPrimary), s.FontWeight(s.Semibold)),
				s.Disabled(s.TextColor(c.TextDisabled), s.BorderColor(c.BorderDisabled)))
			item.Children(func() {
				if tab.Icon != nil {
					glyph(tab.Icon, 16)
				}
				ui.Text(tab.Label).Style(s.NoWrap(true))
			})
			triggers[i] = item
		}
	})
	for i, tab := range tabs {
		if tab.Content == nil {
			continue
		}
		panel := parts.Panel(i, triggers[i], tab.Label).Style(s.Width(s.Fill), keep)
		if o.Contained {
			panel.Style(s.Background(l.Surface), s.Padding(16))
		}
		panel.Children(tab.Content)
	}
	return list
}

// ContentSwitcher displays mutually exclusive modes, with equal-width items
// and automatic keyboard selection. Each item corresponds to a zero-based index.
func (c *UI) ContentSwitcher(selected *ui.Signal[int], label string, items []string, size ...Size) ui.Element {
	h := one(size).height(MD, SM, LG)
	parts := headless.Tabs(selected, label)
	return parts.List.BaseStyle(rowLayout, s.Width(s.Fill), s.Height(h), keep, s.Radius(4), s.Overflow(s.Clip),
		s.BorderWidth(1), s.BorderColor(c.BorderInverse)).Children(func() {
		for i, item := range items {
			el := parts.Tab().Label(item).Style(pointer, fast, BodyCompact01.Attr(), s.Grow(1), s.Basis(0), s.Height(s.Fill), s.MinWidth(0),
				s.NoShrink(false), s.PaddingX(16), s.TextColor(c.TextSecondary), s.Background(c.ContentSwitcherBackground),
				s.Hover(s.Background(c.ContentSwitcherBackgroundHover), s.TextColor(c.TextPrimary)),
				s.Checked(s.TextColor(c.TextInverse), s.Background(c.LayerSelectedInverse)))
			if i > 0 {
				el.Style(s.When(func() bool { return selected.Get() != i && selected.Get() != i-1 }, s.BorderWidth(0, 0, 0, 1), s.BorderColor(c.BorderInverse)))
			}
			el.Children(func() { ui.Text(item).Style(s.SingleLine(true)) })
		}
	})
}

// Crumb describes a location. Leave URL and OnClick empty for static labels.
type Crumb struct {
	Label, URL string
	OnClick    func()
}

// Breadcrumb renders a navigation landmark. The final crumb is the current page.
func (c *UI) Breadcrumb(label string, items []Crumb) ui.Element {
	return ui.Row().Role(ui.RoleNavigation).Label(label).BaseStyle(rowLayout, s.Gap(8), s.Wrap(true), keep).Children(func() {
		for i, item := range items {
			if i > 0 {
				ui.Text("/").AccessHidden(true).Style(BodyCompact01.Attr(), s.TextColor(c.TextPrimary))
			}
			if i == len(items)-1 {
				c.Text(item.Label, BodyCompact01).Current(ui.CurrentPage)
			} else if item.OnClick == nil && item.URL == "" {
				c.Text(item.Label, BodyCompact01)
			} else {
				link := c.Link(item.Label, item.URL)
				if item.OnClick != nil {
					link.OnClick(item.OnClick)
				}
			}
		}
	})
}

// Section is an independently expanded accordion section. Supply Open to
// control it from the app or retain expansion when the accordion is unmounted.
type Section struct {
	Title    string
	Open     *ui.Signal[bool]
	Disabled bool
	Content  func()
}

func (c *UI) Accordion(label string, sections []Section) ui.Element {
	opened := make([]*ui.Signal[bool], len(sections))
	for i, section := range sections {
		opened[i] = section.Open
		if opened[i] == nil {
			opened[i] = ui.NewSignal(false)
		}
	}
	parts := headless.Accordion(headless.ToggleSignals[int](func(i int) *ui.Signal[bool] { return opened[i] }), label)
	line := c.Layer().Border
	return parts.Root.BaseStyle(s.Gap(0), s.Width(s.Fill), keep, s.BorderWidth(0, 0, 1, 0), s.BorderColor(line)).Children(func() {
		for i, section := range sections {
			item := parts.Item(i, section.Title)
			item.Trigger.Disabled(section.Disabled).Style(pointer, fast, s.Width(s.Fill), s.MinHeight(40), s.Padding(10, 16),
				s.Justify(s.SpaceBetween), s.Gap(16), s.TextColor(c.TextPrimary), s.BorderWidth(1, 0, 0, 0), s.BorderColor(line),
				s.Hover(s.Background(c.BackgroundHover)), s.Pressed(s.Background(c.BackgroundActive)),
				s.Disabled(s.TextColor(c.TextDisabled), s.Background(s.Transparent))).Children(func() {
				ui.Text(section.Title).Style(Body01.Attr())
				glyph(icons.ChevronDown, 16).Style(fast, s.When(opened[i], s.Rotate(180)))
			})
			item.Panel(func(p ui.Element) {
				p.Style(s.Padding(8, 48, 24, 16), s.Gap(8))
				if section.Content != nil {
					section.Content()
				}
			})
		}
	})
}

// NavItem describes an entry in a SideNav. Group inserts a section heading
// before an entry. Values are stable application route identifiers.
type NavItem struct {
	Value, Label, Group string
	Icon                *ui.SVG
	Disabled            bool
	// OnSelect runs after updating the active value, even on reselection.
	OnSelect func()
}

// SideNav renders a scrollable Carbon side navigation. The caller owns routing.
func (c *UI) SideNav(active *ui.Signal[string], label string, items []NavItem) ui.Element {
	l := c.Layer()
	return ui.ScrollView().Role(ui.RoleNavigation).Label(label).BaseStyle(s.Overflow(s.Scroll), s.Width(256), s.Grow(0), keep, s.PaddingY(16),
		s.Background(l.Surface), s.BorderWidth(0, 1, 0, 0), s.BorderColor(l.Border)).Children(func() {
		for i, item := range items {
			if item.Group != "" {
				if i > 0 {
					c.Divider().Style(s.MarginY(12))
				}
				c.Text(item.Group, Label01).Style(s.TextColor(c.TextHelper), s.Padding(8, 16))
			}
			chosen := func() bool { return active.Get() == item.Value }
			row := headless.Button(item.Label).Disabled(item.Disabled).Checked(chosen).Role(ui.RoleLink).
				Style(pointer, fast, HeadingCompact01.Attr(), s.Width(s.Fill), s.Height(36), s.Gap(16), s.Justify(s.Start), s.PaddingX(16),
					s.TextColor(c.TextSecondary), s.Hover(s.Background(l.Hover), s.TextColor(c.TextPrimary)),
					s.Checked(s.Background(l.Selected), s.TextColor(c.TextPrimary), s.BorderWidth(0, 0, 0, 3), s.BorderColor(c.BorderInteractive)),
					s.Disabled(s.TextColor(c.TextDisabled))).OnClick(func() {
				active.Set(item.Value)
				if item.OnSelect != nil {
					item.OnSelect()
				}
			})
			ui.Effect(func() {
				if chosen() {
					row.Current(ui.CurrentPage)
				} else {
					row.Current(ui.CurrentNone)
				}
			})
			row.Children(func() {
				if item.Icon != nil {
					glyph(item.Icon, 16)
				}
				ui.Text(item.Label).Style(s.SingleLine(true))
			})
		}
	})
}

// Header creates the inverse 48-DIP product bar. Leading and trailing slots
// accept native elements, including Menu and IconButton.
func (c *UI) Header(prefix, product string, leading, trailing func()) ui.Element {
	return ui.Row().Role(ui.RoleBanner).Label(product).BaseStyle(rowLayout, s.Height(48), s.Width(s.Fill), keep,
		s.Background(s.Hex("#161616")), s.TextColor(s.Hex("#ffffff")), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Hex("#393939"))).
		Children(func() {
			if leading != nil {
				leading()
			}
			ui.Row().Style(s.PaddingX(16), s.Gap(4), s.Align(s.Center), s.MinWidth(0)).Children(func() {
				if prefix != "" {
					ui.Text(prefix).Style(BodyCompact01.Attr(), s.NoWrap(true))
				}
				ui.Text(product).Style(HeadingCompact01.Attr(), s.SingleLine(true))
			})
			ui.Box().Style(s.Grow(1))
			if trailing != nil {
				trailing()
			}
		})
}
