package carbon_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	c "github.com/AkagiYui/carbon-mygo-ui"
	"github.com/AkagiYui/carbon-mygo-ui/fonts"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func mount(t *testing.T, view func(*c.UI)) *ui.Tester {
	t.Helper()
	if err := fonts.Register(); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func() {
		kit := c.New(c.White)
		kit.Apply()
		ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Gap(12), s.Align(s.Start)).Children(func() { view(kit) })
	}, 440, 640)
	t.Cleanup(func() {
		if u := tt.Untracked(); len(u) > 0 {
			t.Errorf("untracked signal reads: %v", u)
		}
		tt.Close()
	})
	return tt
}

func click(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if err := tt.Click(name); err != nil {
		t.Fatal(err)
	}
}

func focus(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if err := tt.Focus(name); err != nil {
		t.Fatal(err)
	}
}

func access(t *testing.T, tt *ui.Tester, role ui.AccessRole, name string) ui.AccessInfo {
	t.Helper()
	if a, ok := tt.AccessByRole(role, name); ok {
		return a
	}
	t.Fatalf("no %v named %q among %q", role, name, tt.Texts())
	return ui.AccessInfo{}
}

func TestThemeTokensAndLayers(t *testing.T) {
	for _, tc := range []struct {
		mode      c.Theme
		bg, layer string
	}{
		{c.White, "#ffffff", "#f4f4f4"}, {c.Gray10, "#f4f4f4", "#ffffff"},
		{c.Gray90, "#262626", "#393939"}, {c.Gray100, "#161616", "#262626"},
	} {
		kit := c.New(tc.mode)
		if kit.Background != s.Hex(tc.bg) || kit.Layer().Surface != s.Hex(tc.layer) {
			t.Errorf("%s colors %+v", tc.mode, kit.Layer())
		}
		for current, i := kit, 0; i < 5; i, current = i+1, current.Next() {
			if current.Layer().Surface != current.Next().Layer().Canvas {
				t.Errorf("layer mismatch at %v", i)
			}
		}
		kit.TextPrimary = s.Hex("#ff00ff")
		if c.New(tc.mode).TextPrimary == kit.TextPrimary {
			t.Error("token change leaked across UI instances")
		}
	}
}

func TestSystemThemeAndButton(t *testing.T) {
	count := 0
	tt := ui.NewTester(func() {
		kit := c.New(c.System)
		kit.Apply()
		ui.Column().Style(s.Size(s.Fill), s.Background(kit.Background), s.Padding(12)).Children(func() {
			kit.Button("Save").OnClick(func() { count++ })
			kit.Button("Disabled", c.ButtonOptions{Kind: c.Tertiary, Size: c.SM}).Disabled(true).OnClick(func() { count += 10 })
		})
	}, 300, 180)
	defer tt.Close()
	if color := tt.Image().RGBAAt(2, 2); color.R != 255 {
		t.Errorf("light %v", color)
	}
	if a := access(t, tt, ui.RoleButton, "Save"); a.Bounds.H != 48 {
		t.Errorf("button height %v", a.Bounds)
	}
	click(t, tt, "Save")
	focus(t, tt, "Save")
	tt.Key(0, ui.KeySpace)
	tt.Key(0, ui.KeyEnter)
	if count != 3 {
		t.Fatalf("got %d activations", count)
	}
	if a := access(t, tt, ui.RoleButton, "Disabled"); !a.Disabled || a.Bounds.H != 32 {
		t.Fatal(a)
	}
	tt.SetDark(true)
	tt.Advance(time.Second)
	if color := tt.Image().RGBAAt(2, 2); color.R != 22 {
		t.Errorf("dark %v", color)
	}
	if !tt.Focused("Save") {
		t.Error("appearance change lost keyboard focus")
	}
}

func TestChoiceControls(t *testing.T) {
	on := ui.NewSignal(false)
	selected := ui.NewSignal(1)
	mixed := ui.NewSignal(ui.CheckMixed)
	check := ui.NewSignal(true)
	tt := mount(t, func(kit *c.UI) {
		kit.Checkbox(check, "Checkbox")
		kit.TriStateCheckbox(mixed, "Some")
		kit.Toggle(on, "Power")
		kit.RadioGroup(selected, "Mode", []c.Choice[int]{{Value: 1, Label: "One"}, {Value: 2, Label: "Two", Disabled: true}, {Value: 3, Label: "Three"}})
	})
	if !access(t, tt, ui.RoleCheckBox, "Some").Mixed {
		t.Fatal("missing mixed state")
	}
	click(t, tt, "Some")
	click(t, tt, "Checkbox")
	if mixed.Peek() != ui.CheckOn || check.Peek() {
		t.Fatal("checkbox transition")
	}
	focus(t, tt, "Power")
	tt.Key(0, ui.KeySpace)
	if !on.Peek() || !access(t, tt, ui.RoleSwitch, "Power").Checked {
		t.Fatal("switch")
	}
	focus(t, tt, "One")
	tt.Key(0, ui.KeyRight)
	if selected.Peek() != 3 {
		t.Fatalf("keyboard should skip disabled choice, got %v", selected.Peek())
	}
}

