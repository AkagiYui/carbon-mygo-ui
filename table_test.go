package carbon_test

import (
	"cmp"
	"math"
	"slices"
	"testing"
	"time"

	c "github.com/AkagiYui/carbon-mygo-ui"
	"github.com/egoist/mygo/ui"
)

func TestPageRange(t *testing.T) {
	for _, v := range [][5]int{
		{0, 12, 10, 0, 0}, {49, -10, 10, 0, 10}, {49, 3, 10, 20, 30}, {49, 100, 10, 40, 49},
		{7, 2, 0, 0, 7}, {5, 1, -1, 0, 5}, {math.MaxInt, math.MaxInt, 2, math.MaxInt - 1, math.MaxInt},
	} {
		a, b := c.PageRange(v[0], v[1], v[2])
		if a != v[3] || b != v[4] {
			t.Errorf("range %v gave %d…%d", v, a, b)
		}
	}
}

func TestDataTableSelectionSortingAndFilter(t *testing.T) {
	type row struct {
		name     string
		priority int
	}
	source := []row{{"Zinc", 12}, {"Argon", 3}, {"Neon", 1}, {"Sulfur", 3}, {"Tin", 4}}
	initial := slices.Clone(source)
	rows := ui.NewSignalFunc(source, slices.Equal[[]row])
	query := ui.NewSignal("")
	sort := ui.NewSignal(ui.SortOrder{})
	selected := ui.NewSet[string]()
	page := ui.NewSignal(1)
	name := func(r row) string { return r.name }
	tt := mount(t, func(kit *c.UI) {
		kit.Search(query, c.FieldOptions{Label: "Search elements", HideLabel: true})
		kit.DataTable(c.TableOptions[row]{Label: "Elements", Rows: rows.Get, Key: name, Selected: selected, Sort: sort, Query: query, Page: page, PageSize: 2,
			Columns: []c.Column[row]{
				{Title: "Element", ID: "name", Text: name, Sortable: true},
				{Title: "Priority", Compare: func(a, b row) int { return cmp.Compare(a.priority, b.priority) }, Render: func(r row) { kit.Text("level") }, Sortable: true},
			}})
	})
	expect := func(left, right string) {
		t.Helper()
		tt.Advance(time.Second)
		a, ok := tt.Find(left)
		b, ok2 := tt.Find(right)
		if !ok || !ok2 || a.Y >= b.Y {
			t.Fatalf("expected %s over %s, got %q", left, right, tt.Texts())
		}
	}
	expect("Zinc", "Argon")
	click(t, tt, "Select row Zinc")
	if !access(t, tt, ui.RoleCheckBox, "Select all rows on this page").Mixed {
		t.Fatal("expected partial page selection")
	}
	click(t, tt, "Select all rows on this page")
	click(t, tt, "Next page")
	expect("Neon", "Sulfur")
	click(t, tt, "Select row Neon")
	if selected.PeekLen() != 3 || !selected.PeekHas("Argon") {
		t.Fatal("lost cross-page selection")
	}
	click(t, tt, "Element")
	expect("Argon", "Neon")
	if page.Peek() != 1 || sort.Peek().Column != "name" || !access(t, tt, ui.RoleCheckBox, "Select all rows on this page").Checked {
		t.Fatal("sort or page selection")
	}
	focus(t, tt, "Element")
	tt.Key(0, ui.KeyEnter)
	expect("Zinc", "Tin")
	tt.Key(0, ui.KeySpace)
	expect("Zinc", "Argon")
	click(t, tt, "Priority")
	expect("Neon", "Argon")
	if !slices.Equal(source, initial) {
		t.Fatalf("table mutated input %v", source)
	}
	click(t, tt, "Next page")
	click(t, tt, "Search elements")
	tt.Type("  iN ")
	expect("Tin", "Zinc")
	if page.Peek() != 1 {
		t.Fatal("query did not reset page")
	}
	tt.Type("XYZ")
	if !tt.HasExactText("No results") || !access(t, tt, ui.RoleCheckBox, "Select all rows on this page").Disabled {
		t.Fatal("empty table state")
	}
	click(t, tt, "Clear")
	click(t, tt, "Next page")
	click(t, tt, "Next page")
	rows.Set(source[:1])
	tt.Advance(time.Second)
	if page.Peek() != 1 || !tt.HasExactText("Zinc") {
		t.Fatalf("clamp page=%d, %q", page.Peek(), tt.Texts())
	}
	page.Set(-2)
	tt.Advance(time.Second)
	if page.Peek() != 1 {
		t.Fatalf("invalid page was not corrected: %d", page.Peek())
	}
}
