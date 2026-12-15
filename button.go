package kumo

import (
	"github.com/amigoer/kumo-mygo/internal/oklch"
	"github.com/amigoer/kumo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ButtonVariant is a button's visual weight, as Kumo's variant prop.
type ButtonVariant int

const (
	// ButtonSecondary, the default, is the bordered button for most
	// actions.
	ButtonSecondary ButtonVariant = iota
	// ButtonPrimary is the brand-filled main action of a view.
	ButtonPrimary
	// ButtonGhost has no background until hovered, for tertiary actions.
	ButtonGhost
	// ButtonDestructive is the danger-filled button for deleting.
	ButtonDestructive
	// ButtonSecondaryDestructive is a secondary button with danger text,
	// for a dangerous action that is not the main one.
	ButtonSecondaryDestructive
	// ButtonOutline is bordered over a transparent background.
	ButtonOutline
)

// ButtonShape is a button's shape.
type ButtonShape int

const (
	// ShapeBase is the rectangular button with a label.
	ShapeBase ButtonShape = iota
	// ShapeSquare and ShapeCircle are icon-only buttons; their label is
	// the accessible name and the tooltip.
	ShapeSquare
	ShapeCircle
)

// ButtonOptions configures Button. The zero value is a base-size
// secondary button.
type ButtonOptions struct {
	Variant ButtonVariant
	Size    Size
	Shape   ButtonShape
	// Icon is drawn before the label, as phosphor.Plus.
	Icon IconFunc
	// Loading shows a spinner in place of the icon and disables the button.
	Loading bool
	// Disabled disables the button.
	Disabled bool
	// Tooltip, when set, shows on hover; icon-only buttons show their label
	// when it is empty.
	Tooltip string
	// FullWidth stretches the button across its parent and centers its
	// content.
	FullWidth bool
}

// buttonMetrics are the height, horizontal padding, gap, radius, font size
// and icon size of a button size: Kumo's h-*, px-*, gap-*, rounded-* and
// text-* classes.
type buttonMetrics struct {
	h, px, gap, radius, font, icon float32
}

func buttonSize(k *theme.Tokens, s Size) buttonMetrics {
	switch s {
	case SizeXS:
		return buttonMetrics{h: 20, px: 6, gap: 4, radius: 4, font: k.TextXS, icon: 12}
	case SizeSM:
		return buttonMetrics{h: 26, px: 8, gap: 4, radius: 6, font: k.TextXS, icon: 14}
	case SizeLG:
		return buttonMetrics{h: 40, px: 16, gap: 8, radius: 8, font: k.TextBase, icon: 18}
	}
	return buttonMetrics{h: 36, px: 12, gap: 6, radius: 8, font: k.TextBase, icon: 16}
}

// Button creates a button showing label, styled as Kumo's Button. Use OnClick:
//
//	kumo.Button("Deploy", kumo.ButtonOptions{Variant: kumo.ButtonPrimary, Icon: phosphor.Rocket}).OnClick(app.deploy)
//
// The label is also the accessible name. An icon-only button (ShapeSquare
// or ShapeCircle) still takes a label, which names it and becomes its
// tooltip.
func Button(label string, opts ...ButtonOptions) ui.Element {
	o := first(opts)
	b := ui.ButtonBase()
	if o.Disabled || o.Loading {
		b.Disabled(true)
	}
	if label != "" {
		b.Label(label)
	}
	StyleButton(b, o)
	k := tok()
	m := buttonSize(k, o.Size)
	iconOnly := o.Shape != ShapeBase
	b.Children(func() {
		switch {
		case o.Loading:
			Loader(m.icon, buttonForeground(k, o.Variant))
		case o.Icon != nil:
			icon(o.Icon, m.icon)
		}
		if !iconOnly && label != "" {
			ui.Text(label).Style(style.SingleLine(true))
		}
	})
	tip := o.Tooltip
	if tip == "" && iconOnly {
		tip = label
	}
	if tip != "" {
		Tooltip(b, tip)
	}
	return b
}

// StyleButton gives an element that takes clicks, a ui.ButtonBase or the
// trigger of another widget, the look of a Kumo button: its size, colors,
// ring and the states of the pointer. Button calls it; use it to give
// MyGo's parts, as a SelectBase's Trigger, a button's face.
func StyleButton(b ui.Element, o ButtonOptions) ui.Element {
	k := tok()
	m := buttonSize(k, o.Size)
	b.Style(style.Height(m.h)).Style(style.Gap(m.gap)).Style(style.Radius(m.radius)).Style(style.FontSize(m.font)).Style(style.FontWeight(500)).
		Style(style.Align(style.Center)).Style(style.NoShrink(true)).FocusRing(false).Style(style.Cursor(style.CursorPointer))
	switch o.Shape {
	case ShapeSquare:
		b.Style(style.Width(m.h)).Style(style.Justify(style.Center))
	case ShapeCircle:
		b.Style(style.Width(m.h)).Style(style.Justify(style.Center)).Style(style.Radius(m.h / 2))
	default:
		b.Style(style.PaddingX(m.px))
		if o.Icon != nil || o.Loading {
			// Icons carry whitespace in their view box: Kumo trims the
			// leading padding to match the trailing one optically.
			b.Style(style.PaddingStart(m.px - 2))
		}
	}
	if o.FullWidth {
		b.Style(style.Width(style.Fill)).Style(style.Justify(style.Center))
	}
	switch o.Variant {
	case ButtonPrimary, ButtonDestructive:
		token := k.Brand
		if o.Variant == ButtonDestructive {
			token = k.Danger
		}
		gradient := func(from, to style.Color) style.Attr {
			return ui.GradientFill(ui.LinearGradient{Angle: 180, From: from, To: to, Oklab: true})
		}
		b.Style(style.Background(token), gradient(oklch.Lighten(token, .15), token),
			style.Hover(gradient(oklch.Lighten(token, .30), token)),
			style.Pressed(gradient(token, oklch.Darken(token, .08))),
			style.Shadow(style.BoxShadow{Spread: 1, Color: oklch.Darken(token, .10)},
				style.BoxShadow{Spread: 1, Color: oklch.Lighten(token, .30), Inset: true}))
	case ButtonGhost:
		b.Style(style.Background(style.Transparent), style.Hover(style.Background(k.Tint)), style.Pressed(style.Background(k.Fill)))
	case ButtonOutline:
		ring(b, 1, k.Line)
		b.Style(style.Background(style.Transparent), style.Hover(style.Background(k.Tint)), style.Pressed(style.Background(k.Fill)))
	default:
		ring(b, 1, k.Line)
		b.Style(style.Background(k.Base), style.Hover(style.Background(k.Tint)), style.Pressed(style.Background(k.Fill)))
	}
	b.Style(style.TextColor(buttonForeground(k, o.Variant)))
	focusRing(b, k, m.radius)
	return dimmed(b)
}

// buttonForeground is the text color of a variant, which its icons and
// spinner take.
func buttonForeground(k *theme.Tokens, v ButtonVariant) style.Color {
	switch v {
	case ButtonPrimary, ButtonDestructive:
		return style.Hex("#ffffff")
	case ButtonSecondaryDestructive:
		return k.TextDanger
	}
	return k.TextDefault
}
