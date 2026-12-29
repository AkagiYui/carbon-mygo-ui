package carbon_test

import (
	"errors"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	c "github.com/AkagiYui/carbon-mygo-ui"
	"github.com/AkagiYui/carbon-mygo-ui/icons"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestFormSubmissionAndFieldset(t *testing.T) {
	busy := ui.NewSignal(false)
	name := ui.NewSignal("")
	agreed := ui.NewSignal(false)
	submits, cancels := 0, 0
	tt := mount(t, func(kit *c.UI) {
		kit.Form(c.FormOptions{Label: "Profile", Busy: busy.Get, CanSubmit: func() bool { return name.Get() != "" && agreed.Get() },
			OnSubmit: func() { submits++; busy.Set(true) }, OnCancel: func() { cancels++ }}, func(submit func()) {
			kit.TextInput(name, c.FieldOptions{Label: "Name"}).OnSubmit(submit)
			kit.Fieldset("Options", func() { kit.Checkbox(agreed, "Confirm name") })
		})
	})
	click(t, tt, "Name")
	tt.Type("Ada")
	tt.Key(0, ui.KeyEnter)
	if submits != 0 || !access(t, tt, ui.RoleButton, "Submit").Disabled {
		t.Error("Enter bypassed form validation")
	}
	click(t, tt, "Confirm name")
	click(t, tt, "Name")
	tt.Key(0, ui.KeyEnter)
	if submits != 1 || !access(t, tt, ui.RoleButton, "Submit").Disabled || !access(t, tt, ui.RoleCheckBox, "Confirm name").Disabled {
		t.Fatal("pending state")
	}
	busy.Set(false)
	tt.Advance(time.Second)
	click(t, tt, "Cancel")
	if cancels != 1 {
		t.Error("cancel")
	}
}

func TestFileUploaderDropAndRemove(t *testing.T) {
	paths := ui.NewSignalFunc([]string{}, slices.Equal[[]string])
	tt := mount(t, func(kit *c.UI) {
		kit.FileUploader(paths, c.FileUploaderOptions{Label: "Notes", MaxFiles: 2, Validate: func(path string) string {
			if !strings.HasSuffix(path, ".txt") {
				return "Text files only"
			}
			return ""
		}})
	})
	r, ok := tt.Find("Drop files here")
	if !ok {
		t.Fatal("missing drop zone")
	}
	drop := func(paths ...string) { tt.DropFiles(r.Center(), paths...); tt.Advance(time.Second) }
	drop("/input/note.txt", "/input/note.txt")
	if paths.Peek() == nil || !tt.HasExactText("note.txt") || len(paths.Peek()) != 1 {
		t.Fatalf("drop %v, %v", paths.Peek(), tt.Texts())
	}
	drop("/input/second.txt", "/input/last.png")
	if !tt.HasExactText("Text files only") || len(paths.Peek()) != 1 {
		t.Fatal("validation should reject the whole addition")
	}
	drop("/input/second.txt", "/input/third.txt")
	if !tt.HasExactText("Too many files") || len(paths.Peek()) != 1 {
		t.Fatal("batch size")
	}
	drop("/input/second.txt")
	click(t, tt, "Remove note.txt")
	if !slices.Equal(paths.Peek(), []string{"/input/second.txt"}) {
		t.Error("remove wrong file")
	}
}

func TestAsyncFilePicker(t *testing.T) {
	paths := ui.NewSignalFunc([]string{"old.txt"}, slices.Equal[[]string])
	requests := make(chan int, 3)
	requests <- 0
	requests <- 1
	requests <- 2
	tt := mount(t, func(kit *c.UI) {
		kit.FileUploader(paths, c.FileUploaderOptions{Prompt: "Browse", MaxFiles: 1, Browse: func() ([]string, error) {
			switch <-requests {
			case 0:
				return nil, nil
			case 1:
				return nil, errors.New("Cannot open picker")
			default:
				return []string{"new.txt"}, nil
			}
		}})
	})
	for i := range 3 {
		click(t, tt, "Browse")
		deadline := time.Now().Add(3 * time.Second)
		for access(t, tt, ui.RoleButton, "Browse").Disabled {
			if time.Now().After(deadline) {
				t.Fatal("pick did not finish")
			}
			runtime.Gosched()
			tt.Advance(time.Millisecond)
		}
		if i < 2 && !slices.Equal(paths.Peek(), []string{"old.txt"}) {
			t.Fatal("replaced on cancel or error")
		}
		if i == 1 && !tt.HasExactText("Cannot open picker") {
			t.Fatal("error message")
		}
	}
	if !slices.Equal(paths.Peek(), []string{"new.txt"}) || tt.HasExactText("Cannot open picker") {
		t.Fatal("replace and clear error")
	}
}

func TestTreeAndStructuredList(t *testing.T) {
	selected := ui.NewSignal("group")
	expanded := ui.NewSet[string]()
	plan := ui.NewSignal("a")
	tt := mount(t, func(kit *c.UI) {
		identity := func(s string) string { return s }
		kit.TreeView([]string{"group"}, c.TreeOptions[string, string]{
			Label: "Tree", Key: identity, Text: identity, Selected: selected, Expanded: expanded, Height: 144,
			Children: func(s string) []string {
				if s == "group" {
					return []string{"child", "other"}
				}
				return nil
			},
		})
		kit.StructuredList("Plan", []string{"Name", "Cost"}, []c.StructuredRow{{ID: "a", Cells: []string{"Free", "0"}}, {ID: "b", Cells: []string{"Team", "5"}}}, c.StructuredListOptions{Selected: plan})
		kit.List("Input", []string{"One", "Two"}, c.ListOptions{Ordered: true})
	})
	focus(t, tt, "Tree")
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyDown)
	if !expanded.PeekHas("group") || selected.Peek() != "child" {
		t.Fatalf("tree chose %q, expanded %v", selected.Peek(), expanded.PeekHas("group"))
	}
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyLeft)
	if expanded.PeekHas("group") || selected.Peek() != "group" {
		t.Fatal("tree did not collapse")
	}
	focus(t, tt, "Free")
	tt.Key(0, ui.KeyDown)
	if plan.Peek() != "b" {
		t.Fatalf("radio selection %s", plan.Peek())
	}
}

