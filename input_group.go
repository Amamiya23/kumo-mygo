package kumo

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// InputGroupOptions adds custom content on either side of a shared text field.
// The callbacks run inside the group and can add icons, text or buttons.
type InputGroupOptions struct {
	InputOptions
	Leading, Trailing func()
}

// InputGroup creates one accessible input with a shared border and focus ring.
// Unlike Input's fixed Prefix and Suffix, its slots can contain controls.
// The returned element is the text input, not the outer group.
func InputGroup(value *ui.Signal[string], options ...InputGroupOptions) ui.Element {
	o := first(options)
	var input ui.Element
	build := func() {
		input = inputBoxParts(value, o.InputOptions, false, nil, o.Leading, o.Trailing)
	}
	if o.hasCaption() {
		Field(o.FieldOptions, build)
	} else {
		build()
	}
	return input
}

// InputGroupAddon is muted, noneditable content for an InputGroup slot.
func InputGroupAddon(text string, image ...IconFunc) ui.Element {
	k := tok()
	row := ui.Row().Style(style.Align(style.Center), style.Gap(4), style.NoShrink(true), style.TextColor(k.TextSubtle))
	row.Children(func() {
		if ic := first(image); ic != nil {
			icon(ic, 16)
		}
		if text != "" {
			ui.Text(text).Style(style.SingleLine(true)).Unselectable()
		}
	})
	return row
}

// InputGroupButton builds a compact action in an InputGroup slot.
func InputGroupButton(label string, opts ...ButtonOptions) ui.Element {
	o := first(opts)
	if o.Size == SizeBase {
		o.Size = SizeXS
	}
	return Button(label, o)
}
