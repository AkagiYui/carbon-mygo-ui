package gallery

// These functions are both the live examples and the source shown in the
// gallery. Keep examples self-contained and use public Carbon and MyGo APIs.

import (
	"fmt"
	"slices"
	"strings"
	"time"

	c "github.com/AkagiYui/carbon-mygo-ui"
	"github.com/AkagiYui/carbon-mygo-ui/icons"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func buttonKinds(kit *c.UI) {
	last := ui.NewSignal("Choose an action")
	ui.Row().Style(s.Gap(12), s.Wrap(true)).Children(func() {
		for kind, label := range []string{"Primary", "Secondary", "Tertiary", "Ghost", "Danger", "Danger tertiary", "Danger ghost"} {
			kit.Button(label, c.ButtonOptions{Kind: c.ButtonKind(kind), Icon: icons.ArrowRight}).
				OnClick(func() { last.Set(label + " pressed") })
		}
	})
	kit.Text(last, c.Code01).Role(ui.RoleStatus)
}

func buttonSizes(kit *c.UI) {
	ui.Row().Style(s.Gap(12), s.Wrap(true), s.Align(s.End)).Children(func() {
		for i, size := range []c.Size{c.XS, c.SM, c.MD, c.LG, c.XL, c.XXL} {
			name := []string{"XS", "SM", "MD", "LG", "XL", "XXL"}[i]
			kit.Button(name, c.ButtonOptions{Size: size}).OnClick(func() {
				ui.Current().AddToast(ui.Toast{Title: "Button size " + name})
			})
		}
	})
}

func iconButtons(kit *c.UI) {
	count := ui.NewSignal(1)
	ui.Row().Style(s.Gap(12), s.Align(s.Center), s.Wrap(true)).Children(func() {
		kit.IconButton("Remove one", icons.Subtract, c.ButtonOptions{Kind: c.Tertiary}).
			Disabled(func() bool { return count.Get() <= 0 }).OnClick(func() { count.Set(count.Peek() - 1) })
		kit.Text(func() string { return fmt.Sprint(count.Get()) }, c.Code02).Role(ui.RoleStatus)
		kit.IconButton("Add one", icons.Add).OnClick(func() { count.Set(count.Peek() + 1) })
		kit.IconButton("Reset counter", icons.Reset, c.ButtonOptions{Kind: c.Ghost}).OnClick(func() { count.Set(1) })
		kit.Button("Not available", c.ButtonOptions{Size: c.MD}).Disabled(true)
		kit.Link("Carbon guidelines", "https://carbondesignsystem.com/components/button/usage/")
	})
}

func validation(kit *c.UI) {
	name := ui.NewSignal("My project")
	kit.TextInput(name, c.FieldOptions{Label: "Project ID", Placeholder: "my-project",
		Helper: "Use lowercase letters and hyphens.", MaxLength: 32,
		Error: func() string {
			if strings.Contains(name.Get(), " ") {
				return "Replace spaces with hyphens."
			}
			return ""
		},
		Warning: func() string {
			if name.Get() != strings.ToLower(name.Get()) {
				return "Project IDs are converted to lowercase."
			}
			return ""
		}})
	kit.PasswordInput(ui.NewSignal(""), c.FieldOptions{Label: "Access key", Placeholder: "Enter an example value"})
	kit.Search(ui.NewSignal(""), c.FieldOptions{Label: "Search", Placeholder: "Press Escape to clear"})
}

func inputVariants(kit *c.UI) {
	kit.NumberInput(ui.NewSignal(3.), 1, 16, 1, c.FieldOptions{Label: "Instances", Helper: "Between 1 and 16"})
	kit.TextArea(ui.NewSignal(""), c.FieldOptions{Label: "Notes", Rows: 3, Placeholder: "Add deployment notes"})
	kit.TextInput(ui.NewSignal("eu-central"), c.FieldOptions{Label: "Region", ReadOnly: true})
	kit.TextInput(ui.NewSignal("Unavailable"), c.FieldOptions{Label: "Network", Disabled: true})
}

func choices(kit *c.UI) {
	kit.RadioGroup(ui.NewSignal(1), "Plan", []c.Choice[int]{
		{Value: 1, Label: "Standard"}, {Value: 2, Label: "Premium"}, {Value: 3, Label: "Private", Disabled: true},
	})
	ui.Row().Style(s.Align(s.Center), s.Gap(24), s.Wrap(true)).Children(func() {
		kit.Checkbox(ui.NewSignal(true), "Email reports")
		kit.TriStateCheckbox(ui.NewSignal(ui.CheckMixed), "Partial selection")
		kit.Toggle(ui.NewSignal(true), "Auto-save")
	})
	kit.Slider(ui.NewSignal(35.), "Capacity", c.SliderOptions{Step: 5, Format: func(v float64) string { return fmt.Sprintf("%.0f%%", v) }})
}

func pickers(kit *c.UI) {
	options := []c.Choice[string]{
		{Value: "ams", Label: "Amsterdam"}, {Value: "dal", Label: "Dallas"},
		{Value: "lon", Label: "London"}, {Value: "nrt", Label: "Tokyo"}, {Value: "par", Label: "Paris", Disabled: true},
	}
	kit.Select(ui.NewSignal("dal"), options, c.FieldOptions{Label: "Primary location"})
	kit.MultiSelect(ui.NewSignalFunc([]string{"ams", "nrt"}, slices.Equal[[]string]), options, c.FieldOptions{
		Label: "Replicas", Placeholder: "Select one or more locations"})
	kit.ComboBox(ui.NewSignal(""), options, c.FieldOptions{Label: "Find a location", Placeholder: "Type to filter"})
}

func dates(kit *c.UI) {
	start := time.Date(2026, 4, 15, 9, 30, 0, 0, time.Local)
	date := ui.NewSignal(start)
	period := ui.NewSignal(ui.DateRange{Start: start, End: start.AddDate(0, 0, 5)})
	kit.DatePicker(date, c.FieldOptions{Label: "Start date", Helper: "Use the arrow keys to browse."}, c.CalendarOptions{Layout: time.DateOnly})
	kit.TimePicker(date, c.FieldOptions{Label: "Start time"})
	kit.DateRangePicker(period, c.FieldOptions{Label: "Reporting period"}, c.CalendarOptions{Layout: "Jan 2, 2006"})
	kit.Text(func() string { return date.Get().Format("Mon, Jan 2 2006 · 15:04 MST") }, c.Code02)
}

func calendars(kit *c.UI) {
	date := time.Date(2026, 4, 15, 0, 0, 0, 0, time.Local)
	ui.Row().Style(s.Gap(32), s.Wrap(true), s.Align(s.Start)).Children(func() {
		kit.Calendar(ui.NewSignal(date), "Business days", c.CalendarOptions{
			DisabledDay: func(d time.Time) bool { return d.Weekday() == time.Saturday || d.Weekday() == time.Sunday },
		})
		kit.RangeCalendar(ui.NewSignal(ui.DateRange{Start: date, End: date.AddDate(0, 0, 6)}), "Range")
	})
}

func tabPanels(kit *c.UI) {
	kit.Tabs(ui.NewSignal(0), "Workspace", []c.Tab{
		{Label: "Overview", Icon: icons.Home, Content: func() { kit.Text("Select a tab with the left and right arrow keys.") }},
		{Label: "Settings", Icon: icons.Settings, Content: func() { kit.Toggle(ui.NewSignal(true), "Keep me signed in") }},
		{Label: "History", Disabled: true},
	}, c.TabsOptions{Contained: true})
}

func disclosures(kit *c.UI) {
	mode := ui.NewSignal(0)
	kit.ContentSwitcher(mode, "View", []string{"List", "Grid", "Map"})
	kit.Text(func() string { return []string{"List view", "Grid view", "Map view"}[mode.Get()] }, c.Code01)
	kit.Accordion("About this library", []c.Section{
		{Title: "Where does the state live?", Open: ui.NewSignal(true), Content: func() {
			kit.Text("Your application owns the signals. Pass the same signal to several controls to keep them in sync.")
		}},
		{Title: "Can I change the palette?", Content: func() { kit.Text("Yes. Customize a local UI before mounting it, or use Scope for a subtree.") }},
	})
}

func statusAndTags(kit *c.UI) {
	ui.Row().Style(s.Gap(24), s.Wrap(true)).Children(func() {
		kit.Status("Ready", c.Success)
		kit.Status("In progress", c.Info)
		kit.Status("Needs review", c.Warning)
		kit.Status("Failed", c.Error)
	})
	ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
		for i, name := range []string{"Gray", "Blue", "Cyan", "Teal", "Green", "Purple", "Magenta", "Red", "Cool gray", "Warm gray"} {
			kit.Tag(name, c.TagOptions{Color: c.TagColor(i)})
		}
	})
	removed := ui.NewSignal(false)
	ui.Show(removed, func() {
		kit.Link("Restore filter", "").OnClick(func() { removed.Set(false) })
	}, func() {
		kit.Tag("region:tokyo", c.TagOptions{Color: c.Blue, Outline: true, OnDismiss: func() { removed.Set(true) }})
	})
}

