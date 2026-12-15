package kumo

import (
	"github.com/amigoer/kumo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Size is a control's size, as Kumo's size prop: SizeBase, the zero value,
// is the default; SizeXS and SizeSM are compact, SizeLG roomy. Components
// that have fewer sizes take the nearest.
type Size int

const (
	SizeBase Size = iota
	SizeXS
	SizeSM
	SizeLG
)

// IconFunc is an icon accessor, as phosphor.Plus (passed without calling
// it). Options take accessors so that an icon is parsed only once drawn.
type IconFunc = func() *ui.SVG

// tok returns the Kumo tokens of the frame.
func tok() *theme.Tokens { return theme.Of() }

// dimmed gives a disabled control Kumo's disabled look. The bases own the
// disabled semantics: no clicks, no focus, and assistive technology told.
func dimmed(e ui.Element) ui.Element {
	e.DimDisabled(false).Style(style.Disabled(style.Opacity(0.5), style.Cursor(style.CursorNotAllowed)))
	return e
}

// shadowXS is Tailwind's shadow-xs, which Kumo's controls cast:
// 0 1px 2px rgb(0 0 0 / 0.05).
func shadowXS(e ui.Element) ui.Element {
	return e.Style(style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: style.RGBA(0, 0, 0, 0.05), Inset: false}))
}

// shadowFloat is the shadow of Kumo's floating layers, popovers, menus and
// dialogs: a crisp edge and a soft drop (shadow-lg in the drop color).
func shadowFloat(e ui.Element, k *theme.Tokens) ui.Element {
	return e.Style(style.Shadow(style.BoxShadow{X: 0, Y: 10, Blur: 15, Spread: -3, Color: k.ShadowDrop, Inset: false})).Style(style.Shadow(style.BoxShadow{X: 0, Y: 4, Blur: 6, Spread: -4, Color: k.ShadowDrop, Inset: false}))
}

// ring draws Kumo's 1px ring, an outline that takes no room, as CSS's
// box-shadow rings do, outside the border box.
func ring(e ui.Element, width float32, c style.Color) ui.Element {
	if c.A == 0 || width <= 0 {
		return e
	}
	return e.Style(style.Shadow(style.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: width, Color: c, Inset: false}))
}

// focusRing draws Kumo's keyboard focus ring, 2px of the brand color, on an
// element that turned MyGo's own off with FocusRing(false).
func focusRing(e ui.Element, k *theme.Tokens, radius float32) ui.Element {
	e.FocusRing(true).FocusRingColor(k.Brand)
	return e
}

// icon builds an icon from an accessor, sized s, when there is one.
func icon(f IconFunc, s float32) ui.Element {
	if f == nil {
		return ui.Element{}
	}
	return ui.Icon(f()).Style(style.Width(s), style.Height(s), style.NoShrink(true))
}

// first returns the first of opts, or the zero value.
func first[T any](opts []T) T {
	var o T
	if len(opts) > 0 {
		o = opts[0]
	}
	return o
}
