package kumo

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TableColumn describes a column of a Table.
type TableColumn struct {
	// Header is the column's heading.
	Header string
	// Width fixes the column's width in DIPs; columns without one share
	// the rest by Grow (1 when 0).
	Width, Grow float32
	// Align places the column's cells: ui.Start (the default), ui.Center
	// or ui.End, as numbers are.
	Align style.Alignment
}

// TableOptions configures Table.
type TableOptions struct {
	// Striped fills every other row with the elevated color.
	Striped bool
	// CompactHeader draws Kumo's compact header: small strong text on
	// the elevated fill.
	CompactHeader bool
	// Selected, when set, adds a checkbox column: it returns the flag of
	// row i, which the checkbox toggles; the header's checks them all.
	Selected func(row int) *ui.Signal[bool]
	// OnRowClick, when set, makes rows clickable.
	OnRowClick func(row int)
	// Label names the table for assistive technology.
	Label string
}

// Table creates a table of rows by columns, as Kumo's Table: a header in
// semibold over a rule of the fill color, cells padded 12 DIPs, rows tinted
// as the pointer rests on them or as they are selected. cell builds the
// content of a row's column, as a Text or a Badge.
//
//	kumo.Table(cols, len(app.workers), func(r, col int) {
//		w := app.workers[r]
//		switch col {
//		case 0: kumo.Text(w.Name)
//		case 1: kumo.Badge(w.Status, kumo.BadgeOptions{Variant: kumo.BadgeSuccess})
//		}
//	}, kumo.TableOptions{Striped: true})
func Table(columns []TableColumn, rows int, cell func(row, col int), opts ...TableOptions) ui.Element {
	o := first(opts)
	k := tok()
	t := ui.Column().Style(style.Width(style.Fill), style.Background(k.Base), style.FontSize(k.TextBase), style.TextColor(k.TextDefault)).Role(ui.RoleTable)
	if o.Label != "" {
		t.Label(o.Label)
	}
	place := func(e ui.Element, col TableColumn) ui.Element {
		if col.Width > 0 {
			e.Style(style.Width(col.Width)).Style(style.NoShrink(true))
		} else {
			g := col.Grow
			if g <= 0 {
				g = 1
			}
			e.Style(style.Grow(g)).Style(style.Basis(0)).Style(style.MinWidth(0))
		}
		return e.Style(style.Justify(col.Align))
	}
	t.Children(func() {
		head := ui.Row().Style(style.Align(style.Center), style.BorderColor(k.Fill), style.BorderWidth(0, 0, 1, 0)).Role(ui.RoleRow)
		py := float32(12)
		if o.CompactHeader {
			head.Style(style.Background(k.Elevated)).Style(style.FontSize(k.TextXS)).Style(style.TextColor(k.TextStrong))
			py = 8
		} else {
			head.Style(style.Background(k.Base)).Style(style.FontWeight(600))
		}
		head.Children(func() {
			if o.Selected != nil {
				ui.Row().Style(style.Padding(py, 12), style.NoShrink(true)).Role(ui.RoleColumnHeader).Children(func() {
					all := func() bool {
						if rows == 0 {
							return false
						}
						for i := 0; i < rows; i++ {
							if !o.Selected(i).Get() {
								return false
							}
						}
						return true
					}
					some := func() bool {
						for i := 0; i < rows; i++ {
							if o.Selected(i).Get() {
								return true
							}
						}
						return false
					}
					btn := ui.ButtonBase().Role(ui.RoleCheckBox).Label("Select all").Checked(all).AccessMixed(func() bool { return some() && !all() })
					btn.Children(func() {
						ui.Box().Style(style.Width(16), style.Height(16), style.Radius(4), style.BorderWidth(1), style.BorderColor(k.Line)).Children(func() {
							ui.Show(all, func() { ui.Text("✓") }, func() { ui.Show(some, func() { ui.Text("−") }) })
						})
					})
					btn.OnClick(func() {
						v := !all()
						for i := 0; i < rows; i++ {
							o.Selected(i).Set(v)
						}
					})
				})
			}
			for _, col := range columns {
				place(ui.Row().Style(style.Padding(py, 12)).Role(ui.RoleColumnHeader), col).Children(func() {
					ui.Text(col.Header).Style(style.SingleLine(true))
				})
			}
		})
		for r := 0; r < rows; r++ {
			row := ui.Row().Key(r).Style(style.Align(style.Center), style.BorderColor(k.Hairline), style.BorderWidth(0, 0, 1, 0)).Role(ui.RoleRow)
			if o.Striped && r%2 == 1 {
				row.Style(style.Background(k.Elevated))
			}
			if o.Selected != nil {
				row.Style(style.When(o.Selected(r), style.Background(k.Tint)))
			}
			if o.OnRowClick != nil {
				row.Style(style.Hover(style.Background(k.Tint)))
			}
			if o.OnRowClick != nil {
				row.Style(style.Cursor(style.CursorPointer))
				row.OnClick(func() {
					o.OnRowClick(r)
				})
			}
			row.Children(func() {
				if o.Selected != nil {
					ui.Row().Style(style.Padding(12), style.NoShrink(true)).Role(ui.RoleCell).Children(func() {
						Checkbox(o.Selected(r), "").Label("Select row")
					})
				}
				for i, col := range columns {
					place(ui.Row().Style(style.Padding(12), style.Align(style.Center), style.Gap(8)).Role(ui.RoleCell), col).Children(func() {
						cell(r, i)
					})
				}
			})
		}
	})
	return t
}
