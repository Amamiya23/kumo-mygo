package kumo

import (
	"github.com/amigoer/kumo-mygo/icons/phosphor"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DialogOptions configures Dialog. Size picks Kumo's widths: SizeSM 288,
// SizeBase 384, SizeLG 512 DIPs; Width sets any other, as Kumo's xl 768.
type DialogOptions struct {
	Size  Size
	Width float32
	// Title heads the dialog and names it; Description follows it in
	// subtle text.
	Title, Description string
	// Footer builds the actions at the bottom, aligned to the end, as a
	// secondary Cancel and a primary confirm Button.
	Footer func()
	// HideClose hides the close button at the top right.
	HideClose bool
	// Alert makes it Kumo's alert dialog, for a choice the user must make:
	// neither a click on the backdrop nor Escape closes it, only its
	// buttons, and assistive technology announces it as an alert.
	Alert bool
}

var dialogFade = fadeMotion(1, 0)
var dialogPop = fadeMotion(.9, 0)

// Dialog shows a modal dialog while *open, as Kumo's Dialog: a panel of
// the base fill, rounded 12 DIPs in a ring of the line color, near the top
// of the window over the recessed color dimming it. A click on the
// backdrop or Escape closes it, setting *open to false; so does its close
// button. body builds the content between the header and the footer.
// Focus moves into the dialog and stays there while it shows. It returns
// the panel, invalid while closed.
//
//	kumo.Dialog(app.confirm, kumo.DialogOptions{
//		Title: "Delete worker?", Description: "This cannot be undone.",
//		Footer: func() {
//			kumo.Button("Cancel").OnClick(func() { app.confirm.Set(false) })
//			kumo.Button("Delete", kumo.ButtonOptions{Variant: kumo.ButtonDestructive}).OnClick(app.delete)
//		},
//	}, nil)
func Dialog(open *ui.Signal[bool], o DialogOptions, body func()) {
	c := ui.Current()
	k := tok()
	width := o.Width
	if width <= 0 {
		switch o.Size {
		case SizeXS, SizeSM:
			width = 288
		case SizeLG:
			width = 512
		default:
			width = 384
		}
	}
	layerOpen := open
	if o.Alert {
		layerOpen = ui.NewSignal(open.Peek())
		ui.Watch(open.Get, func(v, _ bool) { layerOpen.Set(v) })
		ui.Watch(layerOpen.Get, func(v, _ bool) {
			if !v && open.Peek() {
				layerOpen.Set(true)
			}
		})
	}
	ui.DialogBase(layerOpen, func(backdrop, panel ui.Element) {
		size := c.Size()
		top := func() float32 {
			if size.Get().Width < 640 {
				return 32
			}
			return 64
		}
		backdrop.Style(style.Background(k.Recessed.Alpha(0.8))).Style(dialogFade).
			Style(style.Justify(style.Start)).Style(style.Align(style.Center)).Style(style.PaddingX(16), style.PaddingBottom(16), style.PaddingTop(top))
		panel.Style(style.Direction(style.Vertical)).Style(style.Width(width)).Style(style.MaxWidth(func() float32 { return max(0, size.Get().Width-32) })).Style(style.MaxHeight(func() float32 { return max(0, size.Get().Height-top()-16) })).
			Style(style.Radius(12)).Style(style.Background(k.Base)).Style(style.TextColor(k.TextDefault)).Style(style.FontSize(k.TextBase)).
			Style(style.Overflow(style.Clip)).Style(dialogPop)
		ring(panel, 1, k.Line)
		panel.Style(style.Shadow(style.BoxShadow{X: 0, Y: 20, Blur: 25, Spread: -5, Color: style.RGBA(0, 0, 0, 0.03), Inset: false})).Style(style.Shadow(style.BoxShadow{X: 0, Y: 8, Blur: 10, Spread: -6, Color: style.RGBA(0, 0, 0, 0.03), Inset: false}))
		if o.Alert {
			panel.Role(ui.RoleAlertDialog)
		}
		if o.Title != "" {
			panel.Label(o.Title)
		}
		if o.Description != "" {
			panel.Description(o.Description)
		}
		panel.Children(func() {
			ui.ScrollView().Style(style.Width(style.Fill), style.Grow(1), style.Shrink(1), style.MinHeight(0)).Children(func() {
				ui.Column().Style(style.Padding(32), style.Gap(16)).Children(func() {
					if o.Title != "" || o.Description != "" || (!o.HideClose && !o.Alert) {
						ui.Row().Style(style.Gap(16), style.Align(style.Start), style.Justify(style.SpaceBetween)).Children(func() {
							ui.Column().Style(style.Gap(8), style.Grow(1), style.MinWidth(0)).Children(func() {
								if o.Title != "" {
									ui.Text(o.Title).Style(style.FontSize(24*k.TextBase/14), style.FontWeight(600), style.LineHeight(1.25)).Level(2)
								}
								if o.Description != "" {
									ui.Text(o.Description).Style(style.TextColor(k.TextSubtle), style.LineHeight(1.5))
								}
							})
							if !o.HideClose && !o.Alert {
								b := Button(Strings.Close, ButtonOptions{Shape: ShapeSquare, Icon: phosphor.X})
								b.OnClick(func() {
									open.Set(false)
								})
							}
						})
					}
					if body != nil {
						body()
					}
				})
			})
			if o.Footer != nil {
				ui.Row().Style(style.Justify(style.End), style.Align(style.Center), style.Gap(8), style.Padding(0, 32, 32, 32), style.Wrap(true)).Children(o.Footer)
			}
		})
	})

}
