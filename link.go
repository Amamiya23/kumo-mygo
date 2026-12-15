package kumo

import (
	"github.com/amigoer/kumo-mygo/icons/phosphor"
	"github.com/amigoer/kumo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LinkVariant is a link's look, as Kumo's Link variant prop.
type LinkVariant int

const (
	// LinkInline, the default, is underlined text in the link color.
	LinkInline LinkVariant = iota
	// LinkCurrent is underlined in the color of the text around it.
	LinkCurrent
	// LinkPlain is the link color without an underline, fading on hover.
	LinkPlain
)

// LinkOptions configures Link.
type LinkOptions struct {
	Variant LinkVariant
	// External adds an arrow out after the text, for a link leaving the
	// app.
	External bool
}

// Link creates a text that opens url when clicked, styled as Kumo's Link.
// A url without a scheme goes to a page of the window's Router, as MyGo's
// Link does. With an empty url, use OnClick to supply an action.
func Link(label, url string, opts ...LinkOptions) ui.Element {
	o := first(opts)
	k := tok()
	// A text element cannot hold the arrow, so the text and the arrow are
	// a row.
	if o.External && url != "" {
		r := ui.Row().Style(style.Gap(3), style.Align(style.Center))
		r.Children(func() {
			styleLink(ui.Link(label, url), o, k)
			icon(phosphor.ArrowSquareOut, 14)
		})
		return r
	}
	// An empty url has no link element to name itself: the button takes the
	// label for assistive technology and draws it.
	custom := url == ""
	var l ui.Element
	if custom {
		l = ui.ButtonBase().Role(ui.RoleLink).Label(label)
	} else {
		l = ui.Link(label, url)
	}
	styleLink(l, o, k)
	if custom {
		l.Style(style.Gap(3)).Style(style.Align(style.Center)).Children(func() {
			ui.Text(label)
			if o.External {
				icon(phosphor.ArrowSquareOut, 14)
			}
		})
	}
	return l
}

func styleLink(l ui.Element, o LinkOptions, k *theme.Tokens) {
	l.Style(style.Cursor(style.CursorPointer))
	switch o.Variant {
	case LinkCurrent:
		l.Style(style.Underline(true), style.DecorationThickness(1), style.DecorationColor(k.TextDefault.Alpha(.35)), style.Hover(style.DecorationColor(k.TextDefault)))
	case LinkPlain:
		l.Style(style.TextColor(k.TextLink), style.Hover(style.TextColor(k.TextLink.Alpha(.7))))
	default:
		l.Style(style.TextColor(k.TextLink), style.Underline(true), style.DecorationThickness(1), style.DecorationColor(k.TextLink.Alpha(.35)), style.Hover(style.DecorationColor(k.TextLink)))
	}
}
