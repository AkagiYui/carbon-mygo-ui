package carbon_test

import (
	"testing"
	"time"

	c "github.com/AkagiYui/carbon-mygo-ui"
	"github.com/egoist/mygo/ui"
)

func TestCalendarKeyboardAndRange(t *testing.T) {
	start := time.Date(2024, 2, 28, 18, 32, 0, 0, time.FixedZone("time", 8*3600))
	date := ui.NewSignal(start)
	span := ui.NewSignal(ui.DateRange{Start: start, End: start.AddDate(0, 0, 2)})
	tt := mount(t, func(kit *c.UI) {
		kit.DatePicker(date, c.FieldOptions{Label: "Start"}, c.CalendarOptions{Layout: time.DateOnly, DisabledDay: func(d time.Time) bool { return d.Day() == 1 }})
		kit.DateRangePicker(span, c.FieldOptions{Label: "Period"}, c.CalendarOptions{Layout: time.DateOnly})
		kit.TimePicker(date, c.FieldOptions{Label: "Hours"})
	})
	tt.ClickAt(access(t, tt, ui.RolePopUpButton, "Start").Bounds.Center())
	tt.Advance(time.Second)
	if !access(t, tt, ui.RolePopUpButton, "Start").Expanded {
		t.Fatal("calendar did not open")
	}
	tt.Key(0, ui.KeyRight)
	if date.Peek() != start {
		t.Error("unexpected commit while browsing")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	if !date.Peek().Equal(start.AddDate(0, 0, 1)) || !tt.HasText("2024-02-29") {
		t.Fatalf("leap date %v %v", date.Peek(), tt.Texts())
	}
	if !tt.Focused("Start") {
		t.Error("did not restore focus")
	}
	tt.ClickAt(access(t, tt, ui.RolePopUpButton, "Start").Bounds.Center())
	tt.Advance(time.Second)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	if date.Peek().Day() != 29 {
		t.Fatal("selected a disabled day")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	tt.ClickAt(access(t, tt, ui.RolePopUpButton, "Period").Bounds.Center())
	tt.Advance(time.Second)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeyEnter)
	if span.Peek().Start != start {
		t.Error("range committed after first date")
	}
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	if next := span.Peek(); next.Start.Day() != 27 || next.End.Day() != 29 {
		t.Errorf("unordered range %v", next)
	}
}

func TestCalendarStandalone(t *testing.T) {
	date := ui.NewSignal(time.Date(2026, 4, 6, 0, 0, 0, 0, time.UTC))
	tt := mount(t, func(kit *c.UI) {
		kit.Calendar(date, "Dates")
	})
	click(t, tt, "Next month")
	if date.Peek().Month() != time.April {
		t.Fatal("calendar changed selected date on browse")
	}
	tt.Key(0, ui.KeyEnter)
	if date.Peek().Month() != time.May || date.Peek().Day() != 6 {
		t.Fatal("navigation did not move cursor")
	}
}
