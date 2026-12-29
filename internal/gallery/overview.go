package gallery

import (
	"math"

	c "github.com/AkagiYui/carbon-mygo-ui"
	"github.com/AkagiYui/carbon-mygo-ui/icons"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *catalog) overview() {
	hero := ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Align(s.Center), s.Overflow(s.Clip),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(a.Layer().Border))
	hero.Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.PaddingY(40), s.PaddingLeft(a.pad), s.PaddingRight(16),
			s.When(func() bool { return a.contentWidth() < 640 }, s.PaddingY(24))).Children(func() {
			a.Text("Carbon for MyGo", c.Heading07).Style(s.When(func() bool { return a.contentWidth() < 910 }, c.Heading06.Attr()),
				s.When(func() bool { return a.contentWidth() < 440 }, c.Heading05.Attr()))
			a.Text("Native Go components built with the Carbon Design System.", c.Body02).
				Style(s.MarginTop(8), s.TextColor(a.TextSecondary), s.MaxWidth(490))
			flow(12, func() {
				a.Button("Get started", c.ButtonOptions{Icon: icons.ArrowRight, Size: c.MD}).OnClick(a.goTo("start"))
				a.Button("Browse icons", c.ButtonOptions{Icon: icons.Grid, Size: c.MD, Kind: c.Tertiary}).OnClick(a.goTo("icons"))
			}).Style(s.MarginTop(24))
		})
		ui.Box().AccessHidden(true).Style(s.Width(s.Percent(48)), s.AlignSelf(s.Stretch), s.NoShrink(true)).
			Hidden(func() bool { return a.contentWidth() < 780 }).Draw(a.art)
	})
	ui.Column().Style(s.PaddingX(a.pad), s.PaddingTop(24), s.Gap(28), s.NoShrink(true)).Children(func() {
		grid(384, 40, func() {
			a.section("Buttons", "buttons", func() {
				grid(130, 12, func() {
					demoAction(a.UI, "Primary", c.Primary, icons.Add)
					demoAction(a.UI, "Secondary", c.Secondary, nil)
					demoAction(a.UI, "Tertiary", c.Tertiary, nil)
					demoAction(a.UI, "Danger", c.Danger, icons.TrashCan)
					a.Button("Disabled", c.ButtonOptions{Size: c.MD}).Style(s.Width(s.Fill), s.PaddingX(15)).Disabled(true)
					demoAction(a.UI, "Ghost", c.Ghost, icons.ArrowRight)
				}).Style(s.MaxWidth(520))
			})
			a.section("Form controls", "inputs", func() {
				stack(20, func() {
					grid(150, 16, func() {
						stack(0, func() {
							a.TextInput(a.services.name, c.FieldOptions{Label: "Service name", Placeholder: "Enter a name", MaxLength: 48})
						})
						stack(0, func() { a.Select(a.services.region, regions, c.FieldOptions{Label: "Region"}) })
					})
					flow(24, func() {
						a.Checkbox(a.services.backups, "Daily backups")
						a.Toggle(a.services.active, "Running")
						a.Toggle(a.services.zebra, "Zebra rows", c.ToggleOptions{Size: c.SM})
					})
				})
			})
		})
		a.Divider()
		a.section("Data table", "table", func() { a.tableDemo(true) })
	}).Style(s.When(func() bool { return a.contentWidth() < 900 }, s.Gap(20)))
}

// art draws a continuous sheaf of projected curves. The coordinates scale
// with the available space, so there is no bitmap or web view in the hero.
func (a *catalog) art(p *ui.Painter, r ui.Rect) {
	dark := a.Theme() == c.Gray90 || a.Theme() == c.Gray100
	p.Clip(r, 0, func() {
		const nx, ny = 112, 66
		var line [nx + 1][2]float32
		for j := 0; j <= ny; j++ {
			t := float64(j) / ny
			for i := 0; i <= nx; i++ {
				u := float64(i) / nx
				x := .01 + u*1.18 + t*.16
				y := .52 + .31*math.Sin(u*6.1+.5-t*2.2) + .48*(t-.5)*math.Cos(6*u+1.3) + .08*math.Sin(u*12+t*2)
				y += math.Pow(1-u, 7) * (.55 + t*.2)
				line[i] = [2]float32{r.X + r.W*float32(x), r.Y + r.H*float32(y)}
			}
			blue := s.RGB(uint8(15+55*t*t), uint8(49+124*(1-t)), 255)
			if dark {
				blue = s.RGB(uint8(34+75*t), uint8(94+118*(1-t)), 255)
			}
			// Bound the mask area on software renderers and Retina screens.
			// Adjacent segments share their endpoint and the same opaque ink.
			for start := 0; start < nx; start += 8 {
				p.StrokePolyline(line[start:start+9], 1.15, blue)
			}
		}
	})
}

func demoAction(kit *c.UI, title string, kind c.ButtonKind, icon *ui.SVG) {
	kit.Button(title, c.ButtonOptions{Kind: kind, Size: c.MD, Icon: icon}).Style(s.Width(s.Fill), s.PaddingX(15), s.When(kind == c.Ghost, s.Justify(s.Start))).OnClick(func() {
		ui.Current().AddToast(ui.Toast{Title: title + " button", Description: "The button’s OnClick handler ran.", Type: "info"})
	})
}

func (a *catalog) detail(id string) {
	var title string
	for _, p := range pages {
		if p.Value == id {
			title = p.Label
		}
	}
	ui.Column().Style(s.Gap(32), s.PaddingX(a.pad), s.PaddingTop(32), s.NoShrink(true)).Children(func() {
		stack(12, func() {
			a.Breadcrumb("Location", []c.Crumb{{Label: "Overview", OnClick: a.goTo("overview")}, {Label: title}})
			a.Text(title, c.Heading06)
		})
		a.Divider()
		if id == "table" {
			a.tableDemo(false)
		}
		a.examples(id)
	})
}
