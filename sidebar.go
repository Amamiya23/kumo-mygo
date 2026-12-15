package kumo

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SidebarOptions configures Sidebar.
type SidebarOptions struct {
	// Width is the open sidebar's width, 260 DIPs when 0.
	Width float32
	// Collapsed, when set and true, narrows the sidebar to its items'
	// icons, 57 DIPs; SidebarTrigger toggles it.
	Collapsed *ui.Signal[bool]
	// Header builds the strip at the top, 58 DIPs high, as a logo and a
	// SidebarTrigger; Footer the strip at the bottom, 48 DIPs high.
	Header, Footer func()
	// Floating draws the sidebar as a rounded card with a shadow, away
	// from the window's edges, in place of a column with a rule.
	Floating bool
}

const sidebarSlide = 200 * time.Millisecond

// Sidebar creates an app's navigation column, as Kumo's Sidebar: the base
// fill with a rule on its end side, a header, the groups and items body
// builds, scrolling, and a footer. Put it first in a row with the page
// beside it Growing.
func Sidebar(o SidebarOptions, body func()) ui.Element {
	k := tok()
	w := o.Width
	if w <= 0 {
		w = 260
	}
	side := ui.Column().Style(style.Height(style.Fill), style.NoShrink(true), style.Background(k.Base), style.TextColor(k.TextDefault), style.Overflow(style.Clip), style.Width(w), ui.Animate(&ui.Transition{Size: true, Animation: ui.Animation{Duration: sidebarSlide, Ease: ui.EaseOut}}))
	if o.Collapsed != nil {
		side.Style(style.When(o.Collapsed, style.Width(57)))
	}
	if o.Floating {
		side.Style(style.Margin(8)).Style(style.Radius(12)).Style(style.BorderWidth(1), style.BorderColor(k.Line))
		shadowFloat(side, k)
	} else {
		side.Style(style.BorderWidth(0, 1, 0, 0)).Style(style.BorderColor(k.Line))
	}
	side.Children(func() {
		if o.Header != nil {
			ui.Row().Style(style.Height(58), style.NoShrink(true), style.Gap(4), style.Padding(0, 12, 0, 12), style.Align(style.Center), style.BorderColor(k.Line), style.BorderWidth(0, 0, 1, 0)).Children(o.Header)
		}
		ui.ScrollView().Style(style.Grow(1), style.MinHeight(0), style.Width(style.Fill)).Children(func() {
			ui.Column().Style(style.Gap(16), style.Padding(12, 8)).Children(body)
		})
		if o.Footer != nil {
			ui.Row().Style(style.Height(48), style.NoShrink(true), style.Gap(16), style.Padding(0, 12, 0, 12), style.Align(style.Center), style.BorderColor(k.Line), style.BorderWidth(1, 0, 0, 0)).Children(o.Footer)
		}
	})
	return side
}

// SidebarGroup lays out items under a label, as Kumo's Sidebar.Group with
// its GroupLabel: small medium-weight subtle text above a column of items.
// While the sidebar is collapsed, pass an empty label.
func SidebarGroup(label string, items func()) ui.Element {
	k := tok()
	g := ui.Column().Style(style.Gap(2)).Role(ui.RoleGroup)
	if label != "" {
		g.Label(label)
	}
	g.Children(func() {
		if label != "" {
			ui.Text(label).Style(style.Margin(4, 0, 8, 0), style.Padding(0, 12, 0, 12), style.FontSize(k.TextSM), style.FontWeight(500), style.TextColor(k.TextSubtle), style.SingleLine(true)).Unselectable()
		}
		items()
	})
	return g
}

// SidebarItem creates an item of a sidebar, as Kumo's Sidebar.MenuButton:
// an icon and a label in a 34 DIP row, tinted while hovered and, with the
// strong text color, while active, the page shown. With collapsed set it
// shows only the icon, its label in a tooltip. Use OnClick to handle selection.
func SidebarItem(label string, ic IconFunc, active, collapsed bool) ui.Element {
	k := tok()
	b := ui.ButtonBase().Label(label).Style(style.MinHeight(34), style.Width(style.Fill), style.Gap(8), style.Radius(8), style.Justify(style.Start), style.Align(style.Center), style.FontSize(k.TextSM), style.FontWeight(500), style.Cursor(style.CursorPointer)).FocusRing(false)
	if collapsed {
		b.Style(style.Justify(style.Center)).Style(style.PaddingX(0))
	} else {
		b.Style(style.PaddingX(12))
	}
	b.Style(style.TextColor(k.TextSubtle), style.Hover(style.Background(k.Tint), style.TextColor(k.TextDefault)))
	if active {
		b.Style(style.Background(k.Tint), style.TextColor(k.TextStrong))
	}
	focusRing(b, k, 8)
	b.Children(func() {
		if ic != nil {
			icon(ic, 16)
		}
		if !collapsed {
			ui.Text(label).Style(style.SingleLine(true))
		}
	})
	if collapsed {
		Tooltip(b, label, TooltipOptions{Side: TooltipRight})
	}
	return b
}

// SidebarTrigger creates the button that collapses and expands a sidebar,
// toggling *collapsed: a 34 DIP square in the subtle color.
func SidebarTrigger(collapsed *ui.Signal[bool], ic IconFunc) ui.Element {
	k := tok()
	b := ui.ButtonBase().Style(style.Width(34), style.Height(34), style.Radius(8), style.Align(style.Center), style.Justify(style.Center), style.Cursor(style.CursorPointer)).FocusRing(false).
		Label("Toggle sidebar").Expanded(func() bool { return !collapsed.Get() })
	b.Style(style.TextColor(k.TextSubtle), style.Hover(style.Background(k.Tint), style.TextColor(k.TextDefault)))
	focusRing(b, k, 8)
	b.Children(func() { icon(ic, 18) })
	b.OnClick(func() {
		collapsed.Set(!collapsed.Peek())
	})
	return b
}
