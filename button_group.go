package kumo

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ButtonGroupItem is one button of a ButtonGroup.
type ButtonGroupItem struct {
	// Label is the button's text, or its accessible name and tooltip when
	// it shows only Icon.
	Label string
	Icon  IconFunc
	// IconOnly hides the label, showing a square button of Icon.
	IconOnly bool
	Disabled bool
}

// ButtonGroup creates buttons joined side by side, as Kumo's ButtonGroup:
// their inner corners square and their rings shared. Every button takes
// the variant and size of o. onClick receives the index of the button used.
func ButtonGroup(items []ButtonGroupItem, o ButtonOptions, onClick ...func(int)) ui.Element {
	k := tok()
	c := ui.Current()
	rtl := ui.Untrack(func() bool { return c.Direction() == ui.RightToLeft })
	m := buttonSize(k, o.Size)
	row := ui.Row().Style(style.Align(style.Center)).Role(ui.RoleGroup)
	shadowXS(row.Style(style.Radius(m.radius)))
	row.Children(func() {
		for i, it := range items {
			bo := o
			bo.Icon, bo.Disabled = it.Icon, it.Disabled || o.Disabled
			if it.IconOnly {
				bo.Shape = ShapeSquare
			} else {
				bo.Shape = ShapeBase
			}
			b := ui.Box().Key(i)
			b.Children(func() {
				btn := Button(it.Label, bo)
				// Square the corners between neighbours: top-left, top-right,
				// bottom-right and bottom-left, as CSS orders them.
				l, r := float32(0), float32(0)
				if i == 0 {
					l = m.radius
				}
				if i == len(items)-1 {
					r = m.radius
				}
				if rtl {
					l, r = r, l
				}
				btn.Style(style.Radius(l, r, r, l))
				// A disabled next button's start ring owns the seam.
				if i+1 < len(items) && (items[i+1].Disabled || o.Disabled || o.Loading) {
					inset := style.Inset{Top: -4, Bottom: -4, Left: -4, Right: 1}
					if rtl {
						inset.Left, inset.Right = inset.Right, inset.Left
					}
					btn.Style(style.ClipInset(inset), style.FocusVisible(style.ClipInset(style.Inset{})))
				}
				if len(onClick) > 0 && onClick[0] != nil {
					btn.OnClick(func() {
						onClick[0](i)
					})
				}
			})
			if i > 0 {
				b.Style(style.MarginStart(-1))
			}
		}
	})
	return row
}
