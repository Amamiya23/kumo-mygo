package kumo

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ComboboxOptions configures a searchable single-choice field.
type ComboboxOptions struct {
	FieldOptions
	Size                          Size
	Placeholder                   string
	Disabled, ReadOnly, AutoFocus bool
}

// AutocompleteOptions configures a free-text field with suggestions.
type AutocompleteOptions struct {
	FieldOptions
	Size                          Size
	Placeholder                   string
	Disabled, ReadOnly, AutoFocus bool
	// OpenOnClick also shows suggestions before the user starts typing.
	OpenOnClick bool
}

// Combobox filters unique string options while typing. Only choosing an
// option changes selected; leaving the field restores the last selection.
// options can be a slice, a signal or a reactive function returning a slice.
func Combobox[V ui.ListValue[string]](selected *ui.Signal[string], options V, opts ...ComboboxOptions) ui.Element {
	o := first(opts)
	return suggestionField(o, func() *ui.TextInputElement { return ui.Combobox(selected, options) })
}

// Autocomplete offers unique strings but also accepts arbitrary text.
// Typing changes value immediately. Down and Enter accept a suggestion.
func Autocomplete[V ui.ListValue[string]](value *ui.Signal[string], suggestions V, opts ...AutocompleteOptions) ui.Element {
	o := first(opts)
	return suggestionField(ComboboxOptions{FieldOptions: o.FieldOptions, Size: o.Size, Placeholder: o.Placeholder, Disabled: o.Disabled, ReadOnly: o.ReadOnly, AutoFocus: o.AutoFocus}, func() *ui.TextInputElement {
		return ui.Autocomplete(value, suggestions, ui.AutocompleteOptions{OpenOnClick: o.OpenOnClick})
	})
}

// Keep MyGo's popup, including active-descendant tracking, selection
// restoration and the distinct keyboard policies for the two controls.
func suggestionField(o ComboboxOptions, makeInput func() *ui.TextInputElement) ui.Element {
	var input ui.Element
	build := func() {
		k := tok()
		m := inputSize(k, o.Size)
		in := makeInput().Placeholder(o.Placeholder).ReadOnly(o.ReadOnly)
		input = in.Element
		nameEditor(input, o.FieldOptions, o.Disabled, o.AutoFocus)
		input.Style(style.MinWidth(160), style.Height(m.h), style.MinHeight(m.h), style.Padding(0, m.px), style.FontSize(m.font), style.Radius(m.radius), style.Background(k.Control), style.TextColor(k.TextDefault), style.BorderWidth(0)).
			Style(style.Shadow(func() style.BoxShadow {
				line := k.Line
				if o.errorText() != "" {
					line = k.Danger
				}
				return style.BoxShadow{Spread: 1, Color: line}
			})).FocusRing(false).Style(style.Focused(style.Shadow(style.BoxShadow{Spread: 1.5, Color: k.Focus})))
		if o.ReadOnly {
			input.Style(style.Background(k.Recessed))
		}
		dimmed(input)
	}
	if o.hasCaption() {
		Field(o.FieldOptions, build)
	} else {
		build()
	}
	return input
}

func nameEditor(input ui.Element, o FieldOptions, disabled, autoFocus bool) {
	if o.Label != "" {
		input.Label(o.Label)
	}
	if o.Description != "" {
		input.Description(o.Description)
	}
	if o.Error != "" || o.ErrorText != nil {
		input.Error(o.errorText)
	}
	if disabled {
		input.Disabled(true)
	} else if autoFocus {
		input.AutoFocus()
	}
}
