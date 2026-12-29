package carbon_test

import (
	"errors"
	"testing"
	"time"

	c "github.com/AkagiYui/carbon-mygo-ui"
	"github.com/egoist/mygo/ui"
)

func TestModal(t *testing.T) {
	open, allowed := ui.NewSignal(false), ui.NewSignal(false)
	submits, cancels := 0, 0
	tt := mount(t, func(kit *c.UI) {
		kit.Button("New record").OnClick(func() { open.Set(true) })
		kit.Modal(open, c.ModalOptions{Title: "Create record", Description: "Enter details.", CanSubmit: allowed.Get,
			Body:     func(k *c.UI) { k.Checkbox(allowed, "Allow") },
			OnSubmit: func() bool { submits++; return submits == 2 }, OnCancel: func() { cancels++ }})
	})
	show := func() { click(t, tt, "New record"); tt.Advance(time.Second) }
	show()
	if !access(t, tt, ui.RoleButton, "Confirm").Disabled {
		t.Fatal("disabled confirm")
	}
	click(t, tt, "Allow")
	click(t, tt, "Confirm")
	if !open.Peek() || submits != 1 {
		t.Fatal("submit veto")
	}
	click(t, tt, "Confirm")
	tt.Advance(time.Second)
	if open.Peek() || cancels != 0 || submits != 2 || !tt.Focused("New record") {
		t.Errorf("after submit %v %d %d focus=%v", open.Peek(), cancels, submits, tt.Focused("New record"))
	}
	show()
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	show()
	click(t, tt, "Cancel")
	tt.Advance(time.Second)
	show()
	click(t, tt, "Close")
	tt.Advance(time.Second)
	if open.Peek() || cancels != 3 {
		t.Fatalf("cancel paths %v %d", open.Peek(), cancels)
	}
}

func TestNavigationAndMenus(t *testing.T) {
	index := ui.NewSignal(0)
	expanded := ui.NewSignal(false)
	state := ui.NewSignal(false)
	invoked := 0
	tt := mount(t, func(kit *c.UI) {
		kit.Tabs(index, "Resource", []c.Tab{
			{Label: "Service", Content: func() { kit.Checkbox(state, "Primary") }},
			{Label: "Endpoint", Disabled: true},
			{Label: "Settings", Content: func() { kit.Text("Configuration") }},
		})
		kit.Accordion("Sections", []c.Section{{Title: "Network", Open: expanded, Content: func() { kit.Text("Public network") }}})
		kit.MenuButton("Actions", []c.MenuItem{{Label: "Edit", OnClick: func() { invoked++ }}, {Label: "Remove", Danger: true, Disabled: true}})
		kit.Toggletip("About", "Version one")
	})
	click(t, tt, "Primary")
	focus(t, tt, "Service")
	tt.Key(0, ui.KeyRight)
	if index.Peek() != 2 || !tt.HasText("Configuration") {
		t.Fatal("tab activation")
	}
	tt.Key(0, ui.KeyLeft)
	if !access(t, tt, ui.RoleCheckBox, "Primary").Checked {
		t.Fatal("panel state lost")
	}
	click(t, tt, "Network")
	tt.Advance(time.Second)
	if !expanded.Peek() || !tt.HasExactText("Public network") {
		t.Fatal("accordion did not expand")
	}
	click(t, tt, "Actions")
	tt.Advance(time.Second)
	click(t, tt, "Edit")
	tt.Advance(time.Second)
	if invoked != 1 {
		t.Errorf("menu invocations %d", invoked)
	}
	click(t, tt, "About")
	tt.Advance(time.Second)
	if !tt.HasExactText("Version one") {
		t.Fatal("popover missing")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if tt.HasExactText("Version one") {
		t.Fatal("failed to dismiss")
	}
}

func TestCopyAndFeedback(t *testing.T) {
	type code string
	dismissed := false
	retried := false
	tt := mount(t, func(kit *c.UI) {
		kit.CodeSnippet(code("first\nsecond"))
		kit.InlineNotification(c.Notification{Title: "Upload failed", Kind: c.Error, Message: "Offline", Action: "Retry",
			OnAction: func() { retried = true }, OnDismiss: func() { dismissed = true }})
		kit.ProgressBar(ui.NewSignal(61.), "Upload")
		kit.ProgressBar(nil, "Waiting")
		kit.Loading("Fetching")
		kit.Skeleton(16)
	})
	tt.SetReduceMotion(true)
	tt.Advance(time.Second)
	click(t, tt, "Copy")
	tt.Advance(time.Millisecond)
	if tt.Clipboard() != "first\nsecond" || !tt.HasExactText("Copied") {
		t.Fatalf("clipboard %q, %q", tt.Clipboard(), tt.Texts())
	}
	tt.Advance(3 * time.Second)
	if tt.HasExactText("Copied") {
		t.Fatal("stale copy label")
	}
	tt.FailClipboard(errors.New("unavailable"))
	click(t, tt, "Copy")
	tt.Advance(time.Millisecond)
	if !tt.HasExactText("Copy failed") {
		t.Fatal("clipboard failure missing")
	}
	click(t, tt, "Retry")
	click(t, tt, "Close")
	if !dismissed || !retried {
		t.Fatal("notification callbacks")
	}
	if !tt.HasExactText("61%") {
		t.Errorf("progress %q", tt.Texts())
	}
	_ = tt.Image()
}
