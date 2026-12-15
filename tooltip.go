package kumo

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TooltipSide is where a tooltip shows beside its anchor.
type TooltipSide int

const (
	// TooltipTop, the default, shows above the anchor, or below it where
	// there is no room above.
	TooltipTop TooltipSide = iota
	TooltipBottom
	TooltipLeft
	TooltipRight
)

// TooltipOptions configures Tooltip.
type TooltipOptions struct {
	Side TooltipSide
}

var tooltipTransition = fadeMotion(.9, 0)

// Tooltip shows text beside anchor while the pointer rests on it or the
// keyboard focus comes to it, in Kumo's look: a small card of the base
// surface with a hairline outline. Call it once after building anchor.
// The text also becomes anchor's accessible description.
func Tooltip(anchor ui.Element, text string, opts ...TooltipOptions) {
	if text == "" || !anchor.Valid() {
		return
	}
	o := first(opts)
	k := tok()
	side := ui.SideTop
	switch o.Side {
	case TooltipBottom:
		side = ui.SideBottom
	case TooltipLeft:
		side = ui.SideLeft
	case TooltipRight:
		side = ui.SideRight
	}
	anchor.TooltipPlacement(ui.Placement{Side: side, Align: style.Center, Offset: 10})
	ui.TooltipBase(anchor, text, func(tip ui.Element) {
		tip.Style(style.Direction(style.Vertical)).Style(style.MaxWidth(320)).Style(style.Padding(6, 10)).Style(style.Radius(6)).
			Style(style.Background(k.Base)).Style(style.TextColor(k.TextDefault)).Style(style.FontSize(k.TextSM)).
			Style(style.BorderWidth(1), style.BorderColor(k.Line)).Style(tooltipTransition)
		tip.Style(style.Shadow(style.BoxShadow{X: 0, Y: 4, Blur: 6, Spread: -1, Color: k.ShadowDrop, Inset: false})).Style(style.Shadow(style.BoxShadow{X: 0, Y: 2, Blur: 4, Spread: -2, Color: k.ShadowDrop, Inset: false}))
		tip.Children(func() { ui.Text(text) })
	})
}
