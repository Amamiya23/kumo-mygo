package kumo

import (
	"github.com/amigoer/kumo-mygo/icons/phosphor"
	"github.com/amigoer/kumo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SelectOption is one choice of a Select.
type SelectOption[T comparable] struct {
	Value T
	// Label is what the option shows; the trigger shows the chosen one's.
	Label string
	// Description shows under the label in the popup, in subtle text.
	Description string
	// Icon is drawn before the label.
	Icon IconFunc
	// Group starts a new group of options under this heading, with a rule
	// above it unless it is the first.
	Group string
}

// SelectOptions configures Select.
type SelectOptions struct {
	FieldOptions
	// Size is the trigger's size, as Input's.
	Size Size
	// Placeholder shows while *selected matches no option
	// (Strings.SelectEmpty when empty).
	Placeholder string
	// Disabled disables the select.
	Disabled bool
}

// Select creates a drop-down choosing *selected among options, as Kumo's
// Select: a trigger with the look of an Input and an up-and-down caret,
// opening a popup of the base fill whose highlighted option is tinted and
// whose chosen one is checked. The arrows open it and move among the
// options; Enter chooses. It returns the trigger, whose selection lives in the supplied signal.
//
//	regions := []kumo.SelectOption[string]{{Value: "weur", Label: "Western Europe"}, {Value: "enam", Label: "Eastern North America"}}
//	kumo.Select(app.region, regions, kumo.SelectOptions{FieldOptions: kumo.FieldOptions{Label: "Region"}})
func Select[T comparable](selected *ui.Signal[T], options []SelectOption[T], opts ...SelectOptions) ui.Element {
	o := first(opts)
	var trigger ui.Element
	build := func() { trigger = selectBox(selected, options, o) }
	if o.hasCaption() {
		Field(o.FieldOptions, build)
	} else {
		build()
	}
	return trigger
}

func selectBox[T comparable](selected *ui.Signal[T], options []SelectOption[T], o SelectOptions) ui.Element {
	k := tok()
	m := inputSize(k, o.Size)
	sel := ui.SelectBase(selected)
	t := sel.Trigger
	if o.Disabled {
		t.Disabled(true)
	}
	if o.Label != "" {
		t.Label(o.Label)
	}
	if o.Error != "" || o.ErrorText != nil {
		t.Error(o.errorText)
	}
	t.Style(style.Height(m.h)).Style(style.PaddingX(m.px)).Style(style.Gap(m.gap)).Style(style.Radius(m.radius)).Style(style.FontSize(m.font)).
		Style(style.Justify(style.SpaceBetween)).Style(style.Align(style.Center)).Style(style.Background(k.Control)).
		Style(style.TextColor(k.TextDefault)).FocusRing(false).Style(style.Cursor(style.CursorPointer)).Style(style.MinWidth(160))
	t.Style(style.Shadow(func() style.BoxShadow {
		line := k.Line
		if o.errorText() != "" {
			line = k.Danger
		}
		return style.BoxShadow{Spread: 1, Color: line}
	}))
	focusRing(t, k, m.radius)
	t.Children(func() {
		ui.Row().Style(style.Gap(m.gap), style.Align(style.Center), style.MinWidth(0), style.Shrink(1)).Children(func() {
			ui.DynamicOn(selected.Get, func(value T) {
				for _, opt := range options {
					if opt.Value == value {
						if opt.Icon != nil {
							icon(opt.Icon, m.icon)
						}
						ui.Text(opt.Label).Style(style.SingleLine(true))
						return
					}
				}
				ph := o.Placeholder
				if ph == "" {
					ph = Strings.SelectEmpty
				}
				ui.Text(ph).Style(style.SingleLine(true), style.TextColor(k.TextPlaceholder))
			})
		})
		icon(phosphor.CaretUpDown, m.icon).Style(style.TextColor(k.TextSubtle))
	})
	sel.Popup(func(panel ui.Element) {
		stylePopup(panel, k)
		panel.Style(style.Margin(4, 0, 0, 0)).Style(style.PaddingY(6)).Style(style.MinWidth(160)).Style(style.MaxHeight(320))
		panel.Children(func() {
			ui.ScrollView().Style(style.Width(style.Fill)).Children(func() {
				for i, opt := range options {
					if opt.Group != "" {
						if i > 0 {
							ui.Box().Style(style.Height(1), style.Margin(4, 0), style.Background(k.Hairline))
						}
						ui.Text(opt.Group).Style(style.Padding(6, 14), style.FontSize(k.TextSM), style.FontWeight(600), style.TextColor(k.TextSubtle)).Unselectable()
					}
					item := sel.Item(opt.Value).Style(style.Direction(style.Horizontal)).Style(style.Gap(8)).Style(style.Align(style.Center)).Style(style.Justify(style.SpaceBetween)).
						Style(style.Margin(0, 6)).Style(style.Padding(6, 8)).Style(style.Radius(4)).Style(style.FontSize(k.TextBase)).Style(style.Cursor(style.CursorPointer))
					if opt.Label != "" {
						item.Label(opt.Label)
					}
					item.Style(style.Hover(style.Background(k.Tint)), style.Focused(style.Background(k.Tint)))
					item.Children(func() {
						ui.Row().Style(style.Gap(8), style.Align(style.Center), style.MinWidth(0)).Children(func() {
							if opt.Icon != nil {
								icon(opt.Icon, 16)
							}
							ui.Column().Style(style.MinWidth(0)).Children(func() {
								ui.Text(opt.Label).Style(style.SingleLine(true))
								if opt.Description != "" {
									ui.Text(opt.Description).Style(style.FontSize(k.TextSM), style.TextColor(k.TextSubtle))
								}
							})
						})
						ui.Show(func() bool { return opt.Value == selected.Get() }, func() { icon(phosphor.Check, 16) }, func() { ui.Box().Style(style.Width(16), style.Height(16)) })
					})
				}
			})
		})
	})
	return dimmed(t)
}

// stylePopup gives a floating panel, a select's popup, a menu or a
// popover, Kumo's look: the base fill, rounded 8 DIPs in a ring of the
// line color, over a large soft shadow.
func stylePopup(panel ui.Element, k *theme.Tokens) {
	panel.Style(style.Direction(style.Vertical)).Style(style.Radius(8)).Style(style.Background(k.Base)).Style(style.TextColor(k.TextDefault)).Style(style.Overflow(style.Clip))
	panel.Style(style.Shadow(style.BoxShadow{Spread: 1, Color: k.Line}, style.BoxShadow{Y: 10, Blur: 15, Spread: -3, Color: k.ShadowDrop}, style.BoxShadow{Y: 4, Blur: 6, Spread: -4, Color: k.ShadowDrop}))
}
