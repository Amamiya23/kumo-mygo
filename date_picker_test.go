package kumo

import (
	"testing"
	"time"

	"github.com/amigoer/kumo-mygo/theme"
	"github.com/egoist/mygo/ui"
)

func october(d int) time.Time { return time.Date(2026, 10, d, 9, 0, 0, 0, time.UTC) }

func TestDatePicker(t *testing.T) {
	each(t, func(t *testing.T, dark bool) {
		day := ui.NewSignal(october(15))
		var rejected time.Time
		tt := ui.NewTester(func() {
			theme.Apply()
			DatePicker(day, DatePickerOptions{Label: "Due", Min: october(13), Max: october(20).In(time.FixedZone("west", -8*3600)), OnReject: func(d time.Time) { rejected = d }})
		}, 400, 400)
		t.Cleanup(tt.Close)
		tt.SetDark(dark)
		if err := tt.Click("October 19, 2026"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyRight)
		if day.Peek() != october(19) {
			t.Fatal("browsing changed day", day.Peek())
		}
		tt.Key(0, ui.KeyEnter)
		if day.Peek() != october(20) {
			t.Fatal("keyboard did not choose inclusive maximum", day.Peek())
		}
		if err := tt.Click("October 12, 2026"); err != nil {
			t.Fatal(err)
		}
		if day.Peek() != october(20) || rejected != october(12) {
			t.Fatal(day.Peek(), rejected)
		}
		day.Set(october(1).AddDate(0, 1, 0))
		tt.Frame()
		if !tt.HasText("November 2026") {
			t.Fatal("external selection did not update grid")
		}
	})
}

func TestDatePickerRange(t *testing.T) {
	each(t, func(t *testing.T, dark bool) {
		initial := ui.DateRange{Start: october(10), End: october(11)}
		dates := ui.NewSignal(initial)
		tt := ui.NewTester(func() {
			theme.Apply()
			DatePicker(dates, DatePickerOptions{Months: 2, Max: october(25)})
		}, 600, 400)
		t.Cleanup(tt.Close)
		tt.SetDark(dark)
		click := func(name string) {
			t.Helper()
			if err := tt.Click(name); err != nil {
				t.Fatal(err)
			}
		}
		click("October 20, 2026")
		if dates.Peek() != initial {
			t.Fatal("premature commit")
		}
		tt.Key(0, ui.KeyEscape)
		click("October 19, 2026")
		click("October 13, 2026")
		want := ui.DateRange{Start: october(13), End: october(19)}
		if dates.Peek() != want {
			t.Fatal(dates.Peek())
		}
		click("October 15, 2026")
		click("November 10, 2026")
		if dates.Peek() != want {
			t.Fatal("invalid range committed", dates.Peek())
		}
	})
}

func TestDatePickerDisabled(t *testing.T) {
	day := ui.NewSignal(october(15))
	tt := ui.NewTester(func() { theme.Apply(); DatePicker(day, DatePickerOptions{Disabled: true}) }, 400, 400)
	t.Cleanup(tt.Close)
	if !tt.HasText("October 2026") {
		t.Fatal("disabled grid missing")
	}
	_ = tt.Click("October 19, 2026")
	_ = tt.Click("Next month")
	if day.Peek() != october(15) || !tt.HasText("October 2026") {
		t.Fatal("disabled grid responded")
	}
}

func TestDatePickerEmpty(t *testing.T) {
	day := ui.NewSignal(time.Time{})
	tt := ui.NewTester(func() { theme.Apply(); DatePicker(day, DatePickerOptions{Min: october(15), Max: october(15)}) }, 400, 400)
	t.Cleanup(tt.Close)
	tt.Frame()
	if !day.Peek().IsZero() {
		t.Fatal("rendering wrote an empty signal")
	}
	if err := tt.Click("October 15, 2026"); err != nil {
		t.Fatal(err)
	}
	if dayKey(day.Peek()) != 20261015 {
		t.Fatal("could not commit highlighted day", day.Peek())
	}
}

func TestDatePickerPopupCommitsAndReturnsFocus(t *testing.T) {
	day := ui.NewSignal(october(15))
	tt := ui.NewTester(func() {
		DatePickerPopover(day, DatePickerPopoverOptions{DatePickerOptions: DatePickerOptions{Label: "Choose date", Min: october(11)}})
	}, 460, 480)
	t.Cleanup(tt.Close)
	if err := tt.Click("Choose date"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("October 10, 2026"); err != nil {
		t.Fatal(err)
	}
	if day.Peek() != october(15) || !tt.HasText("October 2026") {
		t.Fatal("reject closed the popup or committed")
	}
	if err := tt.Click("October 19, 2026"); err != nil {
		t.Fatal(err)
	}
	if day.Peek() != october(19) || tt.HasText("October 2026") {
		t.Fatal("accept did not close or commit")
	}
	if !tt.Focused("Choose date") {
		t.Fatal("focus not returned to trigger")
	}
}
