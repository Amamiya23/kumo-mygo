package kumo

import (
	"github.com/amigoer/kumo-mygo/icons/phosphor"
	"github.com/amigoer/kumo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// InputOptions configures Input, InputArea and SensitiveInput. The
// embedded FieldOptions give it a label, description and error, as Kumo's
// Input props; with none, the bare field is built.
type InputOptions struct {
	FieldOptions
	// Size is the height: 20, 26, 36 (the default) or 40 DIPs.
	Size Size
	// Placeholder shows while the input is empty.
	Placeholder string
	// Disabled and ReadOnly stop editing; a read-only input can still be
	// focused, selected and copied.
	Disabled, ReadOnly bool
	// Icon is drawn at the start of the field, as a search glass.
	Icon IconFunc
	// Prefix and Suffix are fixed text inside the field around what is
	// typed, as "https://" or ".workers.dev": Kumo's InputGroup addons.
	Prefix, Suffix string
	// Password hides what is typed.
	Password bool
	// AutoFocus gives the input the focus as it first shows.
	AutoFocus bool
	// Lines is the number of lines InputArea shows (3 when 0).
	Lines int
}

type inputMetrics struct{ h, px, gap, radius, font, icon float32 }

func inputSize(k *theme.Tokens, s Size) inputMetrics {
	m := buttonSize(k, s)
	return inputMetrics{h: m.h, px: m.px, gap: m.gap, radius: m.radius, font: m.font, icon: m.icon}
}

// Input creates a single-line text input editing *value, as Kumo's Input:
// the control fill with a 1px ring of the line color, which turns to the
// focus color as it takes the keyboard focus, or the danger color with an
// Error. It returns the text input itself, which supports OnChange; the signal holds the edited text.
//
//	kumo.Input(app.name, kumo.InputOptions{
//		FieldOptions: kumo.FieldOptions{Label: "Worker name", Description: "Lowercase letters and dashes."},
//		Placeholder:  "my-worker",
//	})
func Input(value *ui.Signal[string], opts ...InputOptions) ui.Element {
	o := first(opts)
	var input ui.Element
	build := func() { input = inputBox(value, o, false, nil) }
	if o.hasCaption() {
		Field(o.FieldOptions, build)
	} else {
		build()
	}
	return input
}

// InputArea creates a multi-line text input editing *value, as Kumo's
// InputArea, Lines lines high.
func InputArea(value *ui.Signal[string], opts ...InputOptions) ui.Element {
	o := first(opts)
	var input ui.Element
	build := func() { input = inputBox(value, o, true, nil) }
	if o.hasCaption() {
		Field(o.FieldOptions, build)
	} else {
		build()
	}
	return input
}

// SensitiveInput creates a password-like input whose value hides behind
// dots until its eye button shows it, as Kumo's SensitiveInput, for API
// tokens and secrets.
func SensitiveInput(value *ui.Signal[string], opts ...InputOptions) ui.Element {
	o := first(opts)
	var input ui.Element
	build := func() {
		shown := ui.NewSignal(false)
		input = inputBox(value, o, false, func() bool { return !shown.Get() }, func(_ inputMetrics) {
			b := ui.ButtonBase().Label(func() string {
				if shown.Get() {
					return Strings.Hide
				}
				return Strings.Show
			})
			StyleButton(b, ButtonOptions{Variant: ButtonGhost, Size: SizeXS, Shape: ShapeSquare})
			b.Children(func() { ui.Show(shown, func() { icon(phosphor.EyeSlash, 12) }, func() { icon(phosphor.Eye, 12) }) })
			b.OnClick(func() { shown.Set(!shown.Peek()) })
		})
	}
	if o.hasCaption() {
		Field(o.FieldOptions, build)
	} else {
		build()
	}
	return input
}

// inputBox builds the field: a row with the control's fill and ring that
// holds the icon, prefix, the unstyled text input and suffix, and trailing
// controls that end builds. It returns the text input.
func inputBox(value *ui.Signal[string], o InputOptions, multiline bool, password func() bool, end ...func(m inputMetrics)) ui.Element {
	return inputBoxParts(value, o, multiline, password, nil, func() {
		for _, f := range end {
			f(inputSize(tok(), o.Size))
		}
	})
}

func inputBoxParts(value *ui.Signal[string], o InputOptions, multiline bool, password func() bool, leading, trailing func()) ui.Element {
	k := tok()
	m := inputSize(k, o.Size)
	box := ui.Row().Style(style.Radius(m.radius), style.Background(k.Control), style.TextColor(k.TextDefault), style.FontSize(m.font), style.Gap(m.gap), style.Padding(0, m.px, 0, m.px), style.Cursor(style.CursorText))
	if multiline {
		box.Style(style.Align(style.Start)).Style(style.PaddingY(8))
	} else {
		box.Style(style.Height(m.h)).Style(style.Align(style.Center))
	}
	var input ui.Element
	box.Children(func() {
		if leading != nil {
			leading()
		}
		if o.Icon != nil {
			icon(o.Icon, m.icon).Style(style.TextColor(k.TextSubtle))
		}
		if o.Prefix != "" {
			ui.Text(o.Prefix).Style(style.SingleLine(true), style.TextColor(k.TextSubtle)).Unselectable()
		}
		if multiline {
			lines := o.Lines
			if lines <= 0 {
				lines = 3
			}
			input = ui.TextAreaBase(value).Lines(lines, lines+6).Placeholder(o.Placeholder).ReadOnly(o.ReadOnly).Element
		} else {
			text := ui.TextInputBase(value).Placeholder(o.Placeholder).ReadOnly(o.ReadOnly)
			if password != nil {
				text.Password(password)
			} else {
				text.Password(o.Password)
			}
			input = text.Element
		}
		input.Style(style.Grow(1), style.MinWidth(0))
		if o.Disabled {
			input.Disabled(true)
		}
		if o.Label != "" {
			input.Label(o.Label)
		}
		if o.Description != "" {
			input.Description(o.Description)
		}
		if o.Error != "" || o.ErrorText != nil {
			input.Error(o.errorText)
		}
		if o.AutoFocus {
			input.AutoFocus()
		}
		if o.Suffix != "" {
			ui.Text(o.Suffix).Style(style.SingleLine(true), style.TextColor(k.TextSubtle)).Unselectable()
		}
		if trailing != nil {
			trailing()
		}
	})
	// A click on the padding, the icon or the addons edits too.
	if !o.Disabled {
		box.OnClick(func() { input.Focus() })
	}
	box.Style(style.Shadow(func() style.BoxShadow {
		line := k.Line
		if o.errorText() != "" {
			line = k.Danger
		}
		return style.BoxShadow{Spread: 1, Color: line}
	}))
	box.Style(style.FocusWithin(style.Shadow(style.BoxShadow{Spread: 1.5, Color: k.Focus})))
	if o.ReadOnly {
		box.Style(style.Background(k.Recessed))
	}
	if o.Disabled {
		box.Disabled(true).Style(ui.LiveOpacity(0.5)).Style(style.Cursor(style.CursorNotAllowed)).Style(style.TextColor(k.TextInactive))
	}
	return input
}
