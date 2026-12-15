package kumo

import (
	"time"

	"github.com/amigoer/kumo-mygo/icons/phosphor"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LinkButtonOptions styles a navigation action. OnNavigate can hand the target
// to an application's own router. Otherwise MyGo opens it in the system.
type LinkButtonOptions struct {
	ButtonOptions
	External   bool
	OnNavigate func(string)
}

// LinkButton draws a navigation action with Kumo button styling and native
// link semantics. Without options it uses the ghost variant.
func LinkButton(label, target string, opts ...LinkButtonOptions) ui.Element {
	o := first(opts)
	if len(opts) == 0 {
		o.Variant = ButtonGhost
	}
	if o.External && o.Icon == nil {
		o.Icon = phosphor.ArrowSquareOut
	}
	c := ui.Current()
	b := Button(label, o.ButtonOptions).Role(ui.RoleLink)
	if target != "" {
		b.OnClick(func() {
			if o.OnNavigate != nil {
				o.OnNavigate(target)
			} else {
				c.OpenURL(target)
			}
		})
	}
	return b
}

// RefreshButton paints a square refresh action. While refreshing, it animates
// the icon (unless reduced motion is requested) and blocks repeat activation.
// A nil refreshing signal is equivalent to false.
func RefreshButton(label string, refreshing *ui.Signal[bool], opts ...ButtonOptions) ui.Element {
	if label == "" {
		label = "Refresh"
	}
	o, k := first(opts), tok()
	o.Shape = ShapeSquare
	c := ui.Current()
	b := ui.ButtonBase().Label(label)
	active := func() bool { return o.Loading || (refreshing != nil && refreshing.Get()) }
	b.Disabled(func() bool { return o.Disabled || active() })
	StyleButton(b, o)
	dimmed(b)
	b.Children(func() {
		size := buttonSize(k, o.Size).icon
		ui.DynamicOn(func() bool { return active() && !c.Preferences().ReduceMotion }, func(spin bool) {
			el := icon(phosphor.ArrowsClockwise, size)
			if spin {
				turn := ui.Loop(time.Second, ui.Linear)
				el.Style(style.Rotate(func() float32 { return 360 * turn.Get() }))
			}
		})
	})
	Tooltip(b, label)
	return b
}
