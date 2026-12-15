package kumo

import (
	"github.com/amigoer/kumo-mygo/icons/phosphor"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BreadcrumbsOptions configures Breadcrumbs.
type BreadcrumbsOptions struct {
	// Size is SizeBase (48 DIPs high) or SizeSM (40 DIPs).
	Size Size
	// Icons, when set, are drawn before the items of the same index.
	Icons []IconFunc
	// Label names the trail for assistive technology.
	Label string
}

// Breadcrumbs creates a path of items, as Kumo's Breadcrumbs: links in the
// subtle color separated by carets, ending in the current item. A click on
// a link, or Enter on it, sets *chosen to its index, which the returned
// signal tracks.
func Breadcrumbs(items []string, chosen *ui.Signal[int], opts ...BreadcrumbsOptions) ui.Element {
	o := first(opts)
	k := tok()
	h, gap, font := float32(48), float32(4), k.TextBase
	if o.Size == SizeSM || o.Size == SizeXS {
		h, gap, font = 40, 2, k.TextSM
	}
	row := ui.Row().Style(style.Height(h), style.Gap(gap), style.Align(style.Center), style.MinWidth(0), style.FontSize(font), style.FontWeight(500)).
		Role(ui.RoleGroup).FocusGroup(ui.Horizontal)
	if o.Label != "" {
		row.Label(o.Label)
	}
	row.Children(func() {
		for i, name := range items {
			var ic IconFunc
			if i < len(o.Icons) {
				ic = o.Icons[i]
			}
			if i == len(items)-1 {
				ui.Row().Style(style.Gap(4), style.Align(style.Center), style.MinWidth(0), style.TextColor(k.TextDefault)).Children(func() {
					if ic != nil {
						icon(ic, 16)
					}
					ui.Text(name).Style(style.SingleLine(true))
				})
				continue
			}
			l := ui.ButtonBase().Key(i).Role(ui.RoleLink).Label(name).Style(style.Gap(4), style.NoShrink(true), style.Radius(4), style.Cursor(style.CursorPointer)).FocusRing(false)
			l.Style(style.TextColor(k.TextSubtle), style.Hover(style.TextColor(k.TextDefault)))
			focusRing(l, k, 4)
			l.Children(func() {
				if ic != nil {
					icon(ic, 16)
				}
				ui.Text(name).Style(style.SingleLine(true))
			})
			l.OnClick(func() {
				chosen.Set(i)
			})
			icon(phosphor.CaretRight, 12).Style(style.TextColor(k.TextInactive))
		}
	})
	return row
}
