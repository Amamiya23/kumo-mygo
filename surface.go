package kumo

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Surface creates a card's surface, as Kumo's Surface and a LayerCard
// without sections: the base fill, rounded 8 DIPs, in a 1px ring of the
// line color with a faint shadow. It lays its children in a column; give
// it padding and children:
//
//	kumo.Surface(c).Padding(16).Gap(8).Children(func() { … })
func Surface() ui.Element {
	k := tok()
	s := ui.Column().Style(style.Radius(8), style.Background(k.Base), style.Overflow(style.Clip))
	s.Style(style.Shadow(style.BoxShadow{Spread: 1, Color: k.Line}, style.BoxShadow{Y: 1, Blur: 2, Color: k.ShadowDrop}))
	return s
}

// LayerCardOptions configures LayerCard.
type LayerCardOptions struct {
	// Title heads the card, in the elevated strip above its body.
	Title string
	// Icon is drawn before the title.
	Icon IconFunc
	// Actions builds controls at the end of the strip, as a Link or a
	// ghost Button of size SizeSM.
	Actions func()
}

// LayerCard creates Kumo's layered card: an elevated strip holding the
// title and actions over a base panel that body fills, each in its own
// ring, as LayerCard with its Secondary and Primary sections. It returns
// the body's panel, a column of children 8 DIPs apart padded 16.
func LayerCard(o LayerCardOptions, body func()) ui.Element {
	k := tok()
	root := ui.Column().Style(style.Width(style.Fill), style.Radius(8), style.Background(k.Elevated), style.Overflow(style.Clip), style.FontSize(k.TextBase))
	ring(root, 1, k.Hairline)
	if o.Title != "" {
		root.Role(ui.RoleGroup).Label(o.Title)
	}
	var panel ui.Element
	root.Children(func() {
		if o.Title != "" || o.Actions != nil {
			ui.Row().Style(style.Gap(8), style.Align(style.Center), style.Padding(8, 16), style.MinHeight(36), style.FontWeight(500), style.TextColor(k.TextSubtle)).Children(func() {
				if o.Icon != nil {
					icon(o.Icon, 16)
				}
				ui.Text(o.Title).Style(style.SingleLine(true), style.Grow(1))
				if o.Actions != nil {
					ui.Row().Style(style.Gap(4), style.Align(style.Center), style.FontWeight(400)).Children(o.Actions)
				}
			})
		}
		panel = ui.Column().Style(style.Gap(8), style.Padding(16, 12, 16, 16), style.Radius(8), style.Background(k.Base), style.TextColor(k.TextDefault))
		ring(panel, 1, k.Fill)
		if body != nil {
			panel.Children(body)
		}
	})
	return panel
}
