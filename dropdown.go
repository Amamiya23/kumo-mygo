package kumo

import (
	"github.com/amigoer/kumo-mygo/icons/phosphor"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MenuItem is an entry of a DropdownMenu. Set one of Label, Header or
// Separator.
type MenuItem struct {
	// Label is the item's text; OnSelect runs as it is chosen, by a
	// click, Enter or Space, and the menu closes.
	Label    string
	OnSelect func()
	// Icon is drawn before the label; items of a menu with icons line up.
	Icon IconFunc
	// Shortcut shows a key combination at the end, as "⌘K".
	Shortcut string
	// Danger colors a destructive item, as Delete.
	Danger bool
	// Disabled grays the item out and keeps it from being chosen.
	Disabled bool
	// Checked, when not nil, makes it a checkbox item toggling *Checked,
	// marked with a check while true; the menu stays open.
	Checked *ui.Signal[bool]
	// Header makes it a group heading in semibold, not chosen.
	Header bool
	// Separator makes it a hairline between groups.
	Separator bool
}

// DropdownMenu shows a menu of items beside anchor while *open, as Kumo's
// DropdownMenu: a panel of the control fill, rounded 8 DIPs in a ring of
// the line color, whose items tint as the pointer or the arrows reach
// them. The app opens it, as from anchor's Clicked; a press outside,
// Escape or choosing an item closes it. Call it once after building anchor.
//
//	b := kumo.Button("Actions", kumo.ButtonOptions{Icon: phosphor.DotsThree})
//	b.OnClick(func() { app.menu.Set(!app.menu.Peek()) })
//	kumo.DropdownMenu(b, app.menu, []kumo.MenuItem{
//		{Label: "Rename", Icon: phosphor.PencilSimple, OnSelect: app.rename},
//		{Separator: true},
//		{Label: "Delete", Icon: phosphor.Trash, Danger: true, OnSelect: app.delete},
//	})
func DropdownMenu(anchor ui.Element, open *ui.Signal[bool], items []MenuItem, side ...PopoverSide) {
	k := tok()
	anchor.Expanded(open)
	// The arrows open the menu from a focused anchor, as Enter does.
	anchor.OnKey(func(e ui.KeyEvent) bool {
		if !open.Peek() && (e.Key == ui.KeyDown || e.Key == ui.KeyUp) {
			open.Set(true)
			return true
		}
		return false
	})
	hasIcons := false
	for _, it := range items {
		if it.Icon != nil || it.Checked != nil {
			hasIcons = true
		}
	}
	var s PopoverSide
	if len(side) > 0 {
		s = side[0]
	}
	ui.PopoverBase(anchor, open, func(panel ui.Element) {
		stylePopup(panel, k)
		panel.Style(style.Background(k.Control)).Style(style.MinWidth(144)).Style(style.MaxWidth(320)).Style(style.Padding(6)).
			Role(ui.RoleMenu).FocusGroup(ui.Vertical).Style(popTransition)
		panel.Children(func() {
			first := true
			for i, it := range items {
				switch {
				case it.Separator:
					ui.Box().Style(style.Height(1), style.Margin(4, -4), style.Background(k.Hairline))
					continue
				case it.Header:
					h := ui.Text(it.Label).Style(style.Padding(6, 8), style.FontSize(k.TextBase), style.FontWeight(600)).Unselectable()
					if hasIcons {
						h.Style(style.PaddingStart(32))
					}
					continue
				}
				item := ui.ButtonBase().Key(i).Role(ui.RoleMenuItem).Label(it.Label).
					Style(style.Justify(style.Start), style.Gap(8), style.Padding(6, 8), style.Radius(6), style.FontSize(k.TextBase), style.Cursor(style.CursorPointer)).FocusRing(false)
				if it.Checked != nil {
					item.Role(ui.RoleMenuItemCheckBox).Checked(it.Checked)
				}
				if it.Disabled {
					item.Disabled(true)
				}
				if first && !it.Disabled {
					item.AutoFocus()
					first = false
				}
				fg := k.TextDefault
				if it.Danger {
					fg = k.TextDanger
				}
				item.Style(style.TextColor(fg))
				highlight := k.Tint
				if it.Danger {
					highlight = k.Danger.Alpha(.05)
				}
				item.Style(style.Hover(style.Background(highlight)), style.Focused(style.Background(highlight)))
				focusRing(item, k, 6)
				it := it
				item.Children(func() {
					switch {
					case it.Checked != nil:
						ui.Show(it.Checked, func() { icon(phosphor.Check, 16) }, func() { ui.Box().Style(style.Width(16), style.Height(16), style.NoShrink(true)) })
					case it.Icon != nil:
						icon(it.Icon, 16)
					case hasIcons:
						ui.Box().Style(style.Width(16), style.Height(16), style.NoShrink(true))
					}
					ui.Text(it.Label).Style(style.SingleLine(true), style.Grow(1))
					if it.Shortcut != "" {
						ui.Text(it.Shortcut).Style(style.FontSize(k.TextXS), style.LetterSpacing(1.2), style.Opacity(0.6), style.MarginStart(16))
					}
				})
				dimmed(item)
				item.OnClick(func() {
					if it.Checked != nil {
						it.Checked.Set(!it.Checked.Peek())
					} else {
						open.Set(false)
					}
					if it.OnSelect != nil {
						it.OnSelect()
					}
				})
			}
		})
	}, popupPlacement(s, style.End, 4))
}
