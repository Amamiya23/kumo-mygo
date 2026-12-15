package kumo

import (
	"time"

	"github.com/amigoer/kumo-mygo/icons/phosphor"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DatePickerOptions configures the inline date grid.
type DatePickerOptions struct {
	// Label replaces the calendar's accessible name (the displayed month).
	Label string
	// Months shows one to three months side by side in range mode.
	Months int
	// Min and Max are inclusive civil days; zero leaves that side open.
	// They constrain user commits, not month navigation or app updates.
	// Out-of-bounds days remain visible and browsable in MyGo's calendar.
	Min, Max time.Time
	// OnReject receives a rejected day or range endpoint. Use it to show
	// a localized message or announce the bounds.
	OnReject func(time.Time)
	// OnCommit runs after the user makes a valid single or range selection.
	OnCommit func()
	Disabled bool
}

// DatePicker builds an inline calendar. The signal selects the mode:
//
//	kumo.DatePicker(ui.NewSignal(time.Now()))
//	kumo.DatePicker(ui.NewSignal(ui.DateRange{}), kumo.DatePickerOptions{Months: 2})
//
// Arrow keys browse; click, Enter or Space chooses. A range commits on
// the second choice, and Escape cancels its preview. A zero single date
// highlights today (or the closest bound) without writing the signal.
func DatePicker[T time.Time | ui.DateRange](value *ui.Signal[T], opts ...DatePickerOptions) ui.Element {
	o := first(opts)
	k := tok()
	var grid ui.Element
	// Keep native tentative values private: OnChoose runs after the native
	// calendar has written its signal, even for a rejected selection.
	switch v := any(value).(type) {
	case *ui.Signal[time.Time]:
		c := ui.Current()
		display := func(d time.Time) time.Time {
			if !d.IsZero() {
				return d
			}
			now := c.Now()
			y, m, day := now.Date()
			d = time.Date(y, m, day, 0, 0, 0, 0, now.Location())
			if !o.Min.IsZero() && dayKey(d) < dayKey(o.Min) {
				return o.Min
			}
			if !o.Max.IsZero() && dayKey(d) > dayKey(o.Max) {
				return o.Max
			}
			return d
		}
		draft := ui.NewSignal(display(v.Peek()))
		ui.Watch(v.Get, func(next, _ time.Time) { draft.Set(display(next)) })
		grid = ui.Calendar(draft).Browse().OnChoose(func(d time.Time) {
			if o.accept(d) {
				v.Set(d)
				if o.OnCommit != nil {
					o.OnCommit()
				}
			} else {
				draft.Set(display(v.Peek()))
			}
		}).Element
	case *ui.Signal[ui.DateRange]:
		draft := ui.NewSignal(v.Peek())
		ui.Watch(v.Get, func(next, _ ui.DateRange) { draft.Set(next) })
		grid = ui.RangeCalendar(draft).Months(o.Months).OnChoose(func(r ui.DateRange) {
			if o.accept(r.Start) && o.accept(r.End) {
				v.Set(r)
				if o.OnCommit != nil {
					o.OnCommit()
				}
			} else {
				draft.Set(v.Peek())
			}
		}).Element
	}
	grid.Style(style.AlignSelf(style.Start), style.FontSize(k.TextBase), style.TextColor(k.TextDefault), style.Padding(8))
	if o.Label != "" {
		grid.Label(o.Label)
	}
	if o.Disabled {
		dimmed(grid.Disabled(true))
	}
	return focusRing(grid, k, 6)
}

func (o DatePickerOptions) accept(d time.Time) bool {
	if o.Disabled {
		return false
	}
	if (!o.Min.IsZero() && dayKey(d) < dayKey(o.Min)) || (!o.Max.IsZero() && dayKey(d) > dayKey(o.Max)) {
		if o.OnReject != nil {
			o.OnReject(d)
		}
		return false
	}
	return true
}

// DateRangePicker builds DatePicker in range mode.
//
// Deprecated: use DatePicker with a *ui.Signal[ui.DateRange].
func DateRangePicker(value *ui.Signal[ui.DateRange], opts ...DatePickerOptions) ui.Element {
	return DatePicker(value, opts...)
}

// Calendar days are read in each value's own location, like ui.DateRange.Contains.
func dayKey(d time.Time) int {
	y, m, day := d.Date()
	return y*10000 + int(m)*100 + day
}

// DatePickerPopoverOptions configures the button and its popup calendar.
type DatePickerPopoverOptions struct {
	DatePickerOptions
	Placeholder string
	// Format is a Go time layout used for the button text (ISO date by default).
	Format string
}

// DatePickerPopover opens a native calendar from a trigger and closes after
// a valid selection. Escape or clicking outside closes it without a commit.
func DatePickerPopover[T time.Time | ui.DateRange](value *ui.Signal[T], opts ...DatePickerPopoverOptions) ui.Element {
	o, k := first(opts), tok()
	open := ui.NewSignal(false)
	format := o.Format
	if format == "" {
		format = time.DateOnly
	}
	placeholder := o.Placeholder
	if placeholder == "" {
		placeholder = "Choose date"
	}
	display := func() string {
		switch v := any(value.Get()).(type) {
		case time.Time:
			if !v.IsZero() {
				return v.Format(format)
			}
		case ui.DateRange:
			if !v.IsZero() {
				return v.Start.Format(format) + " – " + v.End.Format(format)
			}
		}
		return placeholder
	}
	trigger := ui.ButtonBase().Disabled(o.Disabled).Expanded(open)
	if o.Label != "" {
		trigger.Label(o.Label)
	} else {
		trigger.Label(display)
	}
	StyleButton(trigger, ButtonOptions{})
	dimmed(trigger)
	trigger.Children(func() { icon(phosphor.Calendar, 16); ui.Text(display).Style(style.SingleLine(true)) })
	trigger.OnClick(func() { open.Set(!open.Peek()) })
	cb := o.OnCommit
	o.OnCommit = func() {
		open.Set(false)
		if cb != nil {
			cb()
		}
	}
	ui.PopoverBase(trigger, open, func(panel ui.Element) {
		stylePopup(panel, k)
		panel.Children(func() { DatePicker(value, o.DatePickerOptions).AutoFocus() })
	}, ui.Placement{Side: ui.SideBottom, Align: style.Start, Offset: 6})
	return trigger
}
