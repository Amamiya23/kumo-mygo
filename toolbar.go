package kumo

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ToolbarOptions names the control group for assistive technology.
// Vertical switches layout and arrow navigation to the vertical axis.
type ToolbarOptions struct {
	Label    string
	Vertical bool
}

// Toolbar groups controls into one Tab stop. Pass one builder per cell;
// a builder can also provide a custom control, e.g. a link or a toggle.
// Arrows wrap between enabled controls; text editors keep their own keys.
func Toolbar(o ToolbarOptions, items ...func()) ui.Element {
	k := tok()
	axis := ui.Horizontal
	bar := ui.Row().Role(ui.RoleToolbar).Label(o.Label).Style(style.Background(k.Control), style.Radius(8), style.Align(style.Stretch))
	if o.Vertical {
		axis = ui.Vertical
		bar.Style(style.Direction(style.Vertical))
	}
	bar.Orientation(axis).FocusGroup(axis)
	bar.Style(style.Shadow(style.BoxShadow{Spread: 1, Color: k.Line}, style.BoxShadow{Y: 1, Blur: 2, Color: k.ShadowDrop}))
	bar.Children(func() {
		for i, item := range items {
			if i != 0 {
				divider := ui.Box().Style(style.Background(k.Line), style.Shrink(0))
				if o.Vertical {
					divider.Style(style.Height(1))
				} else {
					divider.Style(style.Width(1))
				}
			}
			item()
		}
	})
	return bar
}

// ToolbarButton uses the flat toolbar appearance, keeping icons, tooltip,
// loading and disabled semantics from Button.
func ToolbarButton(label string, opts ...ButtonOptions) ui.Element {
	o := first(opts)
	o.Variant = ButtonGhost
	return Button(label, o)
}

// ToolbarInput is a single-line editor with an accessible, visually hidden
// label. Prefix and Suffix can supply the input group's fixed addons.
func ToolbarInput(label string, value *ui.Signal[string], opts ...InputOptions) ui.Element {
	o := first(opts)
	o.FieldOptions = FieldOptions{Label: label, HideLabel: true}
	return Input(value, o)
}
