package kumo

import (
	"github.com/amigoer/kumo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CheckboxOptions configures Checkbox.
type CheckboxOptions struct {
	// Indeterminate draws a dash, for a box over a group of which some are
	// checked; assistive technology hears "mixed". A click still toggles
	// checked.
	Indeterminate bool
	// Error rings the box in the danger color.
	Error bool
	// Disabled disables the checkbox.
	Disabled bool
	// Description shows below the label, in subtle text.
	Description string
	// LabelFirst puts the label before the box.
	LabelFirst bool
	// Card draws the checkbox as Kumo's choice card: bordered and padded,
	// tinted while checked.
	Card bool
}

// Checkbox creates a check box toggling *checked, with a label, as Kumo's
// Checkbox: a 16 DIP square, filled with the contrast color and checked in
// the inverse text color. The label is the accessible name; a click on it
// toggles the box too. The signal follows user changes.
func Checkbox(checked *ui.Signal[bool], label string, opts ...CheckboxOptions) ui.Element {
	o := first(opts)
	k := tok()
	row := ui.CheckboxBase(checked).Style(style.Gap(8), style.Align(style.Start), style.Cursor(style.CursorPointer)).FocusRing(false)
	if o.Disabled {
		row.Disabled(true)
	}
	if label != "" {
		row.Label(label)
	}
	if o.Indeterminate {
		row.AccessMixed(true)
	}
	if o.Description != "" {
		row.Description(o.Description)
	}
	if o.LabelFirst {
		row.Style(style.Reverse(true)).Style(style.Justify(style.End))
	}
	on := func() bool { return checked.Get() || o.Indeterminate }
	if o.Card {
		styleChoiceCard(row, k, checked.Get, o.Error)
	}
	focusRing(row, k, 4)
	row.Children(func() {
		box := ui.Box().Style(style.Width(16), style.Height(16), style.Radius(4), style.NoShrink(true)).PassThrough(true)
		if label != "" {
			box.Style(style.Margin(2, 0, 0, 0))
		}
		line := k.Hairline
		if o.Error {
			line = k.Danger
		}
		box.Style(style.Background(func() style.Color {
			if on() {
				return k.Contrast
			}
			return k.Base
		}),
			style.Shadow(func() style.BoxShadow {
				if on() {
					return style.BoxShadow{Spread: 1, Color: k.Contrast}
				}
				return style.BoxShadow{Spread: 1, Color: line}
			}))
		mixed := o.Indeterminate
		ink := k.TextInverse
		ui.Effect(func() { _ = checked.Get(); box.Repaint() })
		box.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if !(checked.Peek() || o.Indeterminate) {
				return
			}
			// Phosphor's bold check and minus at 12 DIPs, centered.
			var path ui.Path
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			if mixed {
				path.MoveTo(cx-4, cy).LineTo(cx+4, cy)
			} else {
				path.MoveTo(cx-4.3, cy+0.2).LineTo(cx-1.4, cy+3).LineTo(cx+4.4, cy-2.9)
			}
			path.Cap(ui.RoundCap).Join(ui.RoundJoin)
			p.StrokePath(&path, 1.75, ink)
		})
		if label != "" || o.Description != "" {
			ui.Column().Style(style.Gap(2), style.Shrink(1)).Children(func() {
				if label != "" {
					ui.Text(label).Style(style.FontSize(k.TextBase), style.FontWeight(500), style.TextColor(k.TextDefault))
				}
				if o.Description != "" {
					ui.Text(o.Description).Style(style.FontSize(k.TextSM), style.TextColor(k.TextSubtle), style.LineHeight(1.375))
				}
			})
		}
	})
	return dimmed(row)
}

// styleChoiceCard gives a checkbox or radio row Kumo's card appearance.
func styleChoiceCard(row ui.Element, k *theme.Tokens, on func() bool, invalid bool) {
	bg, border := k.Base, k.Hairline

	if invalid {
		border = k.Danger
	}
	row.Style(style.Gap(12), style.Padding(12), style.Radius(8), style.Background(bg), style.BorderWidth(1), style.BorderColor(border),
		style.Hover(style.Background(k.Elevated)), style.Checked(style.Background(k.Tint)))
	if !invalid {
		row.Style(style.BorderColor(func() style.Color {
			if on() {
				return k.Interact
			}
			return border
		}))
	}
}

// CheckboxGroupOptions configures CheckboxGroup and RadioGroup.
type CheckboxGroupOptions struct {
	// Legend names the group, above it.
	Legend string
	// Description and Error show below the group, as Field shows them.
	Description string
	Error       string
	// Horizontal lays the items in a row that wraps.
	Horizontal bool
}

// CheckboxGroup lays out the checkboxes fn builds under a legend, as Kumo's
// Checkbox.Group: a column of items 8 DIPs apart, 16 below the legend.
func CheckboxGroup(o CheckboxGroupOptions, fn func()) ui.Element {
	return choiceGroup(o, ui.RoleGroup, fn)
}

func choiceGroup(o CheckboxGroupOptions, role ui.AccessRole, fn func()) ui.Element {
	k := tok()
	col := ui.Column().Style(style.Gap(16)).Role(role)
	if o.Legend != "" {
		col.Label(o.Legend)
	}
	col.Children(func() {
		if o.Legend != "" {
			ui.Text(o.Legend).Style(style.FontSize(k.TextBase), style.FontWeight(500), style.TextColor(k.TextDefault)).Unselectable()
		}
		items := ui.Column().Style(style.Gap(8))
		if o.Horizontal {
			items.Style(style.Direction(style.Horizontal)).Style(style.Wrap(true)).Style(style.Gap(16))
		}
		items.Children(fn)
		switch {
		case o.Error != "":
			ui.Text(o.Error).Style(style.FontSize(k.TextSM), style.TextColor(k.TextDanger)).Role(ui.RoleStatus)
		case o.Description != "":
			ui.Text(o.Description).Style(style.FontSize(k.TextSM), style.TextColor(k.TextSubtle))
		}
	})
	return col
}
