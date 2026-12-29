package gallery

import (
	_ "embed"
	"strings"

	c "github.com/AkagiYui/carbon-mygo-ui"
	"github.com/AkagiYui/carbon-mygo-ui/icons"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

//go:embed samples.go
var samples string

type example struct {
	title, name string
	run         func(*c.UI)
}

var demos = map[string][]example{
	"buttons":    {{"Action hierarchy", "buttonKinds", buttonKinds}, {"Sizes", "buttonSizes", buttonSizes}, {"Icons, tooltips & links", "iconButtons", iconButtons}},
	"inputs":     {{"Validation & helpers", "validation", validation}, {"Number, notes & states", "inputVariants", inputVariants}},
	"choices":    {{"Checkboxes, radios & slider", "choices", choices}, {"Select, multi-select & combo box", "pickers", pickers}},
	"dates":      {{"Date & time", "dates", dates}, {"Inline calendars", "calendars", calendars}},
	"navigation": {{"Tabs", "tabPanels", tabPanels}, {"Content switcher & accordion", "disclosures", disclosures}, {"Progress indicator", "stages", stages}},
	"layout":     {{"Responsive columns", "columns", columns}, {"Spacing", "spacing", spacing}},
	"forms":      {{"File selection", "upload", upload}, {"Form & fieldset", "form", form}},
	"lists":      {{"Tree view", "tree", tree}, {"Structured list", "structured", structured}, {"Contained & ordered lists", "contained", contained}},
	"feedback":   {{"Status & tags", "statusAndTags", statusAndTags}, {"Notifications", "notifications", notifications}, {"Progress & loading", "progress", progress}},
	"overlays":   {{"Dialog", "modals", modals}, {"Menus & toggletip", "menus", menus}, {"Popover & AI label", "popovers", popovers}},
	"tiles":      {{"Interactive tiles", "tiles", tiles}, {"Layers & code snippet", "surfaces", surfaces}},
	"table":      {{"Minimal example", "rows", rows}},
}

func (e example) source() string {
	prefix := "func " + e.name + "("
	_, body, found := strings.Cut(samples, prefix)
	if !found {
		panic("missing sample " + e.name)
	}
	text, _, found := strings.Cut(body, "\n}")
	if !found {
		panic("incomplete sample " + e.name)
	}
	return strings.ReplaceAll(prefix+text+"\n}", "\t", "    ")
}

func (a *catalog) examples(id string) {
	switch id {
	case "start":
		a.gettingStarted()
	case "colors":
		a.colors()
	case "icons":
		a.icons()
	case "type":
		a.typography()
	}
	for i, d := range demos[id] {
		if i > 0 || id == "table" {
			a.Divider()
		}
		show := ui.NewSignal(false)
		stack(20, func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(12), s.Justify(s.SpaceBetween), s.Wrap(true)).Children(func() {
				a.Text(d.title, c.Heading03)
				a.Button(func() string {
					if show.Get() {
						return "Hide code"
					}
					return "View code"
				}, c.ButtonOptions{Kind: c.Ghost, Size: c.SM, Icon: icons.Code}).
					Checked(show).OnClick(func() { show.Set(!show.Peek()) })
			})
			narrow := d.name == "validation" || d.name == "inputVariants" || d.name == "pickers" || d.name == "choices" || d.name == "dates" || d.name == "progress"
			narrow = narrow || d.name == "form" || d.name == "upload" || d.name == "tree"
			stack(20, func() { d.run(a.UI) }).Style(s.Align(s.Start), s.When(narrow, s.MaxWidth(520)), s.When(d.name == "tabPanels", s.Gap(0)))
			ui.Show(show, func() { a.CodeSnippet(d.source()) })
		})
	}
}

func (a *catalog) gettingStarted() {
	stack(12, func() {
		a.Text("Install Carbon for MyGo", c.Heading03)
		a.Text("Use Go 1.27.3 or later. Add the module to your project, or run the gallery directly.")
		a.CodeSnippet("go get github.com/AkagiYui/carbon-mygo-ui@v0.1.0")
		a.CodeSnippet("go run github.com/AkagiYui/carbon-mygo-ui/cmd/gallery@v0.1.0 -theme g100")
	})
	stack(12, func() {
		a.Text("Build a view", c.Heading03)
		a.Text("Create a Carbon UI inside the window view. State belongs to your app. The switch below reads a MyGo signal and updates it when pressed.")
		a.CodeSnippet("import (\n    c \"github.com/AkagiYui/carbon-mygo-ui\"\n    \"github.com/egoist/mygo/ui\"\n)\n\nfunc view() {\n    kit := c.New(c.System)\n    kit.Apply()\n    on := ui.NewSignal(true)\n    kit.Toggle(on, \"Auto-save\")\n}")
		a.Toggle(ui.NewSignal(true), "Auto-save")
	})
	stack(12, func() {
		a.Text("Reference", c.Heading03)
		a.Link("Carbon for MyGo on GitHub", "https://github.com/AkagiYui/carbon-mygo-ui")
		a.Link("MyGo documentation", "https://mygo.run/docs/")
		a.Link("IBM Carbon Design System", "https://carbondesignsystem.com/")
		a.Text("Independent community implementation under Apache-2.0. See the repository for third-party licenses.", c.Body01).Style(s.TextColor(a.TextSecondary))
	})
}
