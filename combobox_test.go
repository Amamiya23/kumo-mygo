package kumo

import (
	"slices"
	"testing"

	"github.com/amigoer/kumo-mygo/theme"
	"github.com/egoist/mygo/ui"
)

func TestSearchableFields(t *testing.T) {
	each(t, func(t *testing.T, dark bool) {
		options := ui.NewSignalFunc([]string{"North", "South", "West"}, slices.Equal[[]string])
		selected, text := ui.NewSignal(""), ui.NewSignal("")
		var first, second ui.Element
		tt := ui.NewTester(func() {
			theme.Apply()
			first = Combobox(selected, options, ComboboxOptions{FieldOptions: FieldOptions{Label: "Region"}})
			second = Autocomplete(text, []string{"Pear", "Apple"}, AutocompleteOptions{FieldOptions: FieldOptions{Label: "Fruit"}})
		}, 500, 400)
		t.Cleanup(tt.Close)
		tt.SetDark(dark)
		tt.ClickAt(first.Bounds().Center())
		tt.Type("sou")
		if selected.Peek() != "" || !tt.HasText("South") || tt.HasText("West") {
			t.Fatalf("filter: %q / %v", selected.Peek(), tt.Texts())
		}
		tt.Key(0, ui.KeyEnter)
		if selected.Peek() != "South" || !tt.Focused("Region") {
			t.Fatal("Enter failed to select and retain focus")
		}
		tt.Type("!")
		tt.ClickAt(second.Bounds().Center())
		if selected.Peek() != "South" {
			t.Fatal("draft overwrote the selection")
		}
		tt.Type("pe")
		if text.Peek() != "pe" || !tt.HasText("Pear") {
			t.Fatalf("free text: %v", tt.Texts())
		}
		tt.Key(0, ui.KeyDown)
		tt.Key(0, ui.KeyEnter)
		if text.Peek() != "Pear" {
			t.Fatalf("suggestion: %q", text.Peek())
		}
		tt.Type("s")
		tt.Key(0, ui.KeyEscape)
		if text.Peek() != "Pears" {
			t.Fatalf("free text: %q", text.Peek())
		}
	})
}

func TestTagInputEditing(t *testing.T) {
	each(t, func(t *testing.T, dark bool) {
		tags := ui.NewSignalFunc([]string{}, slices.Equal[[]string])
		changes := 0
		tt := ui.NewTester(func() {
			theme.Apply()
			TagInput(tags, TagInputOptions{Labels: TagInputLabels{Input: "Tags"}, MaxValues: 3, ValidateValue: func(s string, _ []string) bool { return s != "bad" }}).OnChange(func() { changes++ })
			ui.Button("Next")
		}, 500, 400)
		t.Cleanup(tt.Close)
		tt.SetDark(dark)
		if err := tt.Focus("Tags"); err != nil {
			t.Fatal(err)
		}
		tt.Type("Go")
		tt.Type(",")
		if !slices.Equal(tags.Peek(), []string{"Go"}) {
			t.Fatalf("comma: %v / %v", tags.Peek(), tt.Texts())
		}
		tt.Type("Go")
		tt.Key(0, ui.KeyEnter)
		if changes != 1 {
			t.Fatalf("duplicate triggered change: %d", changes)
		}
		tt.SetClipboard("猫, Go\nDog, Fish")
		tt.Key(ui.Cmd, ui.KeyV)
		if !slices.Equal(tags.Peek(), []string{"Go", "猫", "Dog"}) || !tt.HasText("Limit of 3 tags reached.") {
			t.Fatalf("paste: %v / %v", tags.Peek(), tt.Texts())
		}
		tt.Key(0, ui.KeyTab)
		if !tt.Focused("Tags") {
			t.Fatal("invalid Tab left editor")
		}
		if err := tt.Click("Remove 猫"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyTab)
		if !slices.Equal(tags.Peek(), []string{"Go", "Dog", "Fish"}) || !tt.Focused("Next") {
			t.Fatalf("retry: %v / %v", tags.Peek(), tt.Texts())
		}
		tt.Focus("Tags")
		tt.Key(0, ui.KeyBackspace)
		tt.Type("bad")
		tt.Key(0, ui.KeyEnter)
		if !tt.HasText(`"bad" is not valid.`) || changes != 5 || len(tags.Peek()) != 2 {
			t.Fatalf("validation: %d / %v / %v", changes, tags.Peek(), tt.Texts())
		}
	})
}

func TestTagInputCompositionAndBlur(t *testing.T) {
	tags := ui.NewSignalFunc([]string{}, slices.Equal[[]string])
	tt := ui.NewTester(func() {
		theme.Apply()
		TagInput(tags, TagInputOptions{AutoFocus: true})
		ui.Button("Done")
	}, 420, 320)
	t.Cleanup(tt.Close)
	tt.Type("a")
	tt.Compose("猫", 1)
	tt.Key(0, ui.KeyEnter)
	if len(tags.Peek()) != 0 {
		t.Fatal("IME confirmation committed a tag")
	}
	tt.Type("猫")
	if err := tt.Focus("Done"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(tags.Peek(), []string{"a猫"}) {
		t.Fatalf("blur: %v", tags.Peek())
	}
}

func TestSearchableFieldsLocked(t *testing.T) {
	tags := ui.NewSignalFunc([]string{"locked"}, slices.Equal[[]string])
	value := ui.NewSignal("old")
	tt := ui.NewTester(func() {
		theme.Apply()
		Combobox(value, []string{"new"}, ComboboxOptions{ReadOnly: true}).Label("Locked choice")
		Autocomplete(value, []string{"new"}, AutocompleteOptions{Disabled: true}).Label("Disabled suggestions")
		TagInput(tags, TagInputOptions{ReadOnly: true})
	}, 480, 320)
	t.Cleanup(tt.Close)
	for _, label := range []string{"Locked choice", "Disabled suggestions", "Add tag"} {
		tt.Focus(label)
		tt.Key(0, ui.KeyBackspace)
		tt.Type("new")
		tt.Key(0, ui.KeyDown)
		tt.Key(0, ui.KeyEnter)
	}
	if value.Peek() != "old" || !slices.Equal(tags.Peek(), []string{"locked"}) || tt.Focused("Disabled suggestions") {
		t.Fatalf("locked: %q / %v", value.Peek(), tags.Peek())
	}
}