func notifications(kit *c.UI) {
	show := ui.NewSignal(true)
	ui.Show(show, func() {
		kit.InlineNotification(c.Notification{Kind: c.Warning, Title: "Connection lost", Message: "Your changes are held locally.", OnDismiss: func() { show.Set(false) }})
	}, func() { kit.Link("Show warning", "").OnClick(func() { show.Set(true) }) })
	kit.InlineNotification(c.Notification{Kind: c.Info, Title: "New release", Message: "A new build is available."})
	kit.Button("Show toast", c.ButtonOptions{Icon: icons.Notification, Size: c.MD}).OnClick(func() {
		ui.Current().AddToast(ui.Toast{Title: "Build complete", Description: "Your preview is ready.", Type: "success"})
	})
}

func progress(kit *c.UI) {
	value := ui.NewSignal(64.)
	kit.ProgressBar(value, "Upload")
	kit.Slider(value, "Adjust progress", c.SliderOptions{Step: 1})
	kit.ProgressBar(nil, "Syncing", c.ProgressOptions{Small: true})
	ui.Row().Style(s.Align(s.Center), s.Gap(16)).Children(func() {
		kit.Loading("Connecting")
		kit.Loading("Waiting", c.XS)
		ui.Column().Style(s.Grow(1), s.Gap(8)).Children(func() { kit.Skeleton(12); kit.Skeleton(12).Style(s.Width(s.Percent(70))) })
	})
}

