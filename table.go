package carbon

import (
	"fmt"
	"slices"
	"strings"

	"github.com/AkagiYui/carbon-mygo-ui/icons"
	"github.com/Cyenoch/mygoui/headless"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Column describes a Carbon data column. Text supplies the default cell,
// searchable text and the fallback sort key. Render overrides the visual.
// Compare follows the same ordering contract as cmp.Compare.
type Column[T any] struct {
	ID, Title       string
	Width, MinWidth float32
	Align           s.Alignment
	Text            func(T) string
	Render          func(T)
	Sortable        bool
	Compare         func(a, b T) int
}

func (col Column[T]) id() string { return or(col.ID, col.Title) }
func (col Column[T]) width() float32 {
	if col.Width > 0 {
		return max(col.MinWidth, col.Width)
	}
	return or(col.MinWidth, float32(112))
}
func (col Column[T]) style() s.Attr {
	align := or(col.Align, s.Start)
	size := s.Of(s.Grow(1), s.Basis(0), s.MinWidth(col.width()))
	if col.Width > 0 {
		size = s.Of(keep, s.Width(col.width()))
	}
	return s.Of(size, s.Height(s.Fill), s.Direction(s.Horizontal), s.Align(s.Center),
		s.Justify(align), s.PaddingX(16), s.Overflow(s.Clip))
}

// TableOptions describes an in-memory, paged table. Rows is reactive. Key
// must return a stable, unique string for each record. Supply Selected to
// add checkboxes. Page is one-based. PageSize defaults to 10, or use a
// negative size to render all rows for small collections.
type TableOptions[T any] struct {
	Label     string
	Rows      func() []T
	Key       func(T) string
	Columns   []Column[T]
	RowLabel  func(T) string
	Selected  *ui.Set[string]
	Page      *ui.Signal[int]
	PageSize  int
	Sort      *ui.Signal[ui.SortOrder]
	Query     *ui.Signal[string]
	Size      Size
	Zebra     bool
	EmptyText string
}

func (o TableOptions[T]) filtered() []T {
	rows := o.Rows()
	var query string
	if o.Query != nil {
		query = strings.ToLower(strings.TrimSpace(o.Query.Get()))
	}
	if query != "" {
		matches := make([]T, 0)
		for _, row := range rows {
			for _, col := range o.Columns {
				if col.Text != nil && strings.Contains(strings.ToLower(col.Text(row)), query) {
					matches = append(matches, row)
					break
				}
			}
		}
		rows = matches
	}
	order := o.Sort.Get()
	if order.Column == "" {
		return rows
	}
	for _, col := range o.Columns {
		if col.id() != order.Column || !col.Sortable {
			continue
		}
		compare := col.Compare
		if compare == nil {
			compare = func(a, b T) int { return strings.Compare(col.Text(a), col.Text(b)) }
		}
		if query == "" {
			rows = slices.Clone(rows)
		}
		slices.SortStableFunc(rows, func(a, b T) int {
			if order.Descending {
				return compare(b, a)
			}
			return compare(a, b)
		})
		break
	}
	return rows
}

// PageRange returns a safe half-open slice range for a one-based page.
// The last partial page and the empty state both have a valid range.
func PageRange(total, page, pageSize int) (start, end int) {
	if total <= 0 {
		return 0, 0
	}
	if pageSize <= 0 {
		return 0, total
	}
	page = min(max(page, 1), pageCount(total, pageSize))
	start = (page - 1) * pageSize
	return start, start + min(total-start, pageSize)
}

func pageCount(total, pageSize int) int {
	if pageSize <= 0 || total <= 0 {
		return 1
	}
	return 1 + (total-1)/pageSize
}

// Pagination binds to a one-based page number. A shrinking source clamps
// the number to the last available page, including the empty state (page 1).
func (c *UI) Pagination(page *ui.Signal[int], total func() int, pageSize int) ui.Element {
	if pageSize <= 0 {
		panic("carbon: pageSize must be positive")
	}
	pages := func() int { return pageCount(total(), pageSize) }
	type bounds struct{ page, count int }
	ui.Watch(func() bounds { return bounds{page.Get(), pages()} }, func(b, _ bounds) {
		if value := max(1, min(b.page, b.count)); value != b.page {
			page.Set(value)
		}
	})
	l := c.Layer()
	return ui.Row().Role(ui.RoleNavigation).Label(c.Labels.Page).BaseStyle(rowLayout, s.Width(s.Fill), s.Height(40), keep,
		s.Background(l.Surface), s.TextColor(c.TextSecondary), BodyCompact01.Attr()).Children(func() {
		ui.Text(func() string {
			n := max(0, total())
			if n == 0 {
				return "0"
			}
			start, end := PageRange(n, page.Get(), pageSize)
			return fmt.Sprintf("%d–%d %s %d", start+1, end, c.Labels.Of, n)
		}).Style(s.PaddingX(16), s.SingleLine(true), s.Grow(1))
		ui.Text(func() string { return fmt.Sprintf("%d / %d", max(1, min(page.Get(), pages())), pages()) }).Style(s.PaddingX(16), s.NoWrap(true))
		button := func(name string, svg *ui.SVG, delta int) {
			b := c.quietAction(headless.Button(name), 40).Style(s.BorderWidth(0, 0, 0, 1), s.BorderColor(l.Border))
			b.Disabled(func() bool {
				if delta < 0 {
					return page.Get() <= 1
				}
				return page.Get() >= pages()
			}).
				OnClick(func() { page.Set(max(1, min(page.Peek()+delta, ui.Untrack(pages)))) }).
				Children(func() { glyph(svg, 16) })
			c.Tooltip(b, name)
		}
		button(c.Labels.Previous, icons.ChevronLeft, -1)
		button(c.Labels.Next, icons.ChevronRight, 1)
	})
}

// DataTable renders the current page and fixed column headers. The inner
// scroller preserves alignment on narrow windows. Sort cycles through
// ascending, descending and source order without mutating the input slice.
func (c *UI) DataTable[T any](o TableOptions[T]) ui.Element {
	if o.Rows == nil || o.Key == nil || len(o.Columns) == 0 {
		panic("carbon: DataTable requires Rows, Key and Columns")
	}
	if o.Sort == nil {
		o.Sort = ui.NewSignal(ui.SortOrder{})
	}
	if o.Page == nil {
		o.Page = ui.NewSignal(1)
	}
	o.PageSize = or(o.PageSize, 10)
	width := float32(0)
	ids := make(map[string]bool)
	for _, col := range o.Columns {
		if col.id() == "" || ids[col.id()] {
			panic("carbon: table column IDs must be unique and nonempty")
		}
		if col.Text == nil && col.Render == nil {
			panic("carbon: missing Text or Render for " + col.id())
		}
		if col.Sortable && col.Text == nil && col.Compare == nil {
			panic("carbon: missing sort key for " + col.id())
		}
		ids[col.id()] = true
		width += col.width()
	}
	if o.Selected != nil {
		width += 48
	}
	if o.Query != nil {
		mounted := false
		ui.Watch(o.Query.Get, func(_, _ string) {
			if mounted {
				o.Page.Set(1)
			}
			mounted = true
		})
	}
	all := ui.NewMemoFunc(o.filtered, nil)
	total := func() int { return len(all.Get()) }
	visible := ui.NewMemoFunc(func() []T {
		rows := all.Get()
		start, end := PageRange(len(rows), o.Page.Get(), o.PageSize)
		return rows[start:end]
	}, nil)
	l := c.Layer()
	h := o.Size.height(LG, XS, XL)
	root := ui.Column().BaseStyle(s.Width(s.Fill), s.MinWidth(0), keep)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Overflow(s.ScrollX), keep).Children(func() {
			table := ui.Column().Role(ui.RoleTable).Label(o.Label).Style(s.Width(width), s.MinWidth(s.Fill), keep, s.Background(l.Surface))
			cols := len(o.Columns)
			if o.Selected != nil {
				cols++
				table.Multiselectable(true)
			}
			table.ColumnCount(cols)
			ui.Effect(func() { table.RowCount(total() + 1) })
			table.Children(func() {
				ui.Row().Role(ui.RoleRow).RowIndex(1).Style(keep, s.Height(h), s.Background(l.Accent), s.Align(s.Center)).Children(func() {
					if o.Selected != nil {
						c.checkPage(o, visible)
					}
					for _, col := range o.Columns {
						c.columnHeader(col, o.Sort, o.Page)
					}
				})
				ui.Dynamic(func() {
					rows := visible.Get()
					start, _ := PageRange(total(), o.Page.Get(), o.PageSize)
					if len(rows) == 0 {
						ui.Row().Style(s.Height(max(48, h)), s.Align(s.Center), s.PaddingX(16)).Children(func() {
							c.Text(or(o.EmptyText, c.Labels.Empty)).Role(ui.RoleStatus).Style(s.TextColor(c.TextSecondary))
						})
						return
					}
					seen := make(map[string]bool, len(rows))
					for i, row := range rows {
						key := o.Key(row)
						if seen[key] {
							panic("carbon: duplicate row key: " + key)
						}
						seen[key] = true
						c.tableRow(o, row, key, start+i, h)
					}
				})
			})
		})
		if o.PageSize > 0 {
			c.Pagination(o.Page, total, o.PageSize)
		}
	})
	return root
}

