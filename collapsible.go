package kumo

import (
	"github.com/amigoer/kumo-mygo/icons/phosphor"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Collapsible creates a disclosure, as Kumo's Collapsible: a medium-weight
// title with a caret that turns as it opens, showing what fn builds below
// it, indented behind a 2 DIP rule, while *open. The content grows into
// view. The signal follows user changes.
func Collapsible(title string, open *ui.Signal[bool], fn func()) ui.Element {
	k := tok()
	col := ui.Column()
	col.Children(func() {
		parts := ui.CollapsibleBase(open)
		t := parts.Trigger
		t.Style(style.Direction(style.Horizontal)).Style(style.Gap(4)).Style(style.Align(style.Center)).Style(style.AlignSelf(style.Start)).Style(style.FontSize(k.TextBase)).Style(style.FontWeight(500)).
			Style(style.TextColor(k.TextDefault)).Style(style.Cursor(style.CursorPointer)).FocusRing(false).Style(style.Radius(4))
		focusRing(t, k, 4)
		t.Label(title).Children(func() {
			ui.Text(title).Unselectable()
			icon(phosphor.CaretDown, 12).Style(style.When(open, style.Rotate(180)), ui.Animate(&ui.Transition{}))
		})
		parts.Panel(func(panel ui.Element) {
			panel.Children(func() {
				ui.Column().Style(style.Margin(8, 0), style.Gap(16), style.Padding(4, 4, 4, 16), style.BorderColor(k.Fill), style.BorderWidth(0, 0, 0, 2)).Children(fn)
			})
		})
	})
	return col
}