func modals(kit *c.UI) {
	open := ui.NewSignal(false)
	name := ui.NewSignal("")
	kit.Button("Open modal", c.ButtonOptions{Icon: icons.Add}).OnClick(func() { open.Set(true) })
	kit.Modal(open, c.ModalOptions{Title: "Create workspace", Label: "Workspace", SubmitText: "Create",
		Body: func(sub *c.UI) {
			sub.TextInput(name, c.FieldOptions{Label: "Workspace name", Placeholder: "Enter a name"}).AutoFocus()
		},
		CanSubmit: func() bool { return strings.TrimSpace(name.Get()) != "" },
		OnSubmit: func() bool {
			ui.Current().AddToast(ui.Toast{Title: "Workspace created", Description: name.Peek(), Type: "success"})
			name.Set("")
			return true
		}, OnCancel: func() { name.Set("") }})
}

func menus(kit *c.UI) {
	action := ui.NewSignal("No action selected")
	items := []c.MenuItem{
		{Label: "Rename", Icon: icons.Edit, OnClick: func() { action.Set("Rename") }},
		{Label: "Duplicate", Icon: icons.Copy, OnClick: func() { action.Set("Duplicate") }},
		{Label: "Move", Disabled: true},
		{Label: "Delete", Danger: true, Divider: true, Icon: icons.TrashCan, OnClick: func() { action.Set("Delete") }},
	}
	ui.Row().Style(s.Gap(16), s.Align(s.Center), s.Wrap(true)).Children(func() {
		kit.MenuButton("Actions", items, c.ButtonOptions{Kind: c.Secondary})
		kit.OverflowMenu("More options", items)
		kit.Toggletip("About menus", "Use the arrow keys to move, Enter to choose, and Escape to close.")
	})
	kit.Text(action, c.Code01)
}

func tiles(kit *c.UI) {
	result := ui.NewSignal("Choose a service")
	c.AutoGrid(190, 16, func() {
		kit.ClickableTile("Open storage", func(sub *c.UI) {
			ui.Icon(icons.DataBase).Style(s.Size(24), s.TextColor(sub.IconPrimary))
			sub.Text("Object storage", c.Heading02)
			sub.Text("Open service")
		}).OnClick(func() { result.Set("Opened object storage") })
		kit.SelectableTile(ui.NewSignal(true), "Select compute", func(sub *c.UI) {
			ui.Icon(icons.BareMetalServer).Style(s.Size(24), s.TextColor(sub.IconPrimary))
			sub.Text("Compute", c.Heading02)
			sub.Text("Select this service")
		})
		kit.ExpandableTile(ui.NewSignal(false), "Storage class", func(sub *c.UI) {
			sub.Text("Standard · hot data")
		})
	})
	kit.Text(result, c.Code01)
}