func TestFieldsAndValidation(t *testing.T) {
	text := ui.NewSignal("")
	hidden := ui.NewSignal("secret-731")
	search := ui.NewSignal("碳设计")
	memo := ui.NewSignal("")
	num := ui.NewSignal(2.)
	edits := 0
	tt := mount(t, func(kit *c.UI) {
		kit.TextInput(text, c.FieldOptions{Label: "Name", Helper: "Required", MaxLength: 4, Error: func() string {
			if text.Get() == "" {
				return "Enter a name"
			}
			return ""
		}}).OnChange(func() { edits++ })
		kit.PasswordInput(hidden, c.FieldOptions{Label: "Password"})
		kit.Search(search, c.FieldOptions{Label: "Filter", HideLabel: true})
		kit.NumberInput(num, 1, 3, 1, c.FieldOptions{Label: "Quantity"})
		kit.TextArea(memo, c.FieldOptions{Label: "Notes", Rows: 2})
	})
	a := access(t, tt, ui.RoleTextField, "Name")
	if !a.Invalid || !strings.Contains(a.Description, "Enter a name") {
		t.Fatalf("validation %+v", a)
	}
	click(t, tt, "Name")
	tt.Type("中文测试5")
	if text.Peek() != "中文测试" || edits != 1 {
		t.Fatalf("text %q edits %d", text.Peek(), edits)
	}
	if a := access(t, tt, ui.RoleTextField, "Name"); a.Invalid || !strings.Contains(a.Description, "Required") {
		t.Fatalf("helper %+v", a)
	}
	if !access(t, tt, ui.RoleTextField, "Password").Password || tt.HasText("secret-731") {
		t.Fatal("unmasked password")
	}
	click(t, tt, "Show password")
	if access(t, tt, ui.RoleTextField, "Password").Password {
		t.Fatal("reveal")
	}
	click(t, tt, "Hide password")
	focus(t, tt, "Filter")
	tt.Key(0, ui.KeyEscape)
	if search.Peek() != "" || !access(t, tt, ui.RoleTextField, "Filter").Search {
		t.Error("search")
	}
	tt.Type("example")
	click(t, tt, "Clear")
	if search.Peek() != "" || !tt.Focused("Filter") {
		t.Error("clear")
	}
	click(t, tt, "Increase")
	if num.Peek() != 3 || !access(t, tt, ui.RoleButton, "Increase").Disabled {
		t.Error("stepper max")
	}
	click(t, tt, "Decrease")
	if num.Peek() != 2 {
		t.Errorf("decrease: %v", num.Peek())
	}
	click(t, tt, "Notes")
	tt.Type("Hello")
	tt.Key(0, ui.KeyEnter)
	tt.Type("World")
	if memo.Peek() != "Hello\nWorld" {
		t.Errorf("notes: %q", memo.Peek())
	}
}

func TestPickersAndSlider(t *testing.T) {
	choices := []c.Choice[int]{{Value: 0, Label: "Zero"}, {Value: 1, Label: "One"}, {Value: 2, Label: "Two"}}
	single, combo := ui.NewSignal(0), ui.NewSignal(-1)
	many := ui.NewSignalFunc([]int{}, slices.Equal[[]int])
	amount := ui.NewSignal(30.)
	tt := mount(t, func(kit *c.UI) {
		kit.Select(single, choices, c.FieldOptions{Label: "Choice", HideLabel: true})
		kit.MultiSelect(many, choices, c.FieldOptions{Label: "Several", Placeholder: "Pick one or more", HideLabel: true})
		kit.ComboBox(combo, choices, c.FieldOptions{Label: "Match", HideLabel: true})
		kit.Slider(amount, "Amount", c.SliderOptions{Step: 5})
	})
	if !tt.HasExactText("Zero") {
		t.Fatal("valid zero missing")
	}
	click(t, tt, "Choice")
	tt.Advance(time.Second)
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	if single.Peek() != 2 {
		t.Fatalf("select %d", single.Peek())
	}
	click(t, tt, "Several")
	tt.Advance(time.Second)
	click(t, tt, "One")
	click(t, tt, "Two")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if !slices.Equal(many.Peek(), []int{1, 2}) {
		t.Fatalf("multiple: %v", many.Peek())
	}
	click(t, tt, "Match")
	tt.Type("zer")
	tt.Advance(time.Second)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	if combo.Peek() != 0 {
		t.Fatalf("combo: %v", combo.Peek())
	}
	click(t, tt, "Amount")
	tt.Key(0, ui.KeyHome)
	tt.Key(0, ui.KeyRight)
	if amount.Peek() != 5 {
		t.Fatalf("slider: %v", amount.Peek())
	}
}
