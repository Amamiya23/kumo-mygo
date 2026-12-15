package kumo

import (
	"github.com/amigoer/kumo-mygo/icons/phosphor"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LayerDialogOptions configures a raised modal with a fixed header and
// action shelf. Desktop widths are 448 (SM), 576 (base) and 672 (LG);
// set Width to 768 for XL. Narrow windows use a bottom sheet.
type LayerDialogOptions struct {
	Title, Description string
	Size               Size
	Width              float32
	Top                bool
	// Actions builds the footer instead of the automatic close button.
	// Include an explicit dismissal action, especially in an alert.
	Actions func()
	// Alert blocks outside clicks but still allows Escape.
	Alert bool
	// DismissDisabled blocks Escape, outside clicks and automatic close.
	// Actions are application-owned: disable them separately while busy.
	// Setting open to false programmatically always closes the dialog.
	DismissDisabled func() bool
}

// LayerDialog shows a scrollable body in a separate surface inside the
// modal. MyGo owns focus containment and restoration.
func LayerDialog(open *ui.Signal[bool], o LayerDialogOptions, body func()) {
	k := tok()
	size := ui.Current().Size()
	small := func() bool { return size.Get().Width < 640 }
	blocked := func() bool { return o.DismissDisabled != nil && o.DismissDisabled() }
	width := o.Width
	if width <= 0 {
		width = 576
		switch o.Size {
		case SizeXS, SizeSM:
			width = 448
		case SizeLG:
			width = 672
		}
	}
	// DialogBase requests dismissal through its signal. Refuse outside
	// presses for alerts without writing false to the caller's signal.
	shown := open
	if o.Alert || o.DismissDisabled != nil {
		shown = ui.NewSignal(open.Peek())
		ui.Watch(open.Get, func(v, _ bool) { shown.Set(v) })
		ui.Watch(shown.Get, func(v, _ bool) {
			if !v && open.Peek() {
				if o.Alert || blocked() {
					shown.Set(true)
				} else {
					open.Set(false)
				}
			}
		})
	}
	ui.DialogBase(shown, func(back, panel ui.Element) {
		back.Style(style.Background(k.Recessed.Alpha(.8)), style.Align(style.Center), style.Dynamic(func() style.Attr {
			if small() {
				return style.Of(style.Justify(style.End), style.Padding(0))
			}
			if o.Top {
				return style.Of(style.Justify(style.Start), style.Padding(64, 24, 24, 24))
			}
			return style.Of(style.Justify(style.Center), style.Padding(24))
		}))
		panel.Label(o.Title).Description(o.Description).Style(style.Direction(style.Vertical), style.Background(k.Elevated), style.Padding(6),
			style.FontSize(k.TextBase), style.TextColor(k.TextDefault), style.Dynamic(func() style.Attr {
				s := size.Get()
				if small() {
					return style.Of(style.Width(s.Width), style.MaxHeight(.85*s.Height), style.Radius(0))
				}
				inset := float32(48)
				if o.Top {
					inset = 88
				}
				return style.Of(style.Width(min(width, s.Width-48)), style.MaxHeight(max(0, s.Height-inset)), style.Radius(12))
			}))
		ring(panel, 1, k.Line)
		if o.Alert {
			panel.Role(ui.RoleAlertDialog)
			panel.OnKey(func(e ui.KeyEvent) bool {
				if e.Key != ui.KeyEscape || e.Mods != 0 {
					return false
				}
				if !blocked() {
					open.Set(false)
				}
				return true
			})
		}
		panel.Children(func() {
			surface := ui.Column().Style(style.Background(k.Base), style.Radius(8), style.Shrink(1), style.MinHeight(0), style.Overflow(style.Clip))
			ring(surface, 1, k.Line)
			surface.Children(func() {
				ui.Row().Style(style.Padding(16), style.Gap(12), style.Align(style.Start), style.Shrink(0)).Children(func() {
					ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(4)).Children(func() {
						ui.Text(o.Title).Level(2).Style(style.FontWeight(600), style.FontSize(k.TextBase*1.25))
						if o.Description != "" {
							ui.Text(o.Description).Style(style.TextColor(k.TextSubtle), style.LineHeight(1.5))
						}
					})
					if o.Actions == nil {
						Button(Strings.Close, ButtonOptions{Shape: ShapeSquare, Variant: ButtonGhost, Icon: phosphor.X}).Disabled(blocked).OnClick(func() {
							if !blocked() {
								open.Set(false)
							}
						})
					}
				})
				if body != nil {
					ui.ScrollView().Style(style.Width(style.Fill), style.MinHeight(0), style.Shrink(1)).Children(func() {
						ui.Column().Style(style.Padding(0, 16, 16, 16), style.Gap(12)).Children(body)
					})
				}
			})
			if o.Actions != nil {
				ui.Row().Style(style.Padding(12, 10, 6, 10), style.Gap(8), style.Justify(style.End), style.Align(style.Center), style.Shrink(0), style.Wrap(true)).Children(o.Actions)
			}
		})
	})
}