func surfaces(kit *c.UI) {
	kit.Tile(func(next *c.UI) {
		next.Text("Layer 01", c.Heading02)
		next.TextInput(ui.NewSignal(""), c.FieldOptions{Label: "Field 02", Placeholder: "Enter a value"})
		next.Tile(func(inner *c.UI) {
			inner.Text("Layer 02", c.Heading02)
			inner.CodeSnippet("kit := carbon.New(carbon.White)\nkit.Apply()")
		})
	})
}

func rows(kit *c.UI) {
	type row struct{ Name, Zone string }
	data := []row{{"Web", "Dallas"}, {"API", "London"}, {"Worker", "Tokyo"}}
	name := func(r row) string { return r.Name }
	query := ui.NewSignal("")
	kit.Search(query, c.FieldOptions{Label: "Filter", HideLabel: true, Placeholder: "Filter rows"})
	kit.DataTable(c.TableOptions[row]{
		Label: "Services", Rows: func() []row { return data }, Key: name, Query: query,
		Selected: ui.NewSet[string](), PageSize: 2,
		Columns: []c.Column[row]{
			{Title: "Name", Text: name, Sortable: true},
			{Title: "Zone", Text: func(r row) string { return r.Zone }, Sortable: true},
		},
	})
}

func stages(kit *c.UI) {
	current := ui.NewSignal(1)
	steps := []c.Step{
		{Label: "Account"}, {Label: "Plan"}, {Label: "Details", Description: "Optional"}, {Label: "Review"},
	}
	kit.ProgressIndicator(current, "Setup", steps, c.ProgressIndicatorOptions{OnSelect: current.Set})
	ui.Row().Style(s.Gap(12), s.Wrap(true)).Children(func() {
		kit.Button("Back", c.ButtonOptions{Kind: c.Secondary, Size: c.MD}).Disabled(func() bool { return current.Get() == 0 }).OnClick(func() { current.Set(current.Peek() - 1) })
		kit.Button("Next", c.ButtonOptions{Size: c.MD, Icon: icons.ArrowRight}).Disabled(func() bool { return current.Get() == len(steps) }).OnClick(func() { current.Set(current.Peek() + 1) })
	})
	state := ui.NewMemo(func() c.Kind {
		if current.Get() == len(steps) {
			return c.Success
		}
		return c.Info
	})
	kit.InlineLoading(func() string {
		if state.Get() == c.Success {
			return "Setup complete"
		}
		return "Setup in progress"
	}, state)
}

func popovers(kit *c.UI) {
	ui.Row().Style(s.Gap(24), s.Align(s.Center), s.Wrap(true)).Children(func() {
		kit.Popover(ui.NewSignal(false), "Filters", func(sub *c.UI, close func()) {
			sub.Text("Show resources", c.Heading01)
			sub.Checkbox(ui.NewSignal(true), "Public")
			sub.Checkbox(ui.NewSignal(false), "Archived")
			sub.Button("Done", c.ButtonOptions{Size: c.SM}).OnClick(close)
		}, c.PopoverOptions{Button: c.ButtonOptions{Kind: c.Tertiary, Icon: icons.Filter}})
		kit.AILabel("About this recommendation", func(sub *c.UI, close func()) {
			sub.Text("How this was generated", c.Heading02)
			sub.Text("Example disclosure for a model-assisted recommendation. No data is sent to a model in this demo.")
			sub.Link("Close explanation", "").OnClick(close)
		})
	})
}

func upload(kit *c.UI) {
	files := ui.NewSignalFunc([]string{}, slices.Equal[[]string])
	kit.FileUploader(files, c.FileUploaderOptions{
		Label: "Attachments", Helper: "Choose up to three files. This example keeps only the paths.", MaxFiles: 3,
		Browse: func() ([]string, error) {
			return mygo.Dialog.Open(mygo.OpenDialogOptions{Title: "Choose attachments", Multiple: true})
		},
	})
	kit.Text(func() string { return fmt.Sprintf("%d / 3 selected", len(files.Get())) }, c.Code01)
}