func (c *UI) columnHeader[T any](col Column[T], order *ui.Signal[ui.SortOrder], page *ui.Signal[int]) {
	l := c.Layer()
	header := ui.Row().Role(ui.RoleColumnHeader).Label(col.Title).Style(col.style(), HeadingCompact01.Attr(), s.TextColor(c.TextPrimary), s.Gap(8))
	if col.Sortable {
		header.Focusable().Style(pointer, fast, s.Hover(s.Background(l.AccentHover)), s.Pressed(s.Background(l.AccentActive))).
			OnClick(func() {
				next := ui.SortOrder{Column: col.id()}
				if prev := order.Peek(); prev.Column == col.id() {
					if prev.Descending {
						next = ui.SortOrder{}
					} else {
						next.Descending = true
					}
				}
				order.Set(next)
				page.Set(1)
			})
		ui.Effect(func() {
			dir := ui.SortNone
			if current := order.Get(); current.Column == col.id() {
				if current.Descending {
					dir = ui.SortDescending
				} else {
					dir = ui.SortAscending
				}
			}
			header.Sort(dir)
		})
	}
	header.Children(func() {
		ui.Text(col.Title).Style(s.SingleLine(true)).TooltipTruncated()
		if col.Sortable {
			ui.Dynamic(func() {
				current := order.Get()
				icon := icons.ChevronSort
				if current.Column == col.id() {
					if current.Descending {
						icon = icons.ArrowDown
					} else {
						icon = icons.ArrowUp
					}
				}
				glyph(icon, 16).Style(s.TextColor(c.IconSecondary))
			})
		}
	})
}

