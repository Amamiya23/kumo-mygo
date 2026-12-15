package kumo

import (
	"fmt"
	"slices"
	"strings"

	"github.com/amigoer/kumo-mygo/icons/phosphor"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TagInputOptions configures TagInput. A zero MaxValues is unlimited.
type TagInputOptions struct {
	FieldOptions
	Size                          Size
	Placeholder                   string
	Disabled, ReadOnly, AutoFocus bool
	MaxValues                     int
	// ValidateValue sees tags already accepted, including earlier entries in a paste.
	ValidateValue func(value string, accepted []string) bool
	// Optional translations for the editor, chip buttons and validation feedback.
	Labels TagInputLabels
}

// TagInputLabels overrides TagInput's English defaults.
type TagInputLabels struct {
	Input                     string
	RemoveValue, InvalidValue func(string) string
	MaxValuesReached          func(int) string
}

// TagInput edits unique tags. Enter, comma, Tab and blur commit; Backspace
// removes the last tag from an empty editor. A paste may contain multiple
// comma- or newline-separated tags. On rejection, the unaccepted suffix
// stays editable. The returned wrapping row emits OnChange for tag changes.
func TagInput(values *ui.Signal[[]string], opts ...TagInputOptions) ui.Element {
	o := first(opts)
	k := tok()
	m := inputSize(k, o.Size)
	draft, message := ui.NewSignal(""), ui.NewSignal("")
	f := o.FieldOptions
	f.ErrorText = func() string {
		if err := o.errorText(); err != "" {
			return err
		}
		return message.Get()
	}
	var row ui.Element
	var in *ui.TextInputElement
	set := func(next []string) {
		if !slices.Equal(values.Peek(), next) {
			values.Set(next)
			row.SetChanged()
		}
	}
	remove := func(tag string) {
		if i := slices.Index(values.Peek(), tag); i >= 0 {
			message.Set("")
			set(slices.Delete(slices.Clone(values.Peek()), i, i+1))
			in.Focus()
		}
	}
	commit := func(raw string) string {
		next, rest, err := o.acceptTags(values.Peek(), raw)
		message.Set(err)
		set(next)
		return rest
	}
	Field(f, func() {
		row = ui.Row().Style(style.Wrap(true), style.Gap(4), style.Align(style.Center), style.MinHeight(m.h), style.Padding(4, m.px), style.Radius(m.radius), style.Background(k.Control), style.TextColor(k.TextDefault), style.FontSize(m.font), style.Cursor(style.CursorText))
		row.Style(style.Shadow(func() style.BoxShadow {
			line := k.Line
			if f.errorText() != "" {
				line = k.Danger
			}
			return style.BoxShadow{Spread: 1, Color: line}
		})).Style(style.FocusWithin(style.Shadow(style.BoxShadow{Spread: 1.5, Color: k.Focus})))
		if o.ReadOnly {
			row.Style(style.Background(k.Recessed))
		}
		if o.Disabled {
			row.Style(ui.LiveOpacity(0.5), style.Cursor(style.CursorNotAllowed))
		}
		row.Children(func() {
			ui.For(values, func(v string) string { return v }, func(tag string) {
				chip := ui.Row().Style(style.Align(style.Center), style.Gap(4), style.Padding(0, 6), style.Height(24), style.Background(k.Overlay), style.Radius(4), style.FontSize(k.TextSM))
				ring(chip, 1, k.Hairline).Children(func() {
					ui.Text(tag).Style(style.SingleLine(true), style.MinWidth(0), style.Shrink(1))
					if o.Disabled || o.ReadOnly {
						return
					}
					label := "Remove " + tag
					if o.Labels.RemoveValue != nil {
						label = o.Labels.RemoveValue(tag)
					}
					ui.ButtonBase().Label(label).Style(style.Radius(3), style.Padding(2), style.Cursor(style.CursorPointer), style.Hover(style.Background(k.Tint))).OnClick(func() { remove(tag) }).Children(func() { icon(phosphor.X, 12) })
				})
			})
			in = ui.TextInputBase(draft).Placeholder(o.Placeholder).ReadOnly(o.ReadOnly)
			in.Style(style.Grow(1), style.MinWidth(64)).FocusRing(false)
			name := f
			if name.Label == "" {
				name.Label = o.Labels.Input
				if name.Label == "" {
					name.Label = "Add tag"
				}
			}
			nameEditor(in.Element, name, o.Disabled, o.AutoFocus)
		})
		if o.Disabled {
			return
		}
		row.OnClick(func() { in.Focus() })
		if o.ReadOnly {
			return
		}
		in.OnFocus(func(on bool) {
			if !on && draft.Peek() != "" && !in.Composing() {
				draft.Set(commit(draft.Peek()))
			}
		})
		in.OnTextKey(func(key ui.TextKey) bool {
			if key.Mods != 0 {
				return false
			}
			switch key.Key {
			case ui.KeyBackspace:
				if v := values.Peek(); key.Text() == "" && len(v) > 0 {
					remove(v[len(v)-1])
					return true
				}
			case ui.KeyEnter, ui.KeyTab:
				if key.Text() == "" {
					return false
				}
				rest := commit(key.Text())
				key.SetText(rest)
				return key.Key == ui.KeyEnter || rest != ""
			}
			return false
		})
		in.OnPaste(func(s string) bool {
			if !strings.ContainsAny(s, ",\r\n") {
				return false
			}
			a, b := in.TextSelection()
			r := []rune(draft.Peek())
			draft.Set(commit(string(r[:a]) + s + string(r[b:])))
			return true
		})
		// Printable commas arrive as text, not OnTextKey. Only act on a new
		// delimiter, not a comma already present in a rejected paste.
		in.OnChange(func() {
			if in.Composing() {
				return
			}
			message.Set("")
			text := draft.Peek()
			a, b := in.TextSelection()
			r := []rune(text)
			if a == b && a > 0 && a <= len(r) && r[a-1] == ',' {
				draft.Set(commit(text))
			}
		})
	})
	return row
}

func (o TagInputOptions) acceptTags(current []string, raw string) (next []string, rest, err string) {
	next = slices.Clone(current)
	entries := strings.FieldsFunc(raw, func(r rune) bool { return r == ',' || r == '\n' || r == '\r' })
	for i, s := range entries {
		v := strings.TrimSpace(s)
		if v == "" || slices.Contains(next, v) {
			continue
		}
		switch {
		case o.MaxValues > 0 && len(next) >= o.MaxValues:
			err = fmt.Sprintf("Limit of %d tags reached.", o.MaxValues)
			if o.Labels.MaxValuesReached != nil {
				err = o.Labels.MaxValuesReached(o.MaxValues)
			}
		case o.ValidateValue != nil && !o.ValidateValue(v, slices.Clone(next)):
			err = fmt.Sprintf("%q is not valid.", v)
			if o.Labels.InvalidValue != nil {
				err = o.Labels.InvalidValue(v)
			}
		default:
			next = append(next, v)
			continue
		}
		return next, strings.Join(entries[i:], ","), err
	}
	return next, "", ""
}