func TestStepsPopoverAndTile(t *testing.T) {
	selected := ui.NewSignal(false)
	expanded := ui.NewSignal(false)
	current := ui.NewSignal(0)
	status := ui.NewSignal(c.Info)
	show := ui.NewSignal(false)
	tt := mount(t, func(kit *c.UI) {
		kit.ProgressIndicator(current, "Setup", []c.Step{{Label: "Name"}, {Label: "Finish"}}, c.ProgressIndicatorOptions{OnSelect: current.Set})
		kit.InlineLoading("Saving", status)
		kit.Popover(show, "Settings", func(sub *c.UI, close func()) {
			sub.Button("Done").OnClick(close)
		})
		kit.AILabel("Explanation", func(sub *c.UI, close func()) { sub.Text("Source information") })
		kit.SelectableTile(selected, "Product", func(sub *c.UI) { sub.Text("One") })
		kit.ExpandableTile(expanded, "More", func(sub *c.UI) { sub.Text("Additional details") })
	})
	click(t, tt, "Finish")
	if current.Peek() != 1 {
		t.Error("step")
	}
	status.Set(c.Success)
	click(t, tt, "Settings")
	tt.Advance(time.Second)
	click(t, tt, "Done")
	tt.Advance(time.Second)
	if show.Peek() || !tt.Focused("Settings") {
		t.Fatal("dismiss did not focus anchor")
	}
	click(t, tt, "Explanation")
	tt.Advance(time.Second)
	if !tt.HasExactText("Source information") {
		t.Error("AI disclosure")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	click(t, tt, "Product")
	click(t, tt, "More")
	tt.Advance(time.Second)
	if !expanded.Peek() || !selected.Peek() || !tt.HasExactText("Additional details") {
		t.Fatal("tile controls")
	}
}

func TestGridReflowsInPlace(t *testing.T) {
	for _, p := range []struct {
		w    float32
		name string
		n    int
	}{{320, "sm", 4}, {671, "sm", 4}, {672, "md", 8}, {1056, "lg", 16}, {1312, "xlg", 16}, {1584, "max", 16}} {
		l := c.Breakpoint(p.w)
		if l.Name != p.name || l.Columns != p.n {
			t.Errorf("%v: %v", p.w, l)
		}
	}
	mounted := 0
	tt := mount(t, func(kit *c.UI) {
		kit.Grid(func(g c.Grid) {
			for _, label := range []string{"First", "Second", "Third", "Fourth"} {
				g.Cell(c.Span{Small: 4, Medium: 4, Large: 4}, func() { mounted++; kit.Text(label) })
			}
		})
	})
	for _, tc := range []struct {
		w float32
		n int
	}{{400, 4}, {840, 2}, {1200, 1}, {400, 4}} {
		tt.Resize(tc.w, 620)
		tt.Advance(time.Second)
		y := make(map[float32]bool)
		for _, label := range []string{"First", "Second", "Third", "Fourth"} {
			r, found := tt.Find(label)
			if !found {
				t.Fatal(label)
			}
			y[r.Y] = true
		}
		if len(y) != tc.n || mounted != 4 {
			t.Fatalf("w=%v rows=%d mounts=%d", tc.w, len(y), mounted)
		}
	}
}

func TestLocalizedScope(t *testing.T) {
	removed := false
	value := ui.NewSignal("词语")
	tt := mount(t, func(kit *c.UI) {
		kit.Header("Carbon", "Scope test", nil, nil)
		dark := c.New(c.Gray100)
		dark.Labels = c.Chinese()
		dark.Scope(func() {
			dark.Search(value, c.FieldOptions{Label: "查找"})
			dark.Tag("标签", c.TagOptions{Color: c.Cyan, OnDismiss: func() { removed = true }})
			dark.IconButton("重置", icons.Reset).OnClick(func() { value.Set("初始") })
		}).Style(s.Width(s.Fill), s.Padding(16), s.Gap(12), s.Background(dark.Background), s.Align(s.Start))
		kit.Status("Ready", c.Success)
	})
	click(t, tt, "清除")
	if value.Peek() != "" {
		t.Error("localized search")
	}
	click(t, tt, "移除 标签")
	click(t, tt, "重置")
	if !removed || value.Peek() != "初始" {
		t.Error("localized actions")
	}
}
