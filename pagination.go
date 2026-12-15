package kumo

import (
	"fmt"
	"github.com/amigoer/kumo-mygo/icons/phosphor"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PaginationOptions configures Pagination.
type PaginationOptions struct {
	// PerPage is the number of items on a page (10 when 0); Total the
	// number of items in all.
	PerPage, Total int
	// Simple shows only the previous and next buttons, as Kumo's
	// controls="simple".
	Simple bool
	// HideSummary hides "Showing 1-10 of 42" on the left.
	HideSummary bool
}

// Pagination creates the controls of paged items, as Kumo's Pagination: a
// summary of what shows on the left, and joined buttons for the first,
// previous, next and last pages around the page number on the right.
// *page counts from 1; the signal tracks the current page.
func Pagination(page *ui.Signal[int], o PaginationOptions) ui.Element {
	k := tok()
	per := max(1, o.PerPage)
	if o.PerPage <= 0 {
		per = 10
	}
	pages := max(1, (o.Total+per-1)/per)
	current := func() int { return max(1, min(pages, page.Get())) }
	row := ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Role(ui.RoleGroup)
	row.Children(func() {
		if !o.HideSummary {
			ui.Text(func() string {
				p := current()
				from, to := (p-1)*per+1, min(p*per, o.Total)
				if o.Total == 0 {
					from = 0
				}
				return fmt.Sprintf(Strings.ShowingOf, from, to, o.Total)
			}).Style(style.FontSize(k.TextSM), style.TextColor(k.TextSubtle), style.Grow(1))
		} else {
			ui.Spacer()
		}
		ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
			first, last := func() bool { return current() == 1 }, func() bool { return current() == pages }
			act := func(label string, ic IconFunc, disabled func() bool, dest func() int) {
				Button(label, ButtonOptions{Size: SizeSM, Shape: ShapeSquare, Icon: ic}).Disabled(disabled).OnClick(func() { page.Set(dest()) })
			}
			if !o.Simple {
				act(Strings.First, phosphor.CaretDoubleLeft, first, func() int { return 1 })
			}
			act(Strings.Previous, phosphor.CaretLeft, first, func() int { return max(1, page.Peek()-1) })
			if !o.Simple {
				ui.Text(func() string { return fmt.Sprintf(Strings.PageOf, current(), pages) }).Style(style.MinWidth(72), style.TextAlign(style.Center))
			}
			act(Strings.Next, phosphor.CaretRight, last, func() int { return min(pages, page.Peek()+1) })
			if !o.Simple {
				act(Strings.Last, phosphor.CaretDoubleRight, last, func() int { return pages })
			}
		})
	})
	return row
}