func form(kit *c.UI) {
	name := ui.NewSignal("")
	daily := ui.NewSignal(true)
	weekly := ui.NewSignal(false)
	saved := ui.NewSignal("")
	kit.Form(c.FormOptions{Label: "Report delivery", SubmitText: "Save preferences",
		CanSubmit: func() bool { return strings.TrimSpace(name.Get()) != "" && (daily.Get() || weekly.Get()) },
		OnSubmit: func() {
			kinds := []string{}
			if daily.Peek() {
				kinds = append(kinds, "daily")
			}
			if weekly.Peek() {
				kinds = append(kinds, "weekly")
			}
			saved.Set(name.Peek() + " · " + strings.Join(kinds, ", "))
		},
	}, func(submit func()) {
		kit.TextInput(name, c.FieldOptions{Label: "Recipient", Placeholder: "Team name"}).OnSubmit(submit)
		kit.Fieldset("Reports", func() {
			kit.Checkbox(daily, "Daily summary")
			kit.Checkbox(weekly, "Weekly digest")
		})
	})
	kit.Text(saved).Role(ui.RoleStatus)
}

func columns(kit *c.UI) {
	kit.Grid(func(grid c.Grid) {
		for _, name := range []string{"One", "Two", "Three", "Four"} {
			grid.Cell(c.Span{Small: 4, Medium: 4, Large: 4}, func() {
				kit.Tile(func(sub *c.UI) { sub.Text(name, c.Heading02) })
			})
		}
	})
	kit.Text("Resize the window. The four tiles share one row on a 16-column grid, two rows on 8 columns, and stack on 4 columns.")
}

func spacing(kit *c.UI) {
	for i, width := range []float32{c.Space01, c.Space02, c.Space03, c.Space04, c.Space05, c.Space06, c.Space07, c.Space08, c.Space09, c.Space10, c.Space11, c.Space12, c.Space13} {
		ui.Row().Style(s.Align(s.Center), s.Gap(16)).Children(func() {
			kit.Text(fmt.Sprintf("Space%02d", i+1), c.Code02)
			ui.Box().Style(s.Background(kit.Interactive), s.Height(16), s.Width(width))
			kit.Text(fmt.Sprintf("%.0f", width), c.Code01)
		})
	}
}

func tree(kit *c.UI) {
	type node struct {
		Name     string
		Children []node
	}
	roots := []node{
		{"Workspace", []node{
			{"Design", []node{{"Tokens", nil}, {"Typography", nil}}},
			{"Components", []node{{"Button", nil}, {"Checkbox", nil}}},
			{"README.md", nil},
		}},
	}
	name := func(n node) string { return n.Name }
	selected := ui.NewSignal("Tokens")
	kit.TreeView(roots, c.TreeOptions[node, string]{
		Label: "Project tree", Key: name, Text: name, Children: func(n node) []node { return n.Children },
		Icon: func(n node) *ui.SVG {
			if n.Children != nil {
				return icons.Folder
			}
			return icons.Document
		},
		Expanded: ui.NewSet("Workspace", "Design"), Selected: selected, Height: 256,
	})
	kit.Text(func() string { return "Selected · " + selected.Get() }, c.Code01)
}

func structured(kit *c.UI) {
	selected := ui.NewSignal("team")
	kit.StructuredList("Choose plan", []string{"Plan", "Storage", "Retention"}, []c.StructuredRow{
		{ID: "free", Cells: []string{"Free", "2 GB", "7 days"}},
		{ID: "team", Cells: []string{"Team", "200 GB", "90 days"}},
		{ID: "business", Cells: []string{"Business", "2 TB", "1 year"}},
	}, c.StructuredListOptions{Selected: selected})
}

func contained(kit *c.UI) {
	selected := ui.NewSignal("")
	kit.ContainedList("Recent projects", []c.ListItem{
		{Label: "Atlas", Description: "Updated today", Icon: icons.Folder, OnClick: func() { selected.Set("Atlas") }},
		{Label: "Voyager", Description: "Updated yesterday", Icon: icons.Folder, OnClick: func() { selected.Set("Voyager") }},
	})
	kit.Text(selected, c.Code01)
	kit.List("Steps", []string{"Open a project.", "Choose the region.", "Review the changes."}, c.ListOptions{Ordered: true})
}
