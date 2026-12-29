package gallery

import (
	"fmt"
	"slices"
	"strings"

	c "github.com/AkagiYui/carbon-mygo-ui"
	"github.com/AkagiYui/carbon-mygo-ui/icons"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var regions = []c.Choice[string]{
	{Value: "Dallas", Label: "Dallas"}, {Value: "Frankfurt", Label: "Frankfurt"},
	{Value: "London", Label: "London"}, {Value: "Tokyo", Label: "Tokyo"},
}

type service struct {
	Name, Status, Region, Runtime string
	Backups                       bool
}

type serviceSet struct {
	rows                   *ui.Signal[[]service]
	name, region, query    *ui.Signal[string]
	active, backups, zebra *ui.Signal[bool]
	selected               *ui.Set[string]
	page                   *ui.Signal[int]
	sort                   *ui.Signal[ui.SortOrder]
}

func newServices() *serviceSet {
	return &serviceSet{
		rows: ui.NewSignalFunc([]service{
			{"api-gateway", "Running", "Dallas", "Go", true},
			{"event-stream", "Updating", "Frankfurt", "Node.js", true},
			{"image-worker", "Running", "Tokyo", "Python", false},
			{"search-index", "Stopped", "London", "Go", false},
			{"audit-logs", "Running", "Tokyo", "Rust", true},
			{"model-inference", "Running", "Frankfurt", "Python", true},
			{"notification-hub", "Updating", "London", "Go", false},
			{"cache-router", "Running", "Dallas", "Rust", false},
		}, slices.Equal[[]service]),
		name: ui.NewSignal(""), region: ui.NewSignal("Dallas"), query: ui.NewSignal(""),
		active: ui.NewSignal(true), backups: ui.NewSignal(true), zebra: ui.NewSignal(false),
		selected: ui.NewSet[string](), page: ui.NewSignal(1), sort: ui.NewSignal(ui.SortOrder{}),
	}
}

func (a *catalog) tableDemo(compact bool) {
	d := a.services
	create, remove := ui.NewSignal(false), ui.NewSignal(false)
	stack(0, func() {
		ui.Row().Style(s.Align(s.Center), s.Background(a.Layer().Surface), s.Width(s.Fill), s.NoShrink(true)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
				a.Search(d.query, c.FieldOptions{Label: "Search services", Placeholder: "Search services", HideLabel: true, Size: c.LG})
			})
			ui.Show(func() bool { return d.selected.Len() > 0 }, func() {
				a.Button(func() string { return fmt.Sprintf("Delete (%d)", d.selected.Len()) }, c.ButtonOptions{Kind: c.Danger, Icon: icons.TrashCan}).OnClick(func() { remove.Set(true) })
			}, func() {
				a.Button("Add service", c.ButtonOptions{Icon: icons.Add}).OnClick(func() { create.Set(true) })
			})
		})
		name := func(r service) string { return r.Name }
		region := func(r service) string { return r.Region }
		runtime := func(r service) string { return r.Runtime }
		status := func(r service) string { return r.Status }
		backup := func(r service) string {
			if r.Backups {
				return "Daily"
			}
			return "Off"
		}
		size := 4
		if !compact {
			size = 6
		}
		ui.DynamicOn(d.zebra.Get, func(zebra bool) {
			a.DataTable(c.TableOptions[service]{Label: "Services", Rows: d.rows.Get, Key: name, Query: d.query, Page: d.page, PageSize: size, Sort: d.sort,
				Selected: d.selected, Size: c.MD, Zebra: zebra, EmptyText: "No matching services",
				Columns: []c.Column[service]{
					{Title: "Name", Text: name, MinWidth: 180, Sortable: true},
					{Title: "Status", Text: status, MinWidth: 134, Sortable: true, Render: func(r service) {
						kind := map[string]c.Kind{"Running": c.Success, "Updating": c.Info, "Stopped": c.Warning}[r.Status]
						a.Status(r.Status, kind)
					}},
					{Title: "Region", Text: region, Sortable: true, MinWidth: 132},
					{Title: "Runtime", Text: runtime, MinWidth: 128, Sortable: true, Render: func(r service) {
						color := map[string]c.TagColor{"Go": c.Blue, "Node.js": c.Teal, "Python": c.Purple, "Rust": c.Magenta}[r.Runtime]
						a.Tag(r.Runtime, c.TagOptions{Color: color})
					}},
					{Title: "Backups", Text: backup, Sortable: true, MinWidth: 124},
				}})
		})
	})
	if !compact {
		a.Toggle(d.zebra, "Zebra rows")
		a.Text("Select several rows to delete them. Search, sorting and selection are shared with the overview. All changes stay in this window.", c.Body01).Style(s.TextColor(a.TextSecondary))
	}

	duplicate := func() string {
		if slices.ContainsFunc(d.rows.Get(), func(r service) bool { return strings.EqualFold(r.Name, strings.TrimSpace(d.name.Get())) }) {
			return "This service name is already in use."
		}
		return ""
	}
	a.Modal(create, c.ModalOptions{Label: "Services", Title: "New service", SubmitText: "Add", CanSubmit: func() bool {
		return strings.TrimSpace(d.name.Get()) != "" && duplicate() == ""
	}, Body: func(kit *c.UI) {
		kit.TextInput(d.name, c.FieldOptions{Label: "Service name", Placeholder: "Enter a name", MaxLength: 48, Error: duplicate}).AutoFocus()
		kit.Select(d.region, regions, c.FieldOptions{Label: "Region"})
		kit.Checkbox(d.backups, "Daily backups")
		kit.Toggle(d.active, "Running")
	}, OnSubmit: func() bool {
		name := strings.TrimSpace(d.name.Peek())
		state := "Stopped"
		if d.active.Peek() {
			state = "Running"
		}
		row := service{name, state, d.region.Peek(), "Go", d.backups.Peek()}
		d.rows.Set(append([]service{row}, d.rows.Peek()...))
		d.name.Set("")
		d.page.Set(1)
		d.query.Set("")
		d.sort.Set(ui.SortOrder{})
		notify("Service added", name)
		return true
	}})
	a.Modal(remove, c.ModalOptions{Title: "Delete selected services?", Description: "This removes the selected rows from the example, including other pages.", Danger: true, SubmitText: "Delete", OnSubmit: func() bool {
		n := d.selected.PeekLen()
		d.rows.Set(slices.DeleteFunc(slices.Clone(d.rows.Peek()), func(r service) bool { return d.selected.PeekHas(r.Name) }))
		d.selected.Clear()
		notify("Services deleted", fmt.Sprintf("Removed %d services.", n))
		return true
	}})
}
