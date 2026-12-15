package kumo

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PopoverSide is where a popover or menu opens beside its anchor.
type PopoverSide int

const (
	// SideBottom, the default, opens below the anchor, or above it where
	// there is no room below.
	SideBottom PopoverSide = iota
	SideTop
	SideLeft
	SideRight
)

// PopoverOptions configures Popover.
type PopoverOptions struct {
	// Title and Description head the popover.
	Title, Description string
	Side               PopoverSide
	// Width fixes the popover's width; it fits its content otherwise, up
	// to 360 DIPs.
	Width float32
}

func fadeMotion(scale, y float32) style.Attr {
	return style.Of(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut}}),
		style.Enter(style.Opacity(0), style.Scale(scale), style.Translate(0, y)),
		style.Exit(style.Opacity(0), style.Scale(scale), style.Translate(0, y)))
}

var popTransition = fadeMotion(.96, 0)

// Popover shows a panel beside anchor while *open, as Kumo's Popover: the
// base fill, rounded 8 DIPs in a ring of the line color, padded 16 by 12.
// The app opens it, as from anchor's Clicked; a press outside or Escape
// closes it. Register it once after building anchor.
//
//	b := kumo.Button("Share")
//	b.OnClick(func() { app.share.Set(!app.share.Peek()) })
//	kumo.Popover(b, app.share, kumo.PopoverOptions{Title: "Share"}, func() { … })
func Popover(anchor ui.Element, open *ui.Signal[bool], o PopoverOptions, body func()) {
	k := tok()
	anchor.Expanded(open)
	ui.PopoverBase(anchor, open, func(panel ui.Element) {
		stylePopup(panel, k)
		panel.Style(style.Padding(12, 16)).Style(style.Gap(8)).Style(style.FontSize(k.TextSM)).Style(style.MaxWidth(360)).Style(popTransition)
		if o.Width > 0 {
			panel.Style(style.Width(o.Width))
		}
		if o.Title != "" {
			panel.Label(o.Title)
		}
		panel.Children(func() {
			if o.Title != "" || o.Description != "" {
				ui.Column().Children(func() {
					if o.Title != "" {
						ui.Text(o.Title).Style(style.FontSize(k.TextBase), style.FontWeight(500), style.FixedLineHeight(24))
					}
					if o.Description != "" {
						ui.Text(o.Description).Style(style.FontSize(k.TextBase), style.TextColor(k.TextSubtle), style.FixedLineHeight(24))
					}
				})
			}
			if body != nil {
				body()
			}
		})
	}, popupPlacement(o.Side, style.Start, 8))
}

func popupPlacement(side PopoverSide, align style.Alignment, gap float32) ui.Placement {
	pos := ui.SideBottom
	switch side {
	case SideTop:
		pos = ui.SideTop
	case SideLeft:
		pos = ui.SideLeft
	case SideRight:
		pos = ui.SideRight
	}
	return ui.Placement{Side: pos, Align: align, Offset: gap}
}
