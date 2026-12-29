package gallery

import (
	"fmt"
	"reflect"
	"strings"

	c "github.com/AkagiYui/carbon-mygo-ui"
	"github.com/AkagiYui/carbon-mygo-ui/icons"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func copyValue(value string) {
	ctx := ui.Current()
	ctx.WriteClipboardThen(value, func(err error) {
		if err != nil {
			ctx.AddToast(ui.Toast{Title: "Copy failed", Type: "error"})
			return
		}
		ctx.AddToast(ui.Toast{Title: "Copied to clipboard", Description: value, Type: "success"})
	})
}

func (a *catalog) searchable(label string, count int, render func(string) int) {
	query := ui.NewSignal("")
	a.Search(query, c.FieldOptions{Label: "Search " + label, HideLabel: true, Placeholder: fmt.Sprintf("Search %d %s", count, label)})
	ui.DynamicOn(query.Get, func(q string) {
		if render(strings.ToLower(strings.TrimSpace(q))) == 0 {
			a.Text(a.Labels.Empty).Role(ui.RoleStatus)
		}
	})
}

func (a *catalog) icons() {
	all := icons.All()
	a.Text("Choose an icon to copy its Go identifier. Use it with ui.Icon, kit.IconButton or ButtonOptions.Icon.")
	a.searchable("icons", len(all), func(filter string) int {
		found := 0
		grid(136, 2, func() {
			for _, entry := range all {
				if !strings.Contains(strings.ToLower(entry.Name), filter) {
					continue
				}
				found++
				b := headless.Button(entry.Name).Style(s.Direction(s.Vertical), s.Height(104), s.Width(s.Fill), s.Gap(16),
					s.Background(a.Layer().Surface), s.TextColor(a.IconPrimary), s.Hover(s.Background(a.Layer().Hover), s.TextColor(a.LinkPrimary)),
					s.Pressed(s.Background(a.Layer().Active)), s.Cursor(s.CursorPointer)).
					OnClick(func() { copyValue("icons." + entry.Name) })
				b.Children(func() {
					ui.Icon(entry.SVG).Style(s.Size(24))
					ui.Text(entry.Name).Style(c.Code01.Attr(), s.SingleLine(true), s.PaddingX(6)).TooltipTruncated()
				})
			}
		})
		return found
	})
}

func (a *catalog) colors() {
	colors := reflect.ValueOf(*a.Tokens)
	a.Text("Select a swatch to copy the hex value. Use the theme switcher to compare the same semantic roles across all four palettes.")
	a.searchable("tokens", colors.NumField(), func(filter string) int {
		found := 0
		grid(238, 16, func() {
			for i := range colors.NumField() {
				name := colors.Type().Field(i).Name
				color := colors.Field(i).Interface().(s.Color)
				hex := fmt.Sprintf("#%02x%02x%02x", color.R, color.G, color.B)
				if color.A != 255 {
					hex += fmt.Sprintf("%02x", color.A)
				}
				if !strings.Contains(strings.ToLower(name+" "+hex), filter) {
					continue
				}
				found++
				a.ClickableTile(name, func(sub *c.UI) {
					ui.Box().Style(s.Height(40), s.Background(color), s.BorderWidth(1), s.BorderColor(sub.Layer().Border))
					sub.Text(name, c.Heading01).Style(s.SingleLine(true)).TooltipTruncated()
					sub.Text(hex, c.Code01).Style(s.TextColor(sub.TextSecondary))
				}).OnClick(func() { copyValue(hex) })
			}
		})
		return found
	})
}

func (a *catalog) typography() {
	stack(12, func() {
		a.Text("IBM Plex Sans & Mono", c.Heading03)
		a.Text("These fixed type styles use the optional embedded fonts. Sizes and line heights are given in device-independent pixels.")
	})
	for _, sample := range []struct {
		name  string
		style c.TypeStyle
	}{
		{"Heading07", c.Heading07}, {"Heading06", c.Heading06}, {"Heading05", c.Heading05}, {"Heading04", c.Heading04}, {"Heading03", c.Heading03},
		{"Heading02", c.Heading02}, {"Heading01", c.Heading01}, {"HeadingCompact02", c.HeadingCompact02}, {"HeadingCompact01", c.HeadingCompact01},
		{"Body02", c.Body02}, {"Body01", c.Body01}, {"BodyCompact02", c.BodyCompact02}, {"BodyCompact01", c.BodyCompact01},
		{"Label02", c.Label02}, {"Label01", c.Label01}, {"HelperText02", c.HelperText02}, {"HelperText01", c.HelperText01}, {"Code02", c.Code02}, {"Code01", c.Code01},
	} {
		ui.Row().Style(s.Align(s.Center), s.Wrap(true), s.Gap(12), s.Width(s.Fill), s.NoShrink(true)).Children(func() {
			ui.Column().Style(s.Width(210), s.Gap(4)).Children(func() {
				a.Text(sample.name, c.Code02)
				a.Text(fmt.Sprintf("%.0f / %.0f", sample.style.Size, sample.style.Line), c.Label01).Style(s.TextColor(a.TextSecondary))
			})
			a.Text("Carbon for MyGo", sample.style)
		})
		a.Divider()
	}
}