func (c *UI) tableRow[T any](o TableOptions[T], row T, key string, index int, h float32) {
	l := c.Layer()
	bg := l.Surface
	if o.Zebra && index%2 == 1 {
		bg = l.Canvas
	}
	el := ui.Row().Role(ui.RoleRow).RowIndex(index+2).Style(s.Height(h), s.Align(s.Center), keep,
		s.Background(bg), s.Hover(s.Background(l.Hover)), s.BorderWidth(0, 0, 1, 0), s.BorderColor(c.Next().Layer().Border))
	if o.Selected != nil {
		checked := func() bool { return o.Selected.Has(key) }
		el.AccessSelected(checked).Style(s.When(checked, s.Background(l.Selected), s.Hover(s.Background(l.SelectedHover))))
	}
	el.Children(func() {
		if o.Selected != nil {
			label := key
			if o.RowLabel != nil {
				label = o.RowLabel(row)
			}
			name := c.Labels.SelectRow + " " + label
			checked := func() bool { return o.Selected.Has(key) }
			c.tableCheckbox(name, checked, nil, func() { o.Selected.Toggle(key) })
		}
		for _, col := range o.Columns {
			ui.Row().Role(ui.RoleCell).Style(col.style()).Children(func() {
				if col.Render != nil {
					col.Render(row)
				} else {
					c.Text(col.Text(row), BodyCompact01).Style(s.SingleLine(true)).TooltipTruncated()
				}
			})
		}
	})
}

func (c *UI) tableCheckbox(label string, checked, mixed func() bool, activate func()) ui.Element {
	var check ui.Element
	ui.Row().Role(ui.RoleCell).Style(keep, s.Width(48), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
		b := headless.Button(label).Role(ui.RoleCheckBox).Checked(checked).OnClick(activate)
		if mixed != nil {
			b.AccessMixed(mixed)
		}
		check = c.check(b, "", checked, mixed).Style(s.HitSlop(2, 8))
	})
	return check
}

func (c *UI) checkPage[T any](o TableOptions[T], visible ui.Reader[[]T]) {
	state := ui.NewMemo(func() ui.CheckState {
		rows := visible.Get()
		n := 0
		for _, row := range rows {
			if o.Selected.Has(o.Key(row)) {
				n++
			}
		}
		if n == 0 {
			return ui.CheckOff
		}
		if n == len(rows) {
			return ui.CheckOn
		}
		return ui.CheckMixed
	})
	c.tableCheckbox(c.Labels.All, func() bool { return state.Get() == ui.CheckOn }, func() bool { return state.Get() == ui.CheckMixed }, func() {
		on := state.Peek() != ui.CheckOn
		for _, row := range ui.Untrack(visible.Get) {
			o.Selected.Set(o.Key(row), on)
		}
	}).Disabled(func() bool { return len(visible.Get()) == 0 })
}
