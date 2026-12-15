package kumo

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RadioOptions configures Radio.
type RadioOptions struct {
	// Description shows below the label, in subtle text.
	Description string
	// Error rings the circle in the danger color.
	Error bool
	// Disabled disables the radio button.
	Disabled bool
	// Card draws the radio button as Kumo's choice card.
	Card bool
}

// Radio creates a radio button choosing value into *selected, with a
// label, as an item of Kumo's Radio.Group: a 16 DIP circle, filled with the
// contrast color around a dot of the base color when chosen. Build the
// buttons of one choice in a RadioGroup. The signal follows user changes.
func Radio[T comparable](selected *ui.Signal[T], value T, label string, opts ...RadioOptions) ui.Element {
	o := first(opts)
	k := tok()
	row := ui.RadioBase(selected, value).Style(style.Gap(8), style.Align(style.Start), style.Cursor(style.CursorPointer)).FocusRing(false)
	if o.Disabled {
		row.Disabled(true)
	}
	if label != "" {
		row.Label(label)
	}
	if o.Description != "" {
		row.Description(o.Description)
	}
	on := func() bool { return selected.Get() == value }
	if o.Card {
		styleChoiceCard(row, k, on, o.Error)
	}
	focusRing(row, k, 8)
	row.Children(func() {
		dot := ui.Box().Style(style.Width(16), style.Height(16), style.Radius(8), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center)).PassThrough(true)
		if label != "" {
			dot.Style(style.Margin(2, 0, 0, 0))
		}
		line := k.Line
		if o.Error {
			line = k.Danger
		}
		ring(dot, 1, line)
		dot.Style(style.Background(func() style.Color {
			if on() {
				return k.Contrast
			}
			return k.Base
		}))
		dot.Children(func() {
			ui.Show(on, func() { ui.Box().Style(style.Width(8), style.Height(8), style.Radius(4), style.Background(k.Base)) })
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

// RadioGroup lays out the radio buttons fn builds under a legend, as Kumo's
// Radio.Group, and tells assistive technology they make one choice.
func RadioGroup(o CheckboxGroupOptions, fn func()) ui.Element {
	return choiceGroup(o, ui.RoleRadioGroup, fn)
}

// RadioSegmented creates Kumo's segmented radio group: the options side by
// side in a bordered row, the chosen one filled with the contrast color.
// It suits a choice among a few short labels.
func RadioSegmented[T comparable](selected *ui.Signal[T], values []T, labels []string) ui.Element {
	k := tok()
	row := ui.Row().Role(ui.RoleRadioGroup).Style(style.Radius(9), style.Overflow(style.Clip), style.Background(k.Control))
	shadowXS(row)
	ring(row, 1, k.Line)
	row.Children(func() {
		for i, v := range values {
			name := ""
			if i < len(labels) {
				name = labels[i]
			}
			seg := ui.RadioBase(selected, v).Key(i).Style(style.Height(34), style.Padding(0, 12, 0, 12), style.Align(style.Center), style.FontSize(k.TextSM), style.FontWeight(500), style.Cursor(style.CursorPointer)).FocusRing(false).Label(name)
			seg.Style(style.TextColor(k.TextDefault), style.Hover(style.Background(k.Tint)),
				style.Checked(style.Background(k.Contrast), style.TextColor(k.TextInverse)))
			if i < len(values)-1 {
				seg.Style(style.BorderWidth(0, 1, 0, 0)).Style(style.BorderColor(k.Line.Alpha(0.6)))
			}
			focusRing(seg, k, 4)
			seg.Children(func() { ui.Text(name).Style(style.SingleLine(true)) })
			dimmed(seg)
		}
	})
	return row
}
