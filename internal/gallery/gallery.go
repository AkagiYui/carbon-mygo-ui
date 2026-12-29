// Package gallery composes the public API into a native interactive catalog.
package gallery

import (
	"strings"

	c "github.com/AkagiYui/carbon-mygo-ui"
	"github.com/AkagiYui/carbon-mygo-ui/icons"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var pages = []c.NavItem{
	{Value: "overview", Label: "Overview", Icon: icons.Home},
	{Value: "start", Label: "Getting started", Icon: icons.Terminal},
	{Group: "Foundations", Value: "colors", Label: "Color", Icon: icons.ColorPalette},
	{Value: "type", Label: "Typography", Icon: icons.TextFont},
	{Value: "icons", Label: "Icons", Icon: icons.Grid},
	{Value: "layout", Label: "Layout", Icon: icons.Dashboard},
	{Group: "Components", Value: "buttons", Label: "Buttons", Icon: icons.Select01},
	{Value: "inputs", Label: "Text inputs", Icon: icons.TextAlignLeft},
	{Value: "choices", Label: "Selection", Icon: icons.CheckmarkOutline},
	{Value: "dates", Label: "Date pickers", Icon: icons.Calendar},
	{Value: "forms", Label: "Forms & files", Icon: icons.Upload},
	{Value: "navigation", Label: "Navigation", Icon: icons.List},
	{Value: "table", Label: "Data table", Icon: icons.DataTable},
	{Value: "lists", Label: "Lists & tree", Icon: icons.Folder},
	{Value: "feedback", Label: "Feedback", Icon: icons.Notification},
	{Value: "overlays", Label: "Overlays", Icon: icons.Application},
	{Value: "tiles", Label: "Tiles & code", Icon: icons.Layers},
}

func HasPage(id string) bool {
	for _, page := range pages {
		if page.Value == id {
			return true
		}
	}
	return false
}

type catalog struct {
	*c.UI
	theme           *ui.Signal[c.Theme]
	current         *ui.Signal[string]
	collapsed, menu *ui.Signal[bool]
	viewport        ui.Reader[ui.Size]
	find            *ui.Signal[string]
	services        *serviceSet
}

func View(mode c.Theme, page string) {
	app := &catalog{
		theme: ui.NewSignal(mode), current: ui.NewSignal(page),
		collapsed: ui.NewSignal(false), menu: ui.NewSignal(false), viewport: ui.Current().Size(),
		find: ui.NewSignal(""), services: newServices(),
	}
	ui.DynamicOn(app.theme.Get, func(t c.Theme) {
		a := *app
		a.UI = c.New(t)
		a.Apply()
		a.ToastViewport()
		ui.Column().Style(s.Size(s.Fill), s.Background(a.Background)).Children(func() {
			a.header()
			ui.Row().Style(s.Grow(1), s.Basis(0), s.MinHeight(0), s.Width(s.Fill), s.Align(s.Stretch)).Children(func() {
				ui.Show(a.showNav, a.sidebar)
				ui.Show(func() bool { return !a.narrow() || !a.menu.Get() }, func() {
					ui.DynamicOn(a.current.Get, func(id string) {
						ui.ScrollView().Role(ui.RoleMain).Label("Catalog").Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.PaddingBottom(48)).Children(func() {
							if id == "overview" {
								a.overview()
							} else {
								a.detail(id)
							}
						})
					})
				})
			})
		})
	})
}

func (a *catalog) narrow() bool { return a.viewport.Get().Width < 860 }
func (a *catalog) showNav() bool {
	if a.narrow() {
		return a.menu.Get()
	}
	return !a.collapsed.Get()
}
func (a *catalog) contentWidth() float32 {
	w := a.viewport.Get().Width
	if a.showNav() && !a.narrow() {
		w -= 224
	}
	return w
}
func (a *catalog) pad() float32 {
	switch w := a.contentWidth(); {
	case w < 640:
		return 16
	case w < 1000:
		return 32
	default:
		return 48
	}
}

