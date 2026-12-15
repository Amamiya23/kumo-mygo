package kumo

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Code creates code within text, in the monospace font at the small size.
func Code(code string) ui.Element {
	k := tok()
	return ui.Text(code).Style(style.Font(k.MonoFont), style.FontSize(k.TextSM), style.TextColor(k.TextDefault), style.TextBackground(k.Tint))
}

// CodeBlockOptions configures CodeBlock.
type CodeBlockOptions struct {
	// Copy adds a button copying the code at the top right.
	Copy bool
	// MaxHeight scrolls the code past this height, when set.
	MaxHeight float32
}

// CodeBlock creates a block of code, as Kumo's CodeBlock: monospace lines
// 20 DIPs apart in a rounded, bordered panel of the base fill, selectable
// and kept as written, scrolling sideways when long.
func CodeBlock(code string, opts ...CodeBlockOptions) ui.Element {
	o := first(opts)
	k := tok()
	panel := ui.Box().Style(style.Width(style.Fill), style.MinWidth(0), style.Radius(6), style.BorderWidth(1), style.BorderColor(k.Fill), style.Background(k.Base))
	panel.Children(func() {
		scroll := ui.ScrollView().Style(style.Width(style.Fill))
		if o.MaxHeight > 0 {
			scroll.Style(style.MaxHeight(o.MaxHeight))
		}
		scroll.Style(style.Padding(10)).Children(func() {
			ui.Text(code).Style(style.Font(k.MonoFont), style.FontSize(k.TextSM), style.FixedLineHeight(20), style.TextColor(k.TextDefault), style.NoWrap(true)).Selectable()
		})
		if o.Copy {
			ui.Box().Style(style.Position(style.Absolute), style.Top(4), style.Right(4)).Children(func() { copyButton(code, SizeSM) })
		}
	})
	return panel
}

// ClipboardTextOptions configures ClipboardText.
type ClipboardTextOptions struct {
	// Size is the field's size, as Input's.
	Size Size
	// Label names the value for assistive technology.
	Label string
}

// ClipboardText shows a value to copy, as an API token or an ID, in a
// read-only monospace field with a copy button at its end, as Kumo's
// ClipboardText.
func ClipboardText(value string, opts ...ClipboardTextOptions) ui.Element {
	o := first(opts)
	k := tok()
	m := inputSize(k, o.Size)
	box := ui.Row().Style(style.Height(m.h), style.Align(style.Stretch), style.Radius(m.radius), style.Background(k.Base), style.Overflow(style.Clip))
	ring(box, 1, k.Line)
	if o.Label != "" {
		box.Role(ui.RoleGroup).Label(o.Label)
	}
	box.Children(func() {
		ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Padding(0, m.px, 0, m.px)).Children(func() {
			ui.Text(value).Style(style.Font(k.MonoFont), style.FontSize(m.font-1), style.SingleLine(true), style.TextColor(k.TextDefault)).Selectable()
		})
		ui.Row().Style(style.Align(style.Center), style.Padding(0, 4, 0, 4), style.BorderColor(k.Line), style.BorderWidth(0, 0, 0, 1)).Children(func() {
			copyButton(value, SizeSM)
		})
	})
	return box
}
