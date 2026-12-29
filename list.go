package carbon

import (
	"strconv"

	"github.com/AkagiYui/carbon-mygo-ui/icons"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ListOptions enables numeric markers instead of dashes.
type ListOptions struct{ Ordered bool }

// List renders a short list of text items.
func (c *UI) List(label string, items []string, options ...ListOptions) ui.Element {
	o := one(options)
	return ui.Column().Role(ui.RoleList).Label(label).BaseStyle(s.Gap(4), s.Width(s.Fill), keep).Children(func() {
		for i, text := range items {
			marker := "–"
			if o.Ordered {
				marker = strconv.Itoa(i+1) + "."
			}
			ui.Row().Role(ui.RoleListItem).PositionInSet(i+1, len(items)).Style(s.Gap(8), s.Align(s.Start)).Children(func() {
				c.Text(marker).AccessHidden(true).Style(keep)
				c.Text(text).Style(s.MinWidth(0))
			})
		}
	})
}

// ListItem describes a contained list row. If OnClick is set the whole row
// is a button, otherwise the row only presents information.
type ListItem struct {
	Label, Description string
	Icon               *ui.SVG
	OnClick            func()
	Disabled           bool
}

// ContainedList presents a compact, titled group of rows.
func (c *UI) ContainedList(title string, items []ListItem) ui.Element {
	l := c.Layer()
	return ui.Column().Role(ui.RoleList).Label(title).BaseStyle(s.Width(s.Fill), keep).Children(func() {
		c.Text(title, Heading01).Role(ui.RoleHeading).Style(s.Padding(14, 16), s.Background(l.Surface))
		for i, item := range items {
			ui.Column().Role(ui.RoleListItem).PositionInSet(i+1, len(items)).Style(s.BorderWidth(0, 0, 1, 0), s.BorderColor(l.Border)).Children(func() {
				var row ui.Element
				if item.OnClick != nil {
					row = headless.Button(item.Label).OnClick(item.OnClick).Style(pointer, fast, s.Hover(s.Background(c.BackgroundHover)), s.Pressed(s.Background(c.BackgroundActive)))
				} else {
					row = ui.Row()
				}
				row.Disabled(item.Disabled).Style(s.Align(s.Center), s.Justify(s.Start), s.Gap(12), s.Padding(10, 16), s.Width(s.Fill), s.MinHeight(40),
					s.TextColor(c.IconPrimary), s.Disabled(s.TextColor(c.IconDisabled))).Children(func() {
					if item.Icon != nil {
						glyph(item.Icon, 16)
					}
					ui.Column().Style(s.MinWidth(0), s.Grow(1), s.Gap(4)).Children(func() {
						c.Text(item.Label).Style(s.SingleLine(true)).TooltipTruncated()
						if item.Description != "" {
							c.Text(item.Description, Label01).Style(s.TextColor(c.TextSecondary), s.Disabled(s.TextColor(c.TextDisabled)))
						}
					})
					if item.OnClick != nil {
						glyph(icons.ChevronRight, 16)
					}
				})
			})
		}
	})
}

// StructuredListOptions adds single selection to a structured list.
// Each row needs a unique ID. Rows without a label use their first cell.
type StructuredListOptions struct{ Selected *ui.Signal[string] }

// StructuredRow contains a short set of text cells. The first cell is
// emphasized. The compact two-dimensional layout also supports long text.
type StructuredRow struct {
	ID, Label string
	Cells     []string
	Disabled  bool
}

// StructuredList displays comparable attributes, with optional keyboard
// selection. Use DataTable for sorting, pagination or multi-selection.
func (c *UI) StructuredList(label string, headers []string, rows []StructuredRow, options ...StructuredListOptions) ui.Element {
	selected := one(options).Selected
	if len(headers) == 0 {
		panic("carbon: StructuredList needs at least one column")
	}
	ids := make(map[string]bool, len(rows))
	for _, row := range rows {
		if len(row.Cells) != len(headers) {
			panic("carbon: structured cell count must match headers")
		}
		if selected != nil && (row.ID == "" || ids[row.ID]) {
			panic("carbon: structured row IDs must be unique and nonempty")
		}
		ids[row.ID] = true
	}
	view := ui.Row().BaseStyle(rowLayout, s.Width(s.Fill), s.MinWidth(0), s.Overflow(s.ScrollX), keep)
	inner := ui.Element{}
	view.Children(func() {
		width := float32(len(headers)) * 132
		if selected != nil {
			width += 40
		}
		inner = ui.Column().Style(s.Width(width), s.MinWidth(s.Fill), keep)
		if selected == nil {
			inner.Role(ui.RoleTable).Label(label).ColumnCount(len(headers)).RowCount(len(rows) + 1)
		}
		inner.Children(func() {
			cells := func(texts []string, header bool) {
				for i, cell := range texts {
					font := Body01
					if header || i == 0 {
						font = Heading01
					}
					element := c.Text(cell, font).Style(s.MinWidth(0), s.Grow(1), s.Basis(0), s.PaddingX(16))
					if selected == nil {
						if header {
							element.Role(ui.RoleColumnHeader)
						} else {
							element.Role(ui.RoleCell)
						}
					}
				}
			}
			top := ui.Row().Style(s.Align(s.Start), s.PaddingY(12), s.BorderWidth(0, 0, 1, 0), s.BorderColor(c.Layer().BorderStrong))
			if selected == nil {
				top.Role(ui.RoleRow).RowIndex(1)
			}
			top.Children(func() {
				cells(headers, true)
				if selected != nil {
					ui.Box().Style(s.Width(40), keep)
				}
			})
			draw := func(radio func(string, string) ui.Element) {
				for i, row := range rows {
					var line ui.Element
					if radio == nil {
						line = ui.Row().Role(ui.RoleRow).RowIndex(i + 2)
					} else {
						line = radio(row.ID, or(row.Label, row.Cells[0])).Style(pointer, s.Hover(s.Background(c.BackgroundHover)), s.Checked(s.Background(c.BackgroundSelected)))
					}
					line.Disabled(row.Disabled).Style(s.Align(s.Start), s.Justify(s.Start), s.Width(s.Fill), s.MinHeight(52), s.PaddingY(16),
						s.BorderWidth(0, 0, 1, 0), s.BorderColor(c.Layer().Border)).Children(func() {
						cells(row.Cells, false)
						if selected != nil {
							ui.Box().Style(s.Width(40), s.PaddingTop(2), keep).Children(func() {
								glyph(icons.CheckmarkFilled, 16).Style(s.TextColor(c.IconPrimary), s.Disabled(s.TextColor(c.IconDisabled))).Hidden(func() bool { return selected.Get() != row.ID })
							})
						}
					})
				}
			}
			if selected != nil {
				headless.RadioGroup(selected, label, draw).Style(s.Direction(s.Vertical), s.Width(s.Fill), s.Gap(0))
			} else {
				draw(nil)
			}
		})
	})
	return view
}

// TreeOptions configures a native, virtualized tree. Keys must be stable
// and unique across all branches. Children returns nil for leaf nodes.
// An empty, non-nil slice represents an expandable empty branch.
type TreeOptions[T any, K comparable] struct {
	Label      string
	Key        func(T) K
	Text       func(T) string
	Children   func(T) []T
	Icon       func(T) *ui.SVG
	Selected   *ui.Signal[K]
	Expanded   *ui.Set[K]
	OnActivate func(T)
	Size       Size
	Height     float32
}

// TreeView supports native arrow navigation, type-ahead, disclosure,
// selection and activation. Height bounds the virtual viewport.
func (c *UI) TreeView[T any, K comparable, V ui.ListValue[T]](roots V, o TreeOptions[T, K]) *ui.TreeElement[T, K] {
	if o.Key == nil || o.Text == nil || o.Children == nil {
		panic("carbon: TreeView needs Key, Text and Children")
	}
	h := o.Size.height(SM, XS, LG)
	tree := headless.TreeView(roots, o.Key, o.Children, func(item T, r ui.TreeRow) {
		r.Element().Style(s.Align(s.Center), s.Justify(s.Start), s.Gap(0), s.PaddingRight(16), s.TextColor(c.TextPrimary),
			s.Hover(s.Background(c.BackgroundHover)), s.When(r.Selected, s.Background(c.BackgroundSelected), s.TextColor(c.TextPrimary)),
			s.When(r.Focused, s.BorderWidth(0, 0, 0, 3), s.BorderColor(c.BorderInteractive)))
		if o.Icon != nil {
			if icon := o.Icon(item); icon != nil {
				glyph(icon, 16).Style(s.MarginRight(8))
			}
		}
		ui.Text(o.Text(item)).Style(BodyCompact01.Attr(), s.SingleLine(true), s.When(r.Selected, s.FontWeight(s.Semibold))).TooltipTruncated()
	}, headless.TreeOptions[T, K]{Label: o.Label, ItemLabel: o.Text, Expanded: o.Expanded, Prefix: func(r ui.TreeRow) {
		ui.Box().Style(s.Width(float32(r.Depth())*16+4), keep)
		arrow := r.Arrow().Style(s.Width(32), s.Height(h), s.Align(s.Center), s.Justify(s.Center), keep)
		if r.HasChildren() {
			arrow.Style(pointer).Children(func() { glyph(icons.ChevronRight, 16).Style(fast, s.When(r.Expanded, s.Rotate(90))) })
		}
	}})
	tree.RowHeight(h).Style(s.Width(s.Fill), s.Height(or(o.Height, float32(256))), s.MinWidth(0), keep)
	if o.Selected != nil {
		tree.Select(o.Selected)
	}
	if o.OnActivate != nil {
		tree.OnActivate(o.OnActivate)
	}
	return tree
}