func (a *catalog) header() {
	a.Header("Carbon", "MyGo UI", func() {
		button := headless.Button("Toggle navigation").Style(s.Size(48), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Hex("#393939")))).
			OnClick(func() {
				if ui.Untrack(a.narrow) {
					a.menu.Set(!a.menu.Peek())
				} else {
					a.collapsed.Set(!a.collapsed.Peek())
				}
			})
		button.Children(func() { ui.Icon(icons.Menu).Style(s.Size(20)) })
		a.Tooltip(button, "Toggle navigation")
	}, func() {
		ui.Row().Role(ui.RoleGroup).Label("Theme").Style(s.Align(s.Center), s.Height(s.Fill), s.MarginRight(8)).Children(func() {
			ui.Text("Theme").Style(c.Label01.Attr(), s.TextColor(s.Hex("#c6c6c6")), s.MarginRight(12)).Hidden(func() bool { return a.viewport.Get().Width < 740 })
			for _, theme := range []c.Theme{c.White, c.Gray10, c.Gray90, c.Gray100} {
				selected := func() bool { return a.theme.Get() == theme }
				b := headless.Button(theme.String()).Checked(selected).Style(s.Height(s.Fill), s.Gap(8), s.PaddingX(14), s.Cursor(s.CursorPointer),
					s.BorderWidth(0, 0, 3, 0), s.PaddingTop(3), s.BorderColor(s.Transparent), s.Hover(s.Background(s.Hex("#353535"))),
					s.Checked(s.Background(s.Hex("#262626")), s.BorderColor(s.Hex("#4589ff"))), s.When(func() bool { return a.viewport.Get().Width < 650 }, s.PaddingX(10))).
					OnClick(func() { a.theme.Set(theme) })
				b.Children(func() {
					ui.Box().Style(s.Size(14), s.Background(c.Colors(theme).Background), s.BorderColor(s.Hex("#a8a8a8")), s.BorderWidth(1))
					ui.Text(theme.String()).Style(c.BodyCompact01.Attr(), s.NoWrap(true)).Hidden(func() bool { return a.viewport.Get().Width < 650 })
				})
				a.Tooltip(b, theme.String())
			}
		})
	})
}

func (a *catalog) sidebar() {
	ui.Column().Style(s.NoShrink(true), s.Width(224), s.When(a.narrow, s.Width(s.Fill)), s.Background(a.Layer().Surface)).Children(func() {
		ui.Column().Style(s.Padding(16, 16, 0, 16)).Children(func() {
			a.Next().Search(a.find, c.FieldOptions{Label: "Filter navigation", Placeholder: "Find a component", HideLabel: true, Size: c.SM})
		})
		ui.DynamicOn(a.find.Get, func(find string) {
			items := make([]c.NavItem, 0, len(pages))
			for _, p := range pages {
				if strings.Contains(strings.ToLower(p.Label), strings.TrimSpace(strings.ToLower(find))) {
					p.OnSelect = func() { a.menu.Set(false) }
					items = append(items, p)
				}
			}
			if len(items) == 0 {
				a.Text("No matches", c.Label01).Style(s.TextColor(a.TextSecondary), s.Padding(16), s.Grow(1))
				return
			}
			a.SideNav(a.current, "Library", items).Style(s.Grow(1), s.Basis(0), s.Width(s.Fill), s.MinHeight(0), s.NoShrink(false), s.BorderWidth(0))
		})
		a.Divider().Style(s.Background(a.Next().Layer().Border))
		ui.Row().Style(s.Padding(16), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Icon(icons.Code).Style(s.Size(16), s.TextColor(a.IconSecondary))
			a.Text("Carbon v11", c.Code01).Style(s.TextColor(a.TextSecondary))
		})
	})
}
func (a *catalog) goTo(id string) func() { return func() { a.menu.Set(false); a.current.Set(id) } }

func (a *catalog) section(title, id string, body func()) {
	ui.Column().Style(s.Gap(16), s.MinWidth(0), s.NoShrink(true)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12)).Children(func() {
			a.Text(title, c.Heading03)
			if id != "" {
				a.IconButton("View "+title, icons.ArrowRight, c.ButtonOptions{Kind: c.Ghost, Size: c.SM}).OnClick(a.goTo(id))
			}
		})
		body()
	})
}

func stack(gap float32, body func()) ui.Element {
	return ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Gap(gap)).Children(body)
}
func flow(gap float32, body func()) ui.Element {
	return ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(gap), s.GapY(12), s.NoShrink(true), s.MinWidth(0)).Children(body)
}
func grid(minWidth, gap float32, body func()) ui.Element {
	return c.AutoGrid(minWidth, gap, body).Style(s.Align(s.Start))
}
func notify(title, description string) {
	ui.Current().AddToast(ui.Toast{Type: "success", Title: title, Description: description})
}
