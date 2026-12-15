package kumo

import (
	"github.com/amigoer/kumo-mygo/icons/phosphor"
	"github.com/amigoer/kumo-mygo/icons/phosphor/fill"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Toast kinds, the Type of a ui.Toast, which color its icon, title and
// ring as Kumo's toast variants do.
const (
	ToastDefault = ""
	ToastSuccess = "success"
	ToastInfo    = "info"
	ToastWarning = "warning"
	ToastError   = "error"
)

// Notify shows a toast, as Kumo's toast manager's notify: a title, a
// description and a kind (ToastSuccess, …, or ToastDefault). It returns
// its ID, for c.CloseToast. For an action or another timeout, call
// c.AddToast with a ui.Toast of your own; Toaster draws it the same way.
func Notify(title, description, kind string) string {
	c := ui.Current()
	return c.AddToast(ui.Toast{Title: title, Description: description, Type: kind})
}

var toastMotion = fadeMotion(1, 40)

// Toaster draws the window's toasts in Kumo's look, in place of MyGo's:
// stacked in the bottom right corner, 340 DIPs wide, each a translucent
// card of the base fill, rounded 12 DIPs, ringed in the color of its kind.
// Call it once in the root view, wherever; add toasts with Notify or
// c.AddToast.
func Toaster() {
	c := ui.Current()
	k := tok()
	width := c.Size()
	edge := func() float32 {
		if width.Get().Width < 640 {
			return 16
		}
		return 32
	}
	ui.ToastViewportBase(func(viewport ui.Element) {
		viewport.Style(style.Position(style.Absolute), style.Bottom(edge), style.InsetEnd(edge), style.Align(style.End), style.Gap(12))
	}, func(part ui.ToastParts) {
		t := part.Toast
		root := part.Root.Style(style.Direction(style.Vertical), style.Width(func() float32 { return max(0, min(340, width.Get().Width-2*edge())) }), style.Padding(12, 16), style.Gap(4), style.Radius(12), style.TextColor(k.TextDefault), toastMotion)
		// Kumo layers a translucent tint of the kind over the card.
		accent, base, tint := k.TextDefault, k.Base, k.Base.Alpha(0.9)
		var ic IconFunc
		switch t.Type {
		case ToastSuccess:
			accent, ic, tint = k.Success, fill.CheckCircle, k.SuccessTint.Alpha(0.2)
		case ToastInfo:
			accent, ic, tint, base = k.Info, fill.Info, k.InfoTint.Alpha(0.5), k.Control
		case ToastWarning:
			accent, ic, tint = k.Warning, fill.Warning, k.WarningTint.Alpha(0.5)
		case ToastError:
			accent, ic, tint = k.Danger, fill.WarningOctagon, k.DangerTint.Alpha(0.5)
		}
		root.Style(style.Background(tint.Over(base)))
		outline := style.BoxShadow{Spread: 1, Color: k.Line}
		if ic != nil {
			outline.Spread = .5
			outline.Color = accent
		}
		root.Style(style.Shadow(outline, style.BoxShadow{Y: 10, Blur: 15, Spread: -3, Color: k.ShadowDrop}, style.BoxShadow{Y: 4, Blur: 6, Spread: -4, Color: k.ShadowDrop}))
		descriptionColor := k.TextSubtle
		if ic != nil {
			descriptionColor = accent
		}
		root.Children(func() {
			ui.Row().Style(style.Gap(8), style.Align(style.Start), style.PaddingEnd(20)).Children(func() {
				if ic != nil {
					icon(ic, 16).Style(style.TextColor(accent), style.Margin(2, 0, 0, 0))
				}
				ui.Column().Style(style.Gap(4), style.Grow(1), style.MinWidth(0)).Children(func() {
					if t.Title != "" {
						title := ui.Text(t.Title).Style(style.FontSize(16*k.TextBase/14), style.FontWeight(600), style.FixedLineHeight(20))
						if ic != nil {
							title.Style(style.TextColor(accent))
						}
					}
					if t.Description != "" {
						ui.Text(t.Description).Style(style.FontSize(k.TextBase), style.FixedLineHeight(20), style.TextColor(descriptionColor))
					}
				})
			})
			if t.Action != "" {
				ui.Row().Style(style.Gap(8), style.Margin(8, 0, 4, 0)).Children(func() {
					a := part.ActionButton().Label(t.Action)
					StyleButton(a, ButtonOptions{Size: SizeSM})
					if ic != nil {
						a.Style(style.TextColor(accent), style.Background(style.Transparent), style.Hover(style.Background(accent.Alpha(.08))))
						ring(a, 1, accent.Alpha(.5))
					}
					a.Children(func() { ui.Text(t.Action).Style(style.SingleLine(true)) })
				})
			}
			xc := k.TextSubtle
			if ic != nil {
				xc = accent
			}
			x := part.CloseButton().Label(Strings.Close).Style(style.Position(style.Absolute)).Style(style.Top(8)).Style(style.InsetEnd(8)).Style(style.Width(20), style.Height(20)).
				Style(style.Radius(4)).Style(style.TextColor(xc)).Style(style.Cursor(style.CursorPointer))
			x.Style(style.Hover(style.Background(xc.Alpha(.15))))
			x.Children(func() { icon(phosphor.X, 12) })
		})
	})
}
